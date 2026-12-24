// Package desktop talks to the user's clipboard and web browser.
package desktop

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"time"

	"github.com/atotto/clipboard"
	"github.com/aymanbagabas/go-osc52/v2"
)

// Copy puts text on the clipboard. Without a clipboard tool (over SSH, for
// example) it asks the terminal instead and returns viaTerminal: terminals
// don't confirm, so the copy may not have worked.
func Copy(text string) (viaTerminal bool, err error) {
	if clipboard.WriteAll(text) == nil {
		return false, nil
	}
	_, err = osc52.New(text).WriteTo(os.Stderr)
	return true, err
}

// OpenURL opens url in the default browser.
func OpenURL(url string) error {
	name, args := opener(runtime.GOOS)
	cmd := exec.Command(name, append(args, url)...)
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("could not open a browser: %w", err)
	}

	// Some openers stay alive as long as the browser does, so only wait long
	// enough to notice an immediate failure.
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	select {
	case err := <-done:
		if err != nil {
			return fmt.Errorf("could not open a browser: %s: %w", name, err)
		}
	case <-time.After(2 * time.Second):
	}
	return nil
}

func opener(goos string) (string, []string) {
	switch goos {
	case "darwin":
		return "open", nil
	case "windows":
		return "rundll32", []string{"url.dll,FileProtocolHandler"}
	}
	return "xdg-open", nil
}
