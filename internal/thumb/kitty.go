package thumb

import (
	"bytes"
	"encoding/base64"
	"errors"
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

	mu     sync.Mutex
	live   []uint32 // uploaded images, oldest first
	closed bool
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
	0x0598, 0x0599, 0x059C, 0x059D, 0x059E, 0x059F, 0x05A0, 0x05A1, 0x05A8, 0x05A9,
	0x05AB, 0x05AC, 0x05AF, 0x05C4, 0x0610, 0x0611, 0x0612, 0x0613, 0x0614, 0x0615,
	0x0616, 0x0617, 0x0657, 0x0658, 0x0659, 0x065A, 0x065B, 0x065D, 0x065E, 0x06D6,
	0x06D7, 0x06D8, 0x06D9, 0x06DA, 0x06DB, 0x06DC, 0x06DF, 0x06E0, 0x06E1, 0x06E2,
	0x06E4, 0x06E7, 0x06E8, 0x06EB, 0x06EC, 0x0730, 0x0732, 0x0733, 0x0735, 0x0736,
	0x073A, 0x073D, 0x073F, 0x0740, 0x0741, 0x0743, 0x0745, 0x0747, 0x0749, 0x074A,
	0x07EB, 0x07EC, 0x07ED, 0x07EE, 0x07EF, 0x07F0, 0x07F1, 0x07F3, 0x0816, 0x0817,
	0x0818, 0x0819, 0x081B, 0x081C, 0x081D, 0x081E, 0x081F, 0x0820, 0x0821, 0x0822,
}

const placeholder = "\U0010EEEE"

// MaxRows is the height of the tallest image that can be shown.
var MaxRows = len(rowMarks)

// How many images stay in the terminal's memory. Text that shows an image may
// be on screen for a few redraws after newer ones have been uploaded.
const keepImages = 4

var errClosed = errors.New("the terminal no longer accepts images")

// Upload sends an image to the terminal and returns the text that shows it.
// The text stays valid until a few more images have been uploaded.
func (k *Kitty) Upload(img image.Image, size Size) ([]string, error) {
	var data bytes.Buffer
	enc := png.Encoder{CompressionLevel: png.BestSpeed}
	if err := enc.Encode(&data, img); err != nil {
		return nil, err
	}
	payload := base64.StdEncoding.AppendEncode(nil, data.Bytes())
	return k.send("f=100", payload, size)
}

// UploadRGB is Upload for a width×height image that is already base64-encoded
// 24-bit RGB. It suits video, where compressing every frame takes too long.
func (k *Kitty) UploadRGB(payload []byte, width, height int, size Size) ([]string, error) {
	return k.send(fmt.Sprintf("f=24,s=%d,v=%d", width, height), payload, size)
}

func (k *Kitty) send(format string, payload []byte, size Size) ([]string, error) {
	if size.Cols < 1 || size.Rows < 1 || size.Rows > MaxRows {
		return nil, fmt.Errorf("can't show an image in %dx%d cells", size.Cols, size.Rows)
	}
	// The ID is spelled out as a 24-bit text colour. Random ones avoid
	// clashing with other programs' images.
	id := rand.Uint32N(1<<24-1) + 1

	k.mu.Lock()
	defer k.mu.Unlock()
	if k.closed {
		return nil, errClosed
	}

	const chunkSize = 4096
	var out bytes.Buffer
	out.Grow(len(payload) + len(payload)/chunkSize*32 + 256)
	// q=2 stops the terminal from replying, which would look like key presses.
	keys := fmt.Sprintf("a=T,U=1,q=2,%s,i=%d,c=%d,r=%d,", format, id, size.Cols, size.Rows)
	for more := 1; more == 1; keys = "q=2," {
		n := min(chunkSize, len(payload))
		if n == len(payload) {
			more = 0
		}
		k.command(&out, fmt.Sprintf("%sm=%d;", keys, more), payload[:n])
		payload = payload[n:]
	}

	k.live = append(k.live, id)
	for len(k.live) > keepImages {
		k.command(&out, deleteKeys(k.live[0]), nil)
		k.live = k.live[1:]
	}
	if _, err := k.w.Write(out.Bytes()); err != nil {
		return nil, err
	}
	return placeholderLines(id, size), nil
}

// Close removes the uploaded images from the terminal's memory and refuses
// further ones.
func (k *Kitty) Close() error {
	k.mu.Lock()
	defer k.mu.Unlock()
	k.closed = true
	var out bytes.Buffer
	for _, id := range k.live {
		k.command(&out, deleteKeys(id), nil)
	}
	k.live = nil
	_, err := k.w.Write(out.Bytes())
	return err
}

func deleteKeys(id uint32) string { return fmt.Sprintf("a=d,d=I,q=2,i=%d", id) }

func (k *Kitty) command(b *bytes.Buffer, keys string, data []byte) {
	start, end := "\x1b_G", "\x1b\\"
	if k.tmux {
		// tmux passes on wrapped sequences, with every escape doubled.
		start, end = "\x1bPtmux;\x1b\x1b_G", "\x1b\x1b\\\x1b\\"
	}
	b.WriteString(start)
	b.WriteString(keys)
	b.Write(data)
	b.WriteString(end)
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
