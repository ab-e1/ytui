package ui

import (
	"image"
	"slices"
	"time"
	"ytui/internal/model"
	"ytui/internal/thumb"

	tea "github.com/charmbracelet/bubbletea"
)

// How long a selection must rest before its detailed thumbnail is loaded, so
// that scrolling through the list doesn't download everything.
const previewRest = 100 * time.Millisecond

// preview is the selected video's thumbnail. It starts as a quick one drawn
// with blocks, and is replaced once a better one is ready.
type preview struct {
	target previewTarget
	seq    uint64      // changes with the target, to recognise late replies
	source *image.RGBA // what lines was made from
	rested bool
	lines  []string
}

type previewTarget struct {
	id   string
	size thumb.Size
}

type (
	previewRestedMsg struct{ seq uint64 }
	sharpThumbMsg    struct {
		VideoID string
		Image   *image.RGBA
	}
	uploadedMsg struct {
		seq   uint64
		lines []string
		err   error
	}
)

// updatePreview brings the preview in line with the selection, the space for
// it, and the images downloaded so far.
func (m *Model) updatePreview() tea.Cmd {
	var target previewTarget
	if video, ok := m.list.SelectedItem().(model.Video); ok && m.showsCard() {
		if size := m.previewSize(video); size.Rows > 0 {
			target = previewTarget{video.ID, size}
		}
	}

	var cmd tea.Cmd
	if target != m.preview.target {
		seq := m.preview.seq + 1
		m.preview = preview{target: target, seq: seq}
		if target.id != "" {
			cmd = tea.Tick(previewRest, func(time.Time) tea.Msg { return previewRestedMsg{seq} })
		}
	}
	if target.id == "" {
		return nil
	}

	p := &m.preview
	img, sharp := m.sharp.get(target.id), true
	if img == nil {
		img, sharp = m.images[target.id], false
	}
	if img == nil {
		return cmd
	}

	if m.kitty == nil || p.lines == nil {
		if img != p.source {
			p.lines = thumb.Blocks(img, target.size)
			if m.kitty == nil {
				p.source = img
			}
		}
	}
	// Upload only the final image, and only once.
	if m.kitty != nil && p.rested && sharp && img != p.source {
		p.source = img
		kitty, seq := m.kitty, p.seq
		return tea.Batch(cmd, func() tea.Msg {
			lines, err := kitty.Upload(img, target.size)
			return uploadedMsg{seq, lines, err}
		})
	}
	return cmd
}

// resetPreview makes the preview again, for when the terminal may have dropped
// the uploaded image.
func (m *Model) resetPreview() { m.preview.target = previewTarget{} }

// sharpenPreview loads the detailed thumbnail once a selection has rested.
func (m *Model) sharpenPreview(msg previewRestedMsg) tea.Cmd {
	if msg.seq != m.preview.seq {
		return nil
	}
	m.preview.rested = true
	id := m.preview.target.id
	if m.sharp.get(id) != nil {
		return nil
	}
	ctx, selected := m.thumbCtx, m.list.SelectedItem().(model.Video)
	return func() tea.Msg {
		img, err := thumb.FetchSharp(ctx, id)
		if err != nil {
			// Old videos only have the small one.
			img, _ = thumb.Fetch(ctx, id, selected.ThumbnailURL)
		}
		return sharpThumbMsg{id, img}
	}
}

// previewSize picks the largest thumbnail that fits above the card's text, or
// a zero Size if there is no room.
func (m Model) previewSize(video model.Video) thumb.Size {
	rows := m.cardHeight() - len(m.cardText(video))
	if m.roomy() {
		rows--
	}
	return thumb.Fit(min(m.cardInner(), m.thumbCols), rows)
}

// sharpCache keeps the most recently added detailed thumbnails. They are too
// big to keep them all.
type sharpCache struct {
	images map[string]*image.RGBA
	order  []string
}

const maxSharp = 30

func (c *sharpCache) get(id string) *image.RGBA { return c.images[id] }

func (c *sharpCache) add(id string, img *image.RGBA) {
	if img == nil {
		return
	}
	if c.images == nil {
		c.images = make(map[string]*image.RGBA)
	}
	if c.images[id] == nil {
		c.order = append(c.order, id)
	}
	c.images[id] = img
	if len(c.order) > maxSharp {
		delete(c.images, c.order[0])
		c.order = slices.Delete(c.order, 0, 1)
	}
}
