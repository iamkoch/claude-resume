package main

import (
	"fmt"
	"os"
)

const usage = `claude-resume — save/restore Claude Code sessions across reboots

Usage:
  claude-resume save    snapshot the cwd of every live Claude session
  claude-resume load    open a Ghostty tab per saved cwd; the zsh hook runs claude --continue
`

func main() {
	if len(os.Args) < 2 {
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}

	var err error
	switch os.Args[1] {
	case "save":
		err = runSave()
	case "load":
		err = runLoad()
	case "-h", "--help", "help":
		fmt.Print(usage)
		return
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n\n%s", os.Args[1], usage)
		os.Exit(2)
	}

	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
