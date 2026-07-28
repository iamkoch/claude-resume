package main

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"
)

func runLoad() error {
	src, err := sessionsFilePath()
	if err != nil {
		return err
	}
	cwds, err := readLines(src)
	if err != nil {
		if os.IsNotExist(err) {
			fmt.Printf("no saved sessions at %s — run `claude-resume save` first\n", src)
			return nil
		}
		return err
	}
	if len(cwds) == 0 {
		fmt.Printf("no saved sessions in %s\n", src)
		return nil
	}
	return restore(cwds)
}

// restore queues the given cwds for the zsh autostart hook and opens a
// Ghostty tab for each, cd-ing into the directory.
func restore(cwds []string) error {
	if _, err := ensureStateDir(); err != nil {
		return err
	}
	queue, err := queueFilePath()
	if err != nil {
		return err
	}
	if err := writeLinesAtomic(queue, cwds); err != nil {
		return fmt.Errorf("write queue: %w", err)
	}

	for i, cwd := range cwds {
		if err := openGhosttyTab(cwd, i == 0); err != nil {
			fmt.Fprintf(os.Stderr, "warn: open %s: %v\n", cwd, err)
		}
		time.Sleep(250 * time.Millisecond)
	}

	fmt.Printf("opened %d tab(s); claude --continue will autostart via the zsh chpwd hook\n", len(cwds))
	return nil
}

func openGhosttyTab(cwd string, first bool) error {
	shellCmd := "cd " + shellSingleQuote(cwd)
	preDelay := 0.05
	if first {
		preDelay = 0.3
	}

	script := fmt.Sprintf(`
tell application "Ghostty" to activate
delay %.2f
tell application "System Events"
    keystroke "t" using command down
    delay 0.15
    keystroke %s
    key code 36
end tell
`, preDelay, appleScriptString(shellCmd))

	cmd := exec.Command("osascript", "-e", script)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func shellSingleQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

func appleScriptString(s string) string {
	s = strings.ReplaceAll(s, `\`, `\\`)
	s = strings.ReplaceAll(s, `"`, `\"`)
	return `"` + s + `"`
}
