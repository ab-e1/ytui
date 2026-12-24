package termvideo

import (
	"bufio"
	"bytes"
	"encoding/base64"
	"fmt"
	"net"
	"os"
	"strings"
	"testing"
	"time"
)

// encode writes a frame the way mpv does.
func encode(w, h int, value byte) string {
	data := base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{value}, w*h*3))
	var b strings.Builder
	keys := fmt.Sprintf("a=T,f=24,s=%d,v=%d,C=1,q=2,", w, h)
	b.WriteString("\x1b[0;0f")
	for ; ; keys = "" {
		n := min(len(data), 4096)
		more := 1
		if n == len(data) {
			more = 0
		}
		fmt.Fprintf(&b, "\x1b_G%sm=%d;%s\x1b\\", keys, more, data[:n])
		if data = data[n:]; more == 0 {
			return b.String()
		}
	}
}

// TestMain lets the test binary stand in for mpv.
func TestMain(m *testing.M) {
	switch os.Getenv("FAKE_MPV") {
	case "play":
		fakeMPV()
	case "fail":
		fmt.Fprintln(os.Stderr, "[ytdl_hook] ERROR: Video unavailable\nFailed to open.")
		os.Exit(2)
	case "old":
		fmt.Fprintln(os.Stderr, "Error parsing option vo-kitty-use-shm (option not found)")
		os.Exit(1)
	default:
		os.Exit(m.Run())
	}
}

// fakeMPV shows a frame, then one more for every command it receives.
func fakeMPV() {
	var socket string
	for _, arg := range os.Args {
		if s, ok := strings.CutPrefix(arg, "--input-ipc-server="); ok {
			socket = s
		}
	}
	listener, err := net.Listen("unix", socket)
	if err != nil {
		panic(err)
	}
	fmt.Print("\x1b[?25l\x1b_Ga=d;\x1b\\" + encode(64, 36, 1))
	conn, _ := listener.Accept()
	fmt.Fprintln(conn, `{"event":"property-change","name":"duration","data":90.5}`)
	commands := bufio.NewScanner(conn)
	for commands.Scan() {
		switch line := commands.Text(); {
		case strings.Contains(line, `["cycle","pause"]`):
			fmt.Fprintln(conn, `{"event":"property-change","name":"pause","data":true}`)
		case strings.Contains(line, `["seek",5,"relative+exact"]`):
			fmt.Print(encode(64, 36, 2))
			os.Exit(0)
		}
	}
}

func start(t *testing.T, mode string) *Player {
	t.Helper()
	t.Setenv("FAKE_MPV", mode)
	p, err := Start(os.Args[0], "https://example.com")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(p.Close)
	return p
}

// until waits for an update that satisfies ok.
func until(t *testing.T, p *Player, ok func(Update) bool) Update {
	t.Helper()
	found := make(chan Update, 1)
	go func() {
		for {
			if u := p.Wait(); ok(u) || u.Done {
				found <- u
				return
			}
		}
	}()
	select {
	case u := <-found:
		if !ok(u) {
			t.Fatalf("playback ended early: %+v", u.Err)
		}
		return u
	case <-time.After(10 * time.Second):
		t.Fatal("timed out")
		panic("unreachable")
	}
}

func TestReadFrames(t *testing.T) {
	stream := "\x1b[?25l\x1b_Ga=d;\x1b\\" + encode(64, 36, 7) +
		"\x1b_Ga=T,f=24,s=64,v=36,m=0;AAAA\x1b\\" + // too short
		strings.Repeat("junk", 40000) + "\\" +
		encode(2, 2, 9)
	var got []*Frame
	if err := readFrames(strings.NewReader(stream), func(f *Frame) { got = append(got, f) }); err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].Width != 64 || got[0].Height != 36 || got[1].Width != 2 {
		t.Fatalf("got %d frames", len(got))
	}
	img, err := got[0].RGBA()
	if err != nil {
		t.Fatal(err)
	}
	if c := img.RGBAAt(63, 35); c.R != 7 || c.B != 7 || c.A != 255 {
		t.Errorf("last pixel is %v", c)
	}
}

func TestPlayAndControl(t *testing.T) {
	p := start(t, "play")
	u := until(t, p, func(u Update) bool { return u.Frame != nil && u.Status.Duration == 90 })
	if u.Frame.Width != 64 {
		t.Errorf("unexpected frame %dx%d", u.Frame.Width, u.Frame.Height)
	}
	p.TogglePause()
	until(t, p, func(u Update) bool { return u.Status.Paused })
	p.Seek(5)
	u = until(t, p, func(u Update) bool { return u.Done })
	if u.Err != nil {
		t.Fatalf("unexpected end: %v", u.Err)
	}
	if img, err := u.Frame.RGBA(); err != nil || img.Pix[0] != 2 {
		t.Error("the last frame should survive the end of mpv")
	}
}

func TestCloseStopsMPV(t *testing.T) {
	p := start(t, "play")
	until(t, p, func(u Update) bool { return u.Frame != nil })
	p.Close()
	if u := until(t, p, func(u Update) bool { return u.Done }); u.Err != nil {
		t.Errorf("stopping isn't an error: %v", u.Err)
	}
}

func TestErrors(t *testing.T) {
	for mode, want := range map[string]string{"fail": "Video unavailable", "old": "needs mpv 0.36"} {
		u := until(t, start(t, mode), func(u Update) bool { return u.Done })
		if u.Err == nil || !strings.Contains(u.Err.Error(), want) {
			t.Errorf("%s: got %v", mode, u.Err)
		}
	}
}
