package termvideo

import (
	"bufio"
	"bytes"
	"encoding/base64"
	"image"
	"io"
	"strconv"
)

// Frame is one picture of a video.
type Frame struct {
	Width, Height int
	// Payload is the picture as base64-encoded 24-bit RGB. It stays encoded
	// because terminals that show real images want it that way.
	Payload []byte
}

// RGBA decodes the frame.
func (f *Frame) RGBA() (*image.RGBA, error) {
	rgb, err := base64.StdEncoding.AppendDecode(nil, f.Payload)
	if err != nil {
		return nil, err
	}
	img := image.NewRGBA(image.Rect(0, 0, f.Width, f.Height))
	for i, j := 0, 0; i+2 < len(rgb) && j < len(img.Pix); i, j = i+3, j+4 {
		img.Pix[j], img.Pix[j+1], img.Pix[j+2], img.Pix[j+3] = rgb[i], rgb[i+1], rgb[i+2], 255
	}
	return img, nil
}

func (f *Frame) valid() bool {
	return f.Width > 0 && f.Height > 0 && f.Width <= 4096 && f.Height <= 4096 &&
		len(f.Payload) == base64.StdEncoding.EncodedLen(f.Width*f.Height*3)
}

// readFrames extracts the frames from what mpv's kitty output would send to a
// terminal: "ESC _G keys ; data ESC \" commands, several per frame, with other
// escape sequences in between.
func readFrames(r io.Reader, emit func(*Frame)) error {
	in := bufio.NewReaderSize(r, 64<<10)
	var frame *Frame
	for {
		// Neither keys nor base64 data contain a backslash.
		part, err := in.ReadSlice('\\')
		if err == bufio.ErrBufferFull {
			frame = nil
			continue
		}
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		start := bytes.LastIndex(part, []byte("\x1b_G"))
		body, ok := bytes.CutSuffix(part, []byte("\x1b\\"))
		if start < 0 || !ok {
			continue
		}
		keys, data, _ := bytes.Cut(body[start+3:], []byte(";"))

		last := true
		for key := range bytes.SplitSeq(keys, []byte(",")) {
			name, value, _ := bytes.Cut(key, []byte("="))
			n, _ := strconv.Atoi(string(value))
			switch string(name) {
			case "a":
				frame = nil
				if string(value) == "T" {
					frame = &Frame{}
				}
			case "s":
				if frame != nil {
					frame.Width = n
				}
			case "v":
				if frame != nil {
					frame.Height = n
				}
			case "m":
				last = n == 0
			}
		}
		if frame == nil {
			continue
		}
		if frame.Payload == nil {
			frame.Payload = make([]byte, 0, base64.StdEncoding.EncodedLen(min(max(frame.Width*frame.Height, 0), 1<<21)*3))
		}
		frame.Payload = append(frame.Payload, data...)
		if last {
			if frame.valid() {
				emit(frame)
			}
			frame = nil
		}
	}
}
