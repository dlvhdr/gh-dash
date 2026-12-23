// Package browser opens URLs in the user's web browser without letting the
// launcher's or browser's output corrupt the TUI.
package browser

import (
	"io"
	"os"
	"sync"

	cliBrowser "github.com/cli/browser"
	ghbrowser "github.com/cli/go-gh/v2/pkg/browser"
)

var (
	silenceOnce sync.Once
	devNull     io.Writer = io.Discard
)

// silenceBrowserOutput makes sure nothing the browser launcher (or the browser
// it starts) prints can reach the TUI's terminal and corrupt the display.
// See #942, #829, #584, #679.
//
// Two things matter here:
//
//   - When neither GH_BROWSER, the gh "browser" config, nor BROWSER is set,
//     go-gh falls back to github.com/cli/browser, which ignores the writers
//     passed to browser.New and writes to its package-level Stdout/Stderr
//     (os.Stdout/os.Stderr by default). So those need overriding too.
//   - We use an *os.File for /dev/null rather than io.Discard. With a
//     non-file writer, os/exec creates a pipe that the launched browser
//     (e.g. Chrome) inherits, and cmd.Wait blocks until every process holding
//     the pipe exits, i.e. until the browser is closed. A real file descriptor
//     is handed straight to the child, so there's no pipe to wait on.
func silenceBrowserOutput() {
	silenceOnce.Do(func() {
		if f, err := os.OpenFile(os.DevNull, os.O_WRONLY, 0); err == nil {
			devNull = f
		}
		cliBrowser.Stdout = devNull
		cliBrowser.Stderr = devNull
	})
}

// Open opens url in the user's browser, discarding any output from
// the launcher or browser.
func Open(url string) error {
	silenceBrowserOutput()
	return ghbrowser.New("", devNull, devNull).Browse(url)
}
