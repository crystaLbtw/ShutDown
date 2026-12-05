//go:build windows

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// ---------- user settings (portable: next to the exe, fallback %APPDATA%) ----------

type settings struct {
	Lang string // "ro", "ru", "en"
	Dark bool
	Bg   bool
}

const settingsName = "ShutDown.ini"

func settingsPaths() []string {
	var p []string
	if exe := exePath(); exe != "" {
		p = append(p, filepath.Join(filepath.Dir(exe), settingsName))
	}
	if ad := os.Getenv("APPDATA"); ad != "" {
		p = append(p, filepath.Join(ad, "ShutDown", settingsName))
	}
	return p
}

func loadSettings() settings {
	s := settings{Lang: "ro", Dark: true, Bg: true}
	for _, path := range settingsPaths() {
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		for _, line := range strings.Split(string(data), "\n") {
			k, v, ok := strings.Cut(strings.TrimSpace(line), "=")
			if !ok {
				continue
			}
			k, v = strings.ToLower(strings.TrimSpace(k)), strings.ToLower(strings.TrimSpace(v))
			switch k {
			case "lang":
				if _, ok := langs[v]; ok {
					s.Lang = v
				}
			case "theme":
				s.Dark = v != "light"
			case "background":
				s.Bg = v != "off"
			}
		}
		break
	}
	return s
}

func saveSettings(s settings) {
	theme, bg := "dark", "on"
	if !s.Dark {
		theme = "light"
	}
	if !s.Bg {
		bg = "off"
	}
	data := []byte(fmt.Sprintf("; ShutDown settings\r\nlang=%s\r\ntheme=%s\r\nbackground=%s\r\n", s.Lang, theme, bg))
	for _, path := range settingsPaths() {
		_ = os.MkdirAll(filepath.Dir(path), 0o755)
		if os.WriteFile(path, data, 0o644) == nil {
			return
		}
	}
}

// ---------- scheduled shutdown (so the countdown survives closing the app) ----------

type schedState struct {
	Action  string // "s" = shutdown, "r" = restart
	Target  time.Time
	Created time.Time
}

func statePath() string { return filepath.Join(os.TempDir(), "ShutDown_crystaL.state") }

func saveState(s *schedState) {
	_ = os.WriteFile(statePath(), []byte(fmt.Sprintf("%s %d %d", s.Action, s.Target.Unix(), s.Created.Unix())), 0o644)
}

func clearState() { _ = os.Remove(statePath()) }

func loadState() *schedState {
	data, err := os.ReadFile(statePath())
	if err != nil {
		return nil
	}
	f := strings.Fields(string(data))
	if len(f) != 3 || (f[0] != "s" && f[0] != "r") {
		clearState()
		return nil
	}
	t, err1 := strconv.ParseInt(f[1], 10, 64)
	c, err2 := strconv.ParseInt(f[2], 10, 64)
	if err1 != nil || err2 != nil {
		clearState()
		return nil
	}
	now := time.Now()
	target, created := time.Unix(t, 0), time.Unix(c, 0)
	boot := now.Add(-time.Duration(tickCount64()) * time.Millisecond)
	// Stale if already past, or if the PC was restarted after scheduling
	// (a reboot wipes pending shutdowns).
	if !target.After(now) || created.Before(boot.Add(-30*time.Second)) {
		clearState()
		return nil
	}
	return &schedState{Action: f[0], Target: target, Created: created}
}
