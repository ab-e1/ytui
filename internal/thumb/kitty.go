package thumb

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
	"image/png"
	"io"
	"math/rand/v2"
	"strings"
	"sync"
)

// Kitty shows real images with the Kitty graphics protocol, using "Unicode
// placeholders": the picture is uploaded once and then appears wherever special
// characters naming it are printed. To the rest of the program it is plain
// text, so redrawing, scrolling and clearing just work.
// See https://sw.kovidgoyal.net/kitty/graphics-protocol/#unicode-placeholders
type Kitty struct {
	w    io.Writer
	tmux bool

	mu   sync.Mutex
	live []uint32 // uploaded images, oldest first
}

// NewKitty uploads images to w, which must be the terminal. Each upload is a
// single Write, so it can't be interleaved with other output to an *os.File.
func NewKitty(w io.Writer, tmux bool) *Kitty {
	return &Kitty{w: w, tmux: tmux}
}

// SupportsPlaceholders reports whether the terminal described by the
// environment is known to support Unicode placeholders. Other terminals with
// Kitty graphics, such as WezTerm and Konsole, lack them. tmux needs a setting
// that is off by default, so it doesn't count either.
func SupportsPlaceholders(getenv func(string) string) bool {
	if getenv("TMUX") != "" {
		return false
	}
	term := getenv("TERM")
	return strings.Contains(term, "kitty") || strings.Contains(term, "ghostty") ||
		getenv("TERM_PROGRAM") == "ghostty"
}

// rowMarks are the combining characters that encode a row number, from Kitty's
// rowcolumn-diacritics.txt. Their count limits the height of an image.
var rowMarks = []rune{
	0x0305, 0x030D, 0x030E, 0x0310, 0x0312, 0x033D, 0x033E, 0x033F, 0x0346, 0x034A,
	0x034B, 0x034C, 0x0350, 0x0351, 0x0352, 0x0357, 0x035B, 0x0363, 0x0364, 0x0365,
	0x0366, 0x0367, 0x0368, 0x0369, 0x036A, 0x036B, 0x036C, 0x036D, 0x036E, 0x036F,
	0x0483, 0x0484, 0x0485, 0x0486, 0x0487, 0x0592, 0x0593, 0x0594, 0x0595, 0x0597,
}

const placeholder = "\U0010EEEE"

// Upload sends an image to the terminal and returns the text that shows it.
// The text stays valid until two more images have been uploaded.
func (k *Kitty) Upload(img image.Image, size Size) ([]string, error) {
	if size.Rows > len(rowMarks) {
		return nil, fmt.Errorf("image is too tall: %d rows", size.Rows)
	}
	var data bytes.Buffer
	enc := png.Encoder{CompressionLevel: png.BestSpeed}
	if err := enc.Encode(&data, img); err != nil {
		return nil, err
	}

	// The ID is spelled out as a 24-bit text colour. Starting at a random
	// point avoids clashing with other programs' images.
	id := rand.Uint32N(1<<24-1) + 1

	k.mu.Lock()
	defer k.mu.Unlock()

	var out bytes.Buffer
	const chunkSize = 4096
	payload := base64.StdEncoding.EncodeToString(data.Bytes())
	// q=2 stops the terminal from replying, which would look like key presses.
	keys := fmt.Sprintf("a=T,U=1,q=2,f=100,i=%d,c=%d,r=%d,", id, size.Cols, size.Rows)
	for more := 1; more == 1; keys = "q=2," {
		n := min(chunkSize, len(payload))
		if n == len(payload) {
			more = 0
		}
		k.command(&out, fmt.Sprintf("%sm=%d;%s", keys, more, payload[:n]))
		payload = payload[n:]
	}

	// Keep the previous image: it is on screen until the next redraw.
	for len(k.live) > 1 {
		k.command(&out, deleteKeys(k.live[0]))
		k.live = k.live[1:]
	}
	if _, err := k.w.Write(out.Bytes()); err != nil {
		return nil, err
	}
	k.live = append(k.live, id)
	return placeholderLines(id, size), nil
}

// Close removes the uploaded images from the terminal's memory.
func (k *Kitty) Close() error {
	k.mu.Lock()
	defer k.mu.Unlock()
	var out bytes.Buffer
	for _, id := range k.live {
		k.command(&out, deleteKeys(id))
	}
	k.live = nil
	_, err := k.w.Write(out.Bytes())
	return err
}

func deleteKeys(id uint32) string { return fmt.Sprintf("a=d,d=I,q=2,i=%d", id) }

func (k *Kitty) command(b *bytes.Buffer, body string) {
	if k.tmux {
		// tmux passes on wrapped sequences, with every escape doubled.
		b.WriteString("\x1bPtmux;\x1b\x1b_G" + body + "\x1b\x1b\\\x1b\\")
		return
	}
	b.WriteString("\x1b_G" + body + "\x1b\\")
}

// placeholderLines builds the text that shows an uploaded image. Only the first
// cell of a row needs its position; the others continue from the left.
func placeholderLines(id uint32, size Size) []string {
	lines := make([]string, size.Rows)
	for row := range lines {
		lines[row] = fmt.Sprintf("\x1b[38;2;%d;%d;%dm%s%c%c%s\x1b[39m",
			id>>16&0xff, id>>8&0xff, id&0xff,
			placeholder, rowMarks[row], rowMarks[0],
			strings.Repeat(placeholder, size.Cols-1))
	}
	return lines
}
