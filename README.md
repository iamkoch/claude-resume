# claude-resume

> macOS + [Ghostty](https://ghostty.org) only.

Save/restore [Claude Code](https://claude.ai/code) sessions across reboots.

It snapshots the working directory of every live Claude session, then re-opens a Ghostty tab for each and auto-runs `claude --continue` via a small zsh hook.

There are two ways to use it:

- **`save` / `load`** — the blunt tool. One slot, overwritten. A deliberate checkpoint you take before rebooting.
- **`checkin` / `resume`** — the historic tool. A timer takes snapshots for you whenever your open sessions change; `resume` lets you browse that history and pick a point to restore. For when you forget to run `save`.

## Commands

| Command | What it does |
|---|---|
| `save` | Overwrite `sessions.txt` with the cwd of every live Claude session. |
| `load` | Open a Ghostty tab per cwd in `sessions.txt`; the zsh hook runs `claude --continue`. |
| `checkin` | Append a timestamped snapshot, but only if the set of live sessions changed. Timer-friendly. |
| `resume [n]` | List snapshots newest-first and restore one. `n` skips the prompt (`1` = newest). |
| `install-agent [d]` | Run `checkin` on a `launchd` timer every `d` (default `15m`, minimum `1m`). |
| `uninstall-agent` | Remove the timer. |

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

## Manual checkpoints: `save` / `load`

```sh
# Before rebooting (or whenever you want to checkpoint):
claude-resume save

# After rebooting / with a clean Ghostty:
claude-resume load
```

`save` scans `~/.claude/sessions/*.json`, keeps only entries whose PID is still running, and writes the unique cwds (sorted) to `$XDG_STATE_HOME/claude-resume/sessions.txt` (default `~/.local/state/claude-resume/sessions.txt`). There is one slot — each `save` replaces the last.

`load` writes the cwds to `queue.txt`, then drives Ghostty via AppleScript: for each cwd it activates Ghostty, sends **Cmd+T** (new tab in the frontmost window), and types `cd '<path>'` + Return. The `chpwd` zsh hook fires when the shell reaches the target directory, sees `$PWD` in the queue, removes that line, and `exec`s `claude --continue`.

## Automatic check-ins: `checkin`

If you forget to run `save`, let a timer snapshot your sessions for you.

```sh
# Snapshot the current live sessions — but only if the set changed.
claude-resume checkin

# Install a launchd timer (default 15m):
claude-resume install-agent
claude-resume install-agent 1h    # or any duration >= 1m

# Stop it:
claude-resume uninstall-agent
```

`checkin` gathers live session cwds exactly like `save`, then compares the **set** of directories against the newest existing snapshot:

- **Set differs** → writes a new snapshot, named `snap-<UTC timestamp>.txt`.
- **Set identical** → writes nothing, so an idle machine doesn't fill the history.
- **No live sessions** → writes nothing. Restoring zero directories is useless, and it stops overnight check-ins burying your real history.

Comparing the *set* rather than the count matters: closing one project and opening another leaves the count unchanged but is exactly the change you'd want captured.

The newest **100** snapshots are kept; older ones are pruned automatically.

### The launchd agent

`install-agent` writes `~/Library/LaunchAgents/com.iamkoch.claude-resume.plist` and loads it with `launchctl`. It runs `checkin` once immediately (`RunAtLoad`) and then every interval, appending output to `$XDG_STATE_HOME/claude-resume/checkin.log`. Because it's a `launchd` agent it survives reboots and runs even when no terminal is open.

To change the interval, just run `install-agent` again with a new duration — it unloads and reloads the agent in place.

Check it's running, and what it last did:

```sh
launchctl list | grep claude-resume         # second column is the last exit status
tail -f ~/.local/state/claude-resume/checkin.log
```

> **The plist pins the binary's absolute path.** It records wherever `claude-resume` lived when you ran `install-agent`. If you later move or reinstall the binary to a different directory, re-run `install-agent` or the timer will keep invoking the old path.

## Browsing history: `resume`

```sh
# List snapshots (newest first) and pick one:
claude-resume resume

# Restore a specific one without the prompt (1 = newest):
claude-resume resume 2
```

```
Saved session snapshots (newest first):

  [1] 2026-07-28 13:02  6 dir(s)  (+claude-resume +beta -alpha)
  [2] 2026-07-28 12:00  5 dir(s)  (+alpha)
  [3] 2026-07-28 09:15  4 dir(s)

Pick a snapshot to restore [1-3, default 1, q to cancel]:
```

Each row shows the snapshot's local time, how many directories it holds, and what changed versus the snapshot below it (`+added` / `-removed`, by directory basename). Timestamps are stored in UTC and displayed in local time.

At the prompt: a number restores that snapshot, **Enter** takes the newest, and **q** cancels. Restoring goes through the same path as `load` — writing `queue.txt` and opening a Ghostty tab per cwd.

> **Scripted use:** with stdin closed or piped-empty, the prompt falls back to the newest snapshot and *restores it*, opening tabs. Pass an explicit `resume <n>`, or `q`, if you don't want that.

## How the two tiers interact

They keep **separate state and never overwrite each other**:

- `checkin` only writes `snapshots/`. It never touches `sessions.txt`.
- `load` only reads `sessions.txt`, so it always restores your last **manual** `save` — a background check-in can't move it under you.
- `resume` only reads `snapshots/`, so it lists check-in history and not your manual saves.

The trade-off is deliberate: the blunt tool stays predictable, at the cost of the two being separate worlds.

**Accessibility permission:** the first run of `load` (or a `resume` restore) will prompt macOS to allow keystroke injection. Grant it to whichever process is running `claude-resume` (usually Ghostty or your terminal).

## Requirements

- macOS with Ghostty installed
- zsh as your login shell
- Go 1.22+ to build from source

## Files

- `$XDG_STATE_HOME/claude-resume/sessions.txt` — saved cwds (from `save`)
- `$XDG_STATE_HOME/claude-resume/queue.txt` — pending autostart queue (consumed by the hook)
- `$XDG_STATE_HOME/claude-resume/snapshots/snap-<UTC>.txt` — check-in history (browsed by `resume`)
- `$XDG_STATE_HOME/claude-resume/checkin.log` — launchd agent output
- `~/Library/LaunchAgents/com.iamkoch.claude-resume.plist` — the timer (from `install-agent`)

`$XDG_STATE_HOME` defaults to `~/.local/state`.
