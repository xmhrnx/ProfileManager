package main

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/xmhrnx/giode"

	"github.com/xmhrnx/profilemanager/internal/engine"
)

// applyInstallerOptions carries out the choices made in the Windows
// setup program, which saves them as installer-options.json next to
// the executable. They're applied once, on the first run after an
// install; later the user's own settings win.
func applyInstallerOptions(app *giode.App, m *engine.Manager) error {
	if m.Settings().InstallerOptionsApplied {
		return nil
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	data, err := os.ReadFile(filepath.Join(filepath.Dir(exe), "installer-options.json"))
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	var opts struct {
		LaunchAtLogin *bool `json:"launch-at-login"`
	}
	if err := json.Unmarshal(data, &opts); err != nil {
		return err
	}
	if opts.LaunchAtLogin != nil {
		if err := app.SetLaunchAtLogin(*opts.LaunchAtLogin); err != nil {
			return err
		}
	}
	return m.UpdateSettings(func(s *engine.Settings) { s.InstallerOptionsApplied = true })
}
