// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

// Package autostart provides a 100% pure-Go (CGO_ENABLED=0), zero-sibling-dependency
// cross-platform Launch-at-Login manager across Linux (XDG autostart .desktop),
// macOS (~/Library/LaunchAgents/*.plist), and Windows (HKCU Run registry).
package autostart

import (
	"encoding/xml"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

// Backend abstracts cross-platform Launch-at-Login storage across Linux, macOS, Windows, or tests.
type Backend interface {
	Location() (string, error)
	IsEnabled() (bool, error)
	Enable() error
	Disable() error
}

// WinRegistryBackend abstracts Windows HKCU Run registry operations for deterministic testing.
type WinRegistryBackend interface {
	GetRunValue(name string) (string, bool, error)
	SetRunValue(name string, command string) error
	DeleteRunValue(name string) error
}

// Config identifies the application and target OS overrides for Launch-at-Login registration.
type Config struct {
	AppID          string // e.g. "com.acme.studio" (used for macOS plist & Linux .desktop)
	DisplayName    string // e.g. "Acme Studio" (used for .desktop Name & Windows Run value)
	Description    string // Optional comment in Linux .desktop entry
	ExecutablePath string // Defaults to os.Executable()
	ExtraArgs      []string
	GOOS           string
	BaseDir        string // Optional override for autostart directory in tests
	WinRegistry    WinRegistryBackend
	Backend        Backend
}

func (c Config) normalized() (goos, appID, displayName, exe string, args []string, err error) {
	goos = strings.ToLower(strings.TrimSpace(c.GOOS))
	if goos == "" {
		goos = runtime.GOOS
	}
	appID = strings.TrimSpace(c.AppID)
	displayName = strings.TrimSpace(c.DisplayName)
	if displayName == "" {
		displayName = appID
	}
	if appID == "" {
		appID = strings.ToLower(strings.ReplaceAll(displayName, " ", "-"))
	}
	if appID == "" {
		return "", "", "", "", nil, errors.New("autostart: AppID or DisplayName is required")
	}
	if strings.ContainsAny(appID, `/\`) || strings.Contains(appID, "..") {
		return "", "", "", "", nil, errors.New("autostart: AppID cannot contain path separators or traversal")
	}
	exe = strings.TrimSpace(c.ExecutablePath)
	if exe == "" {
		rawExe, eErr := os.Executable()
		if eErr != nil || strings.TrimSpace(rawExe) == "" {
			return "", "", "", "", nil, fmt.Errorf("autostart: resolve executable path: %w", eErr)
		}
		if realExe, rErr := filepath.EvalSymlinks(rawExe); rErr == nil && strings.TrimSpace(realExe) != "" {
			rawExe = realExe
		}
		exe = rawExe
	}
	if len(c.ExtraArgs) > 0 {
		args = append([]string(nil), c.ExtraArgs...)
	} else {
		args = []string{"--autostart"}
	}
	return goos, appID, displayName, exe, args, nil
}

// EntryLocation returns the OS-native autostart file path (Linux/macOS) or registry key (Windows).
func EntryLocation(cfg Config) (string, error) {
	if cfg.Backend != nil {
		return cfg.Backend.Location()
	}
	goos, appID, displayName, _, _, err := cfg.normalized()
	if err != nil {
		return "", err
	}
	switch goos {
	case "windows":
		if strings.TrimSpace(cfg.BaseDir) != "" && cfg.WinRegistry == nil {
			return filepath.Join(cfg.BaseDir, "win_hkcu_run.txt"), nil
		}
		return `HKCU\Software\Microsoft\Windows\CurrentVersion\Run\` + displayName, nil
	case "darwin":
		dir, err := resolveMacLaunchAgentsDir(cfg.BaseDir)
		if err != nil {
			return "", err
		}
		return filepath.Join(dir, appID+".plist"), nil
	default:
		dir, err := resolveLinuxAutostartDir(cfg.BaseDir)
		if err != nil {
			return "", err
		}
		return filepath.Join(dir, appID+".desktop"), nil
	}
}

// IsEnabled reports whether the application is currently registered for Launch-at-Login.
func IsEnabled(cfg Config) (bool, error) {
	if cfg.Backend != nil {
		return cfg.Backend.IsEnabled()
	}
	goos, _, displayName, _, _, err := cfg.normalized()
	if err != nil {
		return false, err
	}
	switch goos {
	case "windows":
		reg := resolveWinBackend(cfg)
		if reg == nil {
			return false, errors.New("autostart: Windows registry backend unavailable")
		}
		val, ok, err := reg.GetRunValue(displayName)
		return ok && strings.TrimSpace(val) != "", err
	default:
		loc, err := EntryLocation(cfg)
		if err != nil {
			return false, err
		}
		st, err := os.Stat(loc)
		if err != nil {
			if os.IsNotExist(err) {
				return false, nil
			}
			return false, err
		}
		return !st.IsDir(), nil
	}
}

// Enable registers the application for Launch-at-Login.
func Enable(cfg Config) error {
	if cfg.Backend != nil {
		return cfg.Backend.Enable()
	}
	goos, appID, displayName, exe, args, err := cfg.normalized()
	if err != nil {
		return err
	}
	switch goos {
	case "windows":
		reg := resolveWinBackend(cfg)
		if reg == nil {
			return errors.New("autostart: Windows registry backend unavailable")
		}
		cmdLine := formatWinCommand(exe, args)
		return reg.SetRunValue(displayName, cmdLine)

	case "darwin":
		loc, err := EntryLocation(cfg)
		if err != nil {
			return err
		}
		if err := os.MkdirAll(filepath.Dir(loc), 0o755); err != nil {
			return err
		}
		content := buildMacOSPlist(appID, exe, args)
		return os.WriteFile(loc, []byte(content), 0o644)

	default:
		loc, err := EntryLocation(cfg)
		if err != nil {
			return err
		}
		if err := os.MkdirAll(filepath.Dir(loc), 0o755); err != nil {
			return err
		}
		desc := strings.TrimSpace(cfg.Description)
		if desc == "" {
			desc = displayName + " autostart entry"
		}
		content := buildLinuxDesktop(displayName, desc, exe, args)
		return os.WriteFile(loc, []byte(content), 0o644)
	}
}

// Disable removes the application's Launch-at-Login registration.
func Disable(cfg Config) error {
	if cfg.Backend != nil {
		return cfg.Backend.Disable()
	}
	goos, _, displayName, _, _, err := cfg.normalized()
	if err != nil {
		return err
	}
	switch goos {
	case "windows":
		reg := resolveWinBackend(cfg)
		if reg == nil {
			return errors.New("autostart: Windows registry backend unavailable")
		}
		return reg.DeleteRunValue(displayName)
	default:
		loc, err := EntryLocation(cfg)
		if err != nil {
			return err
		}
		if err := os.Remove(loc); err != nil && !os.IsNotExist(err) {
			return err
		}
		return nil
	}
}

// SetEnabled enables or disables Launch-at-Login based on on.
func SetEnabled(cfg Config, on bool) error {
	if on {
		return Enable(cfg)
	}
	return Disable(cfg)
}

func resolveLinuxAutostartDir(baseDir string) (string, error) {
	if strings.TrimSpace(baseDir) != "" {
		return strings.TrimSpace(baseDir), nil
	}
	if xdg := strings.TrimSpace(os.Getenv("XDG_CONFIG_HOME")); xdg != "" {
		return filepath.Join(xdg, "autostart"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".config", "autostart"), nil
}

func resolveMacLaunchAgentsDir(baseDir string) (string, error) {
	if strings.TrimSpace(baseDir) != "" {
		return strings.TrimSpace(baseDir), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, "Library", "LaunchAgents"), nil
}

func sanitizeDesktopValue(v string) string {
	v = strings.ReplaceAll(v, "\r", " ")
	v = strings.ReplaceAll(v, "\n", " ")
	return strings.TrimSpace(v)
}

func buildLinuxDesktop(name, desc, exe string, args []string) string {
	execParts := []string{quoteDesktopArg(exe)}
	for _, a := range args {
		execParts = append(execParts, quoteDesktopArg(a))
	}
	return fmt.Sprintf("[Desktop Entry]\nType=Application\nVersion=1.0\nName=%s\nComment=%s\nExec=%s\nTerminal=false\nX-GNOME-Autostart-enabled=true\n",
		sanitizeDesktopValue(name), sanitizeDesktopValue(desc), strings.Join(execParts, " "))
}

func quoteDesktopArg(s string) string {
	s = strings.ReplaceAll(s, "%", "%%")
	if strings.ContainsAny(s, " \t\"\\$`") {
		esc := strings.ReplaceAll(s, `\`, `\\`)
		esc = strings.ReplaceAll(esc, `"`, `\"`)
		esc = strings.ReplaceAll(esc, "$", `\$`)
		esc = strings.ReplaceAll(esc, "`", "\\`")
		return `"` + esc + `"`
	}
	return s
}

func buildMacOSPlist(label, exe string, args []string) string {
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n")
	b.WriteString(`<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">` + "\n")
	b.WriteString("<plist version=\"1.0\">\n<dict>\n")
	b.WriteString("\t<key>Label</key>\n\t<string>")
	_ = xml.EscapeText(&b, []byte(label))
	b.WriteString("</string>\n\t<key>ProgramArguments</key>\n\t<array>\n")
	for _, item := range append([]string{exe}, args...) {
		b.WriteString("\t\t<string>")
		_ = xml.EscapeText(&b, []byte(item))
		b.WriteString("</string>\n")
	}
	b.WriteString("\t</array>\n\t<key>RunAtLoad</key>\n\t<true/>\n</dict>\n</plist>\n")
	return b.String()
}

func quoteWinArg(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	bs := 0
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '\\':
			bs++
		case '"':
			for j := 0; j < bs*2+1; j++ {
				b.WriteByte('\\')
			}
			b.WriteByte('"')
			bs = 0
		default:
			for j := 0; j < bs; j++ {
				b.WriteByte('\\')
			}
			bs = 0
			b.WriteByte(s[i])
		}
	}
	for j := 0; j < bs*2; j++ {
		b.WriteByte('\\')
	}
	b.WriteByte('"')
	return b.String()
}

func formatWinCommand(exe string, args []string) string {
	parts := []string{quoteWinArg(exe)}
	for _, a := range args {
		if a == "" || strings.ContainsAny(a, " \t\"") {
			parts = append(parts, quoteWinArg(a))
		} else {
			parts = append(parts, a)
		}
	}
	return strings.Join(parts, " ")
}

func resolveWinBackend(cfg Config) WinRegistryBackend {
	if cfg.WinRegistry != nil {
		return cfg.WinRegistry
	}
	if strings.TrimSpace(cfg.BaseDir) != "" {
		return fileMockRegBackend{path: filepath.Join(cfg.BaseDir, "win_hkcu_run.txt")}
	}
	if runtime.GOOS == "windows" {
		return regExeBackend{}
	}
	return nil
}

type regExeBackend struct{}

const hkcuRunKey = `HKCU\Software\Microsoft\Windows\CurrentVersion\Run`

func parseRegQueryValue(output, name string) (string, bool) {
	for _, rawLine := range strings.Split(output, "\n") {
		line := strings.TrimSpace(rawLine)
		if line == "" || !strings.HasPrefix(strings.ToLower(line), strings.ToLower(name)) {
			continue
		}
		if idx := strings.Index(line, "REG_SZ"); idx >= 0 {
			val := strings.TrimSpace(line[idx+len("REG_SZ"):])
			return val, val != ""
		}
		if idx := strings.Index(line, "REG_EXPAND_SZ"); idx >= 0 {
			val := strings.TrimSpace(line[idx+len("REG_EXPAND_SZ"):])
			return val, val != ""
		}
	}
	return "", false
}

func (regExeBackend) GetRunValue(name string) (string, bool, error) {
	cmd := exec.Command("reg.exe", "query", hkcuRunKey, "/v", name)
	hideConsoleWindow(cmd)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", false, nil
	}
	val, ok := parseRegQueryValue(string(out), name)
	return val, ok, nil
}

func (regExeBackend) SetRunValue(name, command string) error {
	cmd := exec.Command("reg.exe", "add", hkcuRunKey, "/v", name, "/t", "REG_SZ", "/d", command, "/f")
	hideConsoleWindow(cmd)
	return cmd.Run()
}

func (regExeBackend) DeleteRunValue(name string) error {
	cmd := exec.Command("reg.exe", "delete", hkcuRunKey, "/v", name, "/f")
	hideConsoleWindow(cmd)
	_ = cmd.Run()
	return nil
}

type fileMockRegBackend struct{ path string }

func (f fileMockRegBackend) GetRunValue(name string) (string, bool, error) {
	raw, err := os.ReadFile(f.path)
	if err != nil {
		if os.IsNotExist(err) {
			return "", false, nil
		}
		return "", false, err
	}
	prefix := name + "="
	for _, line := range strings.Split(string(raw), "\n") {
		if strings.HasPrefix(line, prefix) {
			return strings.TrimPrefix(line, prefix), true, nil
		}
	}
	return "", false, nil
}

func (f fileMockRegBackend) SetRunValue(name, command string) error {
	if err := os.MkdirAll(filepath.Dir(f.path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(f.path, []byte(name+"="+command+"\n"), 0o644)
}

func (f fileMockRegBackend) DeleteRunValue(name string) error {
	if err := os.Remove(f.path); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}
