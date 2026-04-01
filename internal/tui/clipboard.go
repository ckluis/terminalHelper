package tui

import (
	"fmt"
	"io"
	"os/exec"
	"runtime"
	"strings"
)

func newCommand(name string, args ...string) *exec.Cmd {
	path, err := exec.LookPath(name)
	if err != nil {
		return nil
	}
	return exec.Command(path, args...)
}

func stringReader(s string) io.Reader {
	return strings.NewReader(s)
}

// copyToClipboard copies text to the system clipboard.
func copyToClipboard(text string) {
	switch runtime.GOOS {
	case "darwin":
		cmd := newCommand("pbcopy")
		if cmd != nil {
			cmd.Stdin = stringReader(text)
			cmd.Run()
		}
	case "linux":
		// Try wayland first, then X11
		for _, tool := range [][]string{
			{"wl-copy"},
			{"xclip", "-selection", "clipboard"},
			{"xsel", "--clipboard", "--input"},
		} {
			cmd := newCommand(tool[0], tool[1:]...)
			if cmd != nil {
				cmd.Stdin = stringReader(text)
				if cmd.Run() == nil {
					return
				}
			}
		}
	}
}

// runInNewTerminal opens a new terminal window and runs the command.
// On macOS, uses AppleScript to open Terminal.app.
// On Linux, tries common terminal emulators.
func runInNewTerminal(command string) {
	switch runtime.GOOS {
	case "darwin":
		// Use AppleScript to open a new Terminal.app window with the command
		script := fmt.Sprintf(`tell application "Terminal"
	activate
	do script "%s"
end tell`, escapeAppleScript(command))
		cmd := newCommand("osascript", "-e", script)
		if cmd != nil {
			cmd.Run()
		}
	case "linux":
		// Try common terminal emulators
		terminals := [][]string{
			{"gnome-terminal", "--", "bash", "-c", command + "; exec bash"},
			{"konsole", "-e", "bash", "-c", command + "; exec bash"},
			{"xterm", "-e", "bash", "-c", command + "; exec bash"},
		}
		for _, t := range terminals {
			cmd := newCommand(t[0], t[1:]...)
			if cmd != nil {
				if cmd.Start() == nil {
					return
				}
			}
		}
	}
}

// escapeAppleScript escapes a string for use inside AppleScript double quotes.
func escapeAppleScript(s string) string {
	s = strings.ReplaceAll(s, `\`, `\\`)
	s = strings.ReplaceAll(s, `"`, `\"`)
	return s
}
