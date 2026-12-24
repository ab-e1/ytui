package ytdlp

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func fakeYTDLP(t *testing.T, script string) {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "yt-dlp"), []byte("#!/bin/sh\n"+script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+":"+os.Getenv("PATH"))
}

func run(ctx context.Context) SearchResultMsg {
	return SearchCmd(ctx, 7, "cats", 5)().(SearchResultMsg)
}

func TestSearch_ParsesAndDeduplicates(t *testing.T) {
	fakeYTDLP(t, `[ "$1" = "ytsearch5:cats" ] || exit 9
echo '{"id":"a","title":"A"}'
echo 'not json'
echo '{"id":"a","title":"A"}'
echo '{"id":"b","title":"B"}'
exit 1`)
	msg := run(context.Background())
	if msg.Err != nil || msg.Seq != 7 || len(msg.Videos) != 2 {
		t.Fatalf("partial results should be kept once each: %+v", msg)
	}
}

func TestSearch_ReportsYTDLPError(t *testing.T) {
	fakeYTDLP(t, `echo "ERROR: Sign in to confirm you're not a bot" >&2; exit 1`)
	msg := run(context.Background())
	if msg.Err == nil || !strings.Contains(msg.Err.Error(), "Sign in to confirm") {
		t.Fatalf("got %v", msg.Err)
	}
}

func TestSearch_NoResults(t *testing.T) {
	fakeYTDLP(t, `exit 0`)
	if msg := run(context.Background()); msg.Err == nil || !strings.Contains(msg.Err.Error(), "no results") {
		t.Fatalf("got %v", msg.Err)
	}
}

func TestSearch_CancelStopsPromptly(t *testing.T) {
	fakeYTDLP(t, `sleep 30`)
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	start := time.Now()
	if msg := run(ctx); !errors.Is(msg.Err, context.DeadlineExceeded) {
		t.Fatalf("got %v", msg.Err)
	}
	if d := time.Since(start); d > 5*time.Second {
		t.Fatalf("cancel took %v", d)
	}
}

func TestPlayerArgs(t *testing.T) {
	if got, _ := playerArgs("vlc", "u", false); !slices.Equal(got, []string{"u"}) {
		t.Errorf("video args: %v", got)
	}
	if got, _ := playerArgs("/usr/bin/mpv", "u", true); !slices.Equal(got, []string{"--no-video", "u"}) {
		t.Errorf("audio args: %v", got)
	}
	if _, err := playerArgs("vlc", "u", true); err == nil {
		t.Error("audio-only with another player should explain itself")
	}
}

func TestSearch_LinksAreOpenedDirectly(t *testing.T) {
	fakeYTDLP(t, `[ "$1 $2 $3" = "https://youtu.be/abc --playlist-end 5" ] && echo '{"id":"abc"}'`)
	msg := SearchCmd(context.Background(), 1, "youtu.be/abc", 5)().(SearchResultMsg)
	if msg.Err != nil || len(msg.Videos) != 1 {
		t.Fatalf("%+v", msg)
	}
}
