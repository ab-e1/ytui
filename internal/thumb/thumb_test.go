package thumb

import (
	"bytes"
	"context"
	"encoding/base64"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"image/png"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func filled(w, h int, c color.Color) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.Draw(img, img.Bounds(), image.NewUniform(c), image.Point{}, draw.Src)
	return img
}

func TestFit(t *testing.T) {
	for _, c := range []struct {
		cols, rows int
		want       Size
	}{
		{32, 9, Size{32, 9}}, {32, 50, Size{32, 9}}, {200, 9, Size{32, 9}},
		{48, 20, Size{48, 14}}, {15, 50, Size{}}, {50, 4, Size{}}, {0, 0, Size{}}, {50, -3, Size{}},
	} {
		if got := Fit(c.cols, c.rows); got != c.want {
			t.Errorf("Fit(%d, %d) = %v, want %v", c.cols, c.rows, got, c.want)
		}
	}
	if _, err := ParseMaxCols("huge"); err == nil {
		t.Error("unknown sizes should be rejected")
	}
}

func TestFitImage(t *testing.T) {
	for _, c := range []struct {
		w, h, cols, rows int
		want             Size
	}{
		{640, 360, 64, 40, Size{64, 18}}, {640, 360, 200, 18, Size{64, 18}},
		{202, 360, 100, 30, Size{33, 30}}, {640, 360, 1, 1, Size{1, 1}}, {0, 0, 9, 9, Size{}},
	} {
		if got := FitImage(c.w, c.h, c.cols, c.rows); got != c.want {
			t.Errorf("%v: got %v", c, got)
		}
	}
}

func TestBlocksPicksMatchingGlyph(t *testing.T) {
	red, blue := color.RGBA{255, 0, 0, 255}, color.RGBA{0, 0, 255, 255}
	for _, c := range []struct {
		area image.Rectangle // the red part of an 8x8 blue cell
		want string
	}{
		{image.Rect(0, 4, 8, 8), "▄"},
		{image.Rect(0, 0, 4, 8), "▌"},
		{image.Rect(0, 0, 4, 4), "▘"},
		{image.Rect(0, 6, 8, 8), "▂"},
		{image.Rect(0, 0, 3, 8), "▍"},
	} {
		img := filled(8, 8, blue)
		draw.Draw(img, c.area, image.NewUniform(red), image.Point{}, draw.Src)
		want := "\x1b[38;2;255;0;0m\x1b[48;2;0;0;255m" + c.want + "\x1b[0m"
		if got := Blocks(img, Size{1, 1}); got[0] != want {
			t.Errorf("%v: got %q, want %q", c.area, got[0], want)
		}
	}
}

func TestBlocksSizeAndFlatAreas(t *testing.T) {
	lines := Blocks(filled(320, 180, color.RGBA{10, 120, 200, 255}), Size{32, 9})
	if len(lines) != 9 {
		t.Fatalf("got %d lines", len(lines))
	}
	for _, line := range lines {
		if ansi.StringWidth(line) != 32 || strings.Count(line, "\x1b[") != 3 {
			t.Errorf("flat rows should be plain and need colours once: %q", line)
		}
	}
	if Blocks(nil, Size{32, 9}) != nil || Blocks(filled(1, 1, color.Black), Size{}) != nil {
		t.Error("nothing to draw should give no lines")
	}
}

func TestShrinkAveragesInLinearLight(t *testing.T) {
	img := filled(2, 1, color.Black)
	img.Set(0, 0, color.White)
	if got := shrink(img, 1).RGBAAt(0, 0); got.R != 188 { // half the light, not half the value
		t.Errorf("got %v", got)
	}
}

func TestKittyUpload(t *testing.T) {
	var out bytes.Buffer
	k := NewKitty(&out, false)
	img := filled(300, 200, color.White)
	for i := range img.Pix { // incompressible, so that it takes several chunks
		img.Pix[i] = byte(i * i >> 3)
	}
	lines, err := k.Upload(img, Size{32, 9})
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) != 9 || ansi.StringWidth(lines[8]) != 32 {
		t.Errorf("placeholder must fill 32x9 cells, got %dx%d", ansi.StringWidth(lines[8]), len(lines))
	}
	if cut := ansi.Truncate(lines[0], 32, ""); cut != lines[0] {
		t.Error("fitting to the exact width must not change the placeholder")
	}

	chunks := regexp.MustCompile(`\x1b_G([^;]*);([^\x1b]*)\x1b\\`).FindAllStringSubmatch(out.String(), -1)
	var payload strings.Builder
	for i, c := range chunks {
		if len(c[2]) > 4096 || !strings.Contains(c[1], "q=2") || strings.HasSuffix(c[1], "m=0") != (i == len(chunks)-1) {
			t.Fatalf("bad chunk %d: %s (%d bytes)", i, c[1], len(c[2]))
		}
		payload.WriteString(c[2])
	}
	if len(chunks) < 2 || !strings.Contains(chunks[0][1], "U=1") || !strings.Contains(chunks[0][1], "c=32,r=9") {
		t.Fatalf("%d chunks, first %q", len(chunks), chunks[0][1])
	}
	raw, err := base64.StdEncoding.DecodeString(payload.String())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := png.Decode(bytes.NewReader(raw)); err != nil {
		t.Fatal(err)
	}
}

func TestKittyFreesOldImages(t *testing.T) {
	var out bytes.Buffer
	k := NewKitty(&out, false)
	for range 7 {
		if _, err := k.Upload(filled(4, 4, color.White), Size{16, 5}); err != nil {
			t.Fatal(err)
		}
	}
	if n := strings.Count(out.String(), "a=d"); n != 3 {
		t.Errorf("all but the last four should be freed, freed %d", n)
	}
	k.Close()
	if _, err := k.Upload(filled(4, 4, color.White), Size{16, 5}); err == nil {
		t.Error("nothing should be uploaded after Close")
	}
	if n := strings.Count(out.String(), "a=d"); n != 7 {
		t.Errorf("Close should free the rest, freed %d", n)
	}
}

func TestKittyThroughTmux(t *testing.T) {
	var out bytes.Buffer
	if _, err := NewKitty(&out, true).Upload(filled(4, 4, color.White), Size{16, 5}); err != nil {
		t.Fatal(err)
	}
	if s := out.String(); !strings.HasPrefix(s, "\x1bPtmux;\x1b\x1b_G") || !strings.HasSuffix(s, "\x1b\x1b\\\x1b\\") {
		t.Errorf("not wrapped for tmux: %q", s)
	}
}

func TestSupportsPlaceholders(t *testing.T) {
	for _, c := range []struct {
		env  map[string]string
		want bool
	}{
		{map[string]string{"TERM": "xterm-kitty"}, true},
		{map[string]string{"TERM": "xterm-ghostty"}, true},
		{map[string]string{"TERM": "xterm-kitty", "TMUX": "x"}, false},
		{map[string]string{"TERM": "xterm-256color", "TERM_PROGRAM": "WezTerm"}, false},
		// Another terminal started from Kitty inherits this.
		{map[string]string{"TERM": "alacritty", "KITTY_WINDOW_ID": "1"}, false},
	} {
		if got := SupportsPlaceholders(func(k string) string { return c.env[k] }); got != c.want {
			t.Errorf("%v: got %v", c.env, got)
		}
	}
}

func TestFetch(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/vi/new/hq720.jpg":
			jpeg.Encode(w, filled(1280, 720, color.White), nil)
		case "/vi/new/mqdefault.jpg", "/fallback":
			jpeg.Encode(w, filled(320, 180, color.White), nil)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	defer func(old string) { imageHost = old }(imageHost)
	imageHost = srv.URL
	ctx := context.Background()

	if img, err := FetchSharp(ctx, "new"); err != nil || img.Bounds().Dx() != 640 || img.Bounds().Dy() != 360 {
		t.Errorf("sharp: %v", err)
	}
	if _, err := FetchSharp(ctx, "old"); err == nil {
		t.Error("a missing sharp image should be an error")
	}
	if img, err := Fetch(ctx, "gone", srv.URL+"/fallback"); err != nil || img.Bounds().Dx() != 320 {
		t.Errorf("fallback: %v", err)
	}
}

func BenchmarkBlocks(b *testing.B) {
	img := filled(640, 360, color.White)
	for b.Loop() {
		Blocks(img, Size{100, 28})
	}
}
