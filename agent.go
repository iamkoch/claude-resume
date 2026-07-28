package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const agentLabel = "com.iamkoch.claude-resume"

const defaultInterval = 15 * time.Minute

func launchAgentPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, "Library", "LaunchAgents", agentLabel+".plist"), nil
}

// runInstallAgent writes a LaunchAgent plist that runs `checkin` on an
// interval and loads it. An optional arg sets the interval (e.g. 15m, 30m).
func runInstallAgent(args []string) error {
	interval := defaultInterval
	if len(args) > 0 {
		d, err := time.ParseDuration(args[0])
		if err != nil {
			return fmt.Errorf("invalid interval %q: %w", args[0], err)
		}
		if d < time.Minute {
			return fmt.Errorf("interval too small: %s (minimum 1m)", d)
		}
		interval = d
	}

	exe, err := os.Executable()
	if err != nil {
		return err
	}
	if resolved, err := filepath.EvalSymlinks(exe); err == nil {
		exe = resolved
	}

	logDir, err := ensureStateDir()
	if err != nil {
		return err
	}
	logPath := filepath.Join(logDir, "checkin.log")

	plistPath, err := launchAgentPath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(plistPath), 0o755); err != nil {
		return err
	}

	plist := renderPlist(exe, logPath, int(interval.Seconds()))
	if err := os.WriteFile(plistPath, []byte(plist), 0o644); err != nil {
		return err
	}

	// Reload: unload first (ignore errors if not loaded), then load.
	_ = exec.Command("launchctl", "unload", plistPath).Run()
	load := exec.Command("launchctl", "load", plistPath)
	load.Stdout = os.Stdout
	load.Stderr = os.Stderr
	if err := load.Run(); err != nil {
		return fmt.Errorf("launchctl load: %w", err)
	}

	fmt.Printf("installed LaunchAgent %s\n", plistPath)
	fmt.Printf("running `%s checkin` every %s\n", exe, interval)
	fmt.Printf("logs: %s\n", logPath)
	fmt.Printf("browse snapshots with `claude-resume resume`\n")
	return nil
}

func runUninstallAgent() error {
	plistPath, err := launchAgentPath()
	if err != nil {
		return err
	}
	if _, statErr := os.Stat(plistPath); os.IsNotExist(statErr) {
		fmt.Printf("no LaunchAgent installed at %s\n", plistPath)
		return nil
	}
	_ = exec.Command("launchctl", "unload", plistPath).Run()
	if err := os.Remove(plistPath); err != nil {
		return err
	}
	fmt.Printf("removed LaunchAgent %s\n", plistPath)
	return nil
}

func renderPlist(exe, logPath string, intervalSeconds int) string {
	return fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>Label</key>
	<string>%s</string>
	<key>ProgramArguments</key>
	<array>
		<string>%s</string>
		<string>checkin</string>
	</array>
	<key>StartInterval</key>
	<integer>%d</integer>
	<key>RunAtLoad</key>
	<true/>
	<key>StandardOutPath</key>
	<string>%s</string>
	<key>StandardErrorPath</key>
	<string>%s</string>
</dict>
</plist>
`, agentLabel, plistXMLEscape(exe), intervalSeconds, plistXMLEscape(logPath), plistXMLEscape(logPath))
}

func plistXMLEscape(s string) string {
	s = strings.ReplaceAll(s, "&", "&amp;")
	s = strings.ReplaceAll(s, "<", "&lt;")
	s = strings.ReplaceAll(s, ">", "&gt;")
	return s
}
