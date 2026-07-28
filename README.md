# claude-resume

> macOS + [Ghostty](https://ghostty.org) only.

Save/restore [Claude Code](https://claude.ai/code) sessions across reboots.

One command snapshots the working directory of every live Claude session. Another re-opens a Ghostty tab for each and auto-runs `claude --continue` via a small zsh hook.

## Install

```sh
go install github.com/iamkoch/claude-resume@latest
```

Then add the autostart hook to your `~/.zshrc`:

```zsh
# claude-resume autostart hook
_claude_resume_autostart() {
  local queue="${XDG_STATE_HOME:-$HOME/.local/state}/claude-resume/queue.txt"
  [[ -f "$queue" ]] || return
  if grep -Fxq "$PWD" "$queue" 2>/dev/null; then
    local tmp="${queue}.tmp.$$"
    grep -Fxv "$PWD" "$queue" > "$tmp" && mv "$tmp" "$queue"
    [[ -s "$queue" ]] || rm -f "$queue"
    exec claude --continue
  fi
}
autoload -Uz add-zsh-hook
add-zsh-hook chpwd _claude_resume_autostart
_claude_resume_autostart
```

## Usage

```sh
# Before rebooting (or whenever you want to checkpoint):
claude-resume save

# After rebooting / with a clean Ghostty:
claude-resume load
```

`save` scans `~/.claude/sessions/*.json`, keeps only entries whose PID is still running, and writes the unique cwds (sorted) to `$XDG_STATE_HOME/claude-resume/sessions.txt` (default `~/.local/state/claude-resume/sessions.txt`).

`load` writes the cwds to `queue.txt`, then drives Ghostty via AppleScript: for each cwd it activates Ghostty, sends **Cmd+T** (new tab in the frontmost window), and types `cd '<path>'` + Return. The `chpwd` zsh hook fires when the shell reaches the target directory, sees `$PWD` in the queue, removes that line, and `exec`s `claude --continue`.

## Automatic check-ins

If you forget to run `save`, let a timer snapshot your sessions for you.

```sh
# Snapshot the current set of live sessions — but only if it changed
# since the last snapshot. Safe to run on a timer.
claude-resume checkin

# Install a launchd timer that runs `checkin` every 15 minutes (default):
claude-resume install-agent
claude-resume install-agent 30m   # or any duration >= 1m

# Stop it:
claude-resume uninstall-agent
```

`checkin` gathers the live session cwds exactly like `save`, compares the **set** of directories to the most recent snapshot, and writes a new timestamped snapshot only when it differs. Empty sets (no live sessions) are never snapshotted, and the newest 100 snapshots are kept.

`install-agent` writes a LaunchAgent to `~/Library/LaunchAgents/com.iamkoch.claude-resume.plist` and loads it with `launchctl`. It runs `claude-resume checkin` on the interval (and once at load), logging to `$XDG_STATE_HOME/claude-resume/checkin.log`. Because it's a `launchd` agent, it survives reboots and runs even when no terminal is open.

## Browsing and restoring snapshots

```sh
# List snapshots (newest first) and pick one to restore:
claude-resume resume

# Restore a specific one without the prompt (1 = newest):
claude-resume resume 2
```

`resume` shows each snapshot's time, directory count, and what changed versus the previous snapshot (`+added -removed`, by directory basename). Picking one restores it exactly like `load` — writing `queue.txt` and opening a Ghostty tab per cwd. `save` and `load` are unchanged, so the original one-shot workflow still works.

**Accessibility permission:** the first run of `load` will prompt macOS to allow keystroke injection. Grant it to whichever process is running `claude-resume` (usually Ghostty or your terminal).

## Requirements

- macOS with Ghostty installed
- zsh as your login shell
- Go 1.22+ to build from source

## Files

- `$XDG_STATE_HOME/claude-resume/sessions.txt` — saved cwds (from `save`)
- `$XDG_STATE_HOME/claude-resume/queue.txt` — pending autostart queue (consumed by the hook)
- `$XDG_STATE_HOME/claude-resume/snapshots/snap-<timestamp>.txt` — check-in history (browsed by `resume`)
- `$XDG_STATE_HOME/claude-resume/checkin.log` — launchd agent output
- `~/Library/LaunchAgents/com.iamkoch.claude-resume.plist` — the timer (from `install-agent`)
