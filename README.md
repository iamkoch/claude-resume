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

**Accessibility permission:** the first run of `load` will prompt macOS to allow keystroke injection. Grant it to whichever process is running `claude-resume` (usually Ghostty or your terminal).

## Requirements

- macOS with Ghostty installed
- zsh as your login shell
- Go 1.22+ to build from source

## Files

- `$XDG_STATE_HOME/claude-resume/sessions.txt` — saved cwds
- `$XDG_STATE_HOME/claude-resume/queue.txt` — pending autostart queue (consumed by the hook)
