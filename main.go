package main

import (
	"fmt"
	"os"
)

const usage = `claude-resume — save/restore Claude Code sessions across reboots

Usage:
  claude-resume save              snapshot the cwd of every live Claude session
  claude-resume load              open a Ghostty tab per saved cwd; the zsh hook runs claude --continue
  claude-resume checkin           save a snapshot only if the set of live sessions changed (timer-friendly)
  claude-resume resume [n]        list snapshots and restore one (n = newest..oldest, 1 = newest)
  claude-resume install-agent [d] run checkin on a launchd timer every d (default 15m)
  claude-resume uninstall-agent   remove the launchd timer
  claude-resume next-target       pop the next queued cwd (used by the zsh hook)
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
	case "checkin":
		err = runCheckin()
	case "resume":
		err = runResume(os.Args[2:])
	case "next-target":
		err = runNextTarget()
	case "install-agent":
		err = runInstallAgent(os.Args[2:])
	case "uninstall-agent":
		err = runUninstallAgent()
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
