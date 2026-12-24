// Package termvideo plays videos inside the terminal. mpv decodes the video,
// plays the sound and keeps time; the caller draws the frames.
package termvideo

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"
)

// Frames are at most this many pixels. More would strain the terminal, which
// receives every frame uncompressed.
const (
	maxWidth  = 640
	maxHeight = 360
)

// Status describes the playback.
type Status struct {
	Position  int // seconds
	Duration  int // seconds, 0 if unknown, as for live streams
	Volume    int // percent
	Paused    bool
	Buffering bool
}

// Update is the state of a Player at one moment.
type Update struct {
	Status Status
	Frame  *Frame // the latest frame, nil before the first
	Fresh  bool   // Frame has not been returned before
	Done   bool   // playback is over and there will be no more updates
	Err    error  // why playback failed, if it did
}

// Player is a video being played.
type Player struct {
	cancel  context.CancelFunc
	changed chan struct{} // holds a token while there is news
	stopped chan struct{} // closed once mpv is gone

	mu      sync.Mutex
	current Update
	conn    net.Conn
}

// Start plays a URL using the mpv binary at path.
func Start(path, url string) (*Player, error) {
	if runtime.GOOS == "windows" {
		return nil, errors.New("mpv can't play inside the terminal on Windows")
	}
	dir, err := os.MkdirTemp("", "ytui-") // private, so nobody else can control mpv
	if err != nil {
		return nil, err
	}
	socket := filepath.Join(dir, "mpv")

	ctx, cancel := context.WithCancel(context.Background())
	cmd := exec.CommandContext(ctx, path,
		"--vo=kitty", "--vo-kitty-use-shm=no", "--vo-kitty-alt-screen=no", "--vo-kitty-config-clear=no",
		fmt.Sprintf("--vo-kitty-width=%d", maxWidth), fmt.Sprintf("--vo-kitty-height=%d", maxHeight),
		"--vo-kitty-cols=80", "--vo-kitty-rows=24", // unused, but stops mpv from asking the terminal
		"--ytdl-format=bestvideo[height<=?480][fps<=?30]+bestaudio/best[height<=?480]/best",
		"--input-terminal=no", "--input-ipc-server="+socket,
		"--osd-level=0", "--msg-level=all=error,statusline=no",
		"--idle=no", "--keep-open=no",
		"--", url,
	)
	// Ask mpv to stop, and insist if it doesn't.
	cmd.Cancel = func() error { return cmd.Process.Signal(os.Interrupt) }
	cmd.WaitDelay = 2 * time.Second
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	// A pipe of our own, because Wait closes the one from StdoutPipe and could
	// cut off the last frames.
	frames, output, err := os.Pipe()
	if err == nil {
		cmd.Stdout = output
		err = cmd.Start()
		output.Close()
	}
	if err != nil {
		cancel()
		os.RemoveAll(dir)
		return nil, fmt.Errorf("could not start mpv: %w", err)
	}

	p := &Player{cancel: cancel, changed: make(chan struct{}, 1), stopped: make(chan struct{})}
	go p.control(ctx, socket)
	go func() {
		defer close(p.stopped)
		defer os.RemoveAll(dir)
		defer cancel()
		defer frames.Close()
		readFrames(frames, func(f *Frame) {
			p.change(func(u *Update) { u.Frame, u.Fresh = f, true })
		})
		err := cmd.Wait()
		p.change(func(u *Update) {
			u.Done = true
			if err != nil && ctx.Err() == nil {
				u.Err = describe(stderr.String(), err)
			}
		})
	}()
	return p, nil
}

// Wait blocks until something has changed since the last call. Frames that
// arrive faster than Wait is called are skipped.
func (p *Player) Wait() Update {
	<-p.changed
	p.mu.Lock()
	defer p.mu.Unlock()
	u := p.current
	p.current.Fresh = false
	return u
}

// Nudge makes Wait return even though nothing has changed.
func (p *Player) Nudge() {
	select {
	case p.changed <- struct{}{}:
	default:
	}
}

// Close stops the playback without waiting for mpv to exit.
func (p *Player) Close() { p.cancel() }

// Stopped is closed when mpv has exited and nothing is left behind.
func (p *Player) Stopped() <-chan struct{} { return p.stopped }

func (p *Player) TogglePause()         { p.command("cycle", "pause") }
func (p *Player) Seek(seconds int)     { p.command("seek", seconds, "relative+exact") }
func (p *Player) AddVolume(points int) { p.command("add", "volume", points) }

func (p *Player) change(f func(*Update)) {
	p.mu.Lock()
	before := p.current
	f(&p.current)
	same := p.current == before
	p.mu.Unlock()
	if !same {
		p.Nudge()
	}
}

// command sends a command to mpv. Until mpv is ready it does nothing.
func (p *Player) command(args ...any) {
	p.mu.Lock()
	conn := p.conn
	p.mu.Unlock()
	if conn == nil {
		return
	}
	line, err := json.Marshal(map[string]any{"command": args})
	if err != nil {
		return
	}
	conn.SetWriteDeadline(time.Now().Add(time.Second))
	conn.Write(append(line, '\n'))
}

// control connects to mpv's control socket and follows its status.
func (p *Player) control(ctx context.Context, socket string) {
	var conn net.Conn
	for {
		var err error
		if conn, err = net.Dial("unix", socket); err == nil {
			break
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(50 * time.Millisecond):
		}
	}
	defer conn.Close()
	defer context.AfterFunc(ctx, func() { conn.Close() })()

	p.mu.Lock()
	p.conn = conn
	p.mu.Unlock()
	for i, name := range []string{"time-pos", "duration", "volume", "pause", "paused-for-cache"} {
		p.command("observe_property", i+1, name)
	}
	p.follow(conn)
}

func (p *Player) follow(r io.Reader) {
	lines := bufio.NewScanner(r)
	lines.Buffer(nil, 1<<20)
	for lines.Scan() {
		var event struct {
			Event string `json:"event"`
			Name  string `json:"name"`
			Data  any    `json:"data"`
		}
		if json.Unmarshal(lines.Bytes(), &event) != nil || event.Event != "property-change" {
			continue
		}
		number, _ := event.Data.(float64)
		flag, _ := event.Data.(bool)
		p.change(func(u *Update) {
			switch event.Name {
			case "time-pos":
				u.Status.Position = max(int(number), 0)
			case "duration":
				u.Status.Duration = int(number)
			case "volume":
				u.Status.Volume = int(number + 0.5)
			case "pause":
				u.Status.Paused = flag
			case "paused-for-cache":
				u.Status.Buffering = flag
			}
		})
	}
}

// describe turns mpv's messages into an error. The first one is the cause.
func describe(stderr string, err error) error {
	if strings.Contains(stderr, "kitty not found") || strings.Contains(stderr, "vo-kitty") {
		return errors.New("playing in the terminal needs mpv 0.36 or newer")
	}
	for line := range strings.Lines(stderr) {
		if line = strings.TrimSpace(line); line != "" {
			return fmt.Errorf("mpv: %s", line)
		}
	}
	return fmt.Errorf("mpv: %w", err)
}
