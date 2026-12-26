// Package config resolves XDG paths and loads the optional user config.
package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/BurntSushi/toml"
)

// Paths are the resolved XDG locations for vocb.
type Paths struct {
	ConfigDir  string
	ConfigFile string
	DataDir    string
	DBFile     string
}

// ResolvePaths follows the XDG Base Directory Specification. Relative or empty
// XDG variables fall back to their standard defaults under the home directory.
func ResolvePaths() (Paths, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return Paths{}, fmt.Errorf("resolve home directory: %w", err)
	}
	configHome := xdgDir("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	dataHome := xdgDir("XDG_DATA_HOME", filepath.Join(home, ".local", "share"))
	configDir := filepath.Join(configHome, "vocb")
	dataDir := filepath.Join(dataHome, "vocb")
	return Paths{
		ConfigDir:  configDir,
		ConfigFile: filepath.Join(configDir, "config.toml"),
		DataDir:    dataDir,
		DBFile:     filepath.Join(dataDir, "vocb.db"),
	}, nil
}

func xdgDir(env, fallback string) string {
	if value := os.Getenv(env); value != "" && filepath.IsAbs(value) {
		return value
	}
	return fallback
}

// Result is the outcome of loading a config file. Missing files are not an
// error and produce no warning. Any malformed or unknown config is ignored as
// a whole, with warnings explaining why.
type Result struct {
	Overrides map[string]map[string]string
	Warnings  []string
}

type fileConfig struct {
	Keys map[string]map[string]string `toml:"keys"`
}

// Load reads path and returns keybinding overrides. It never fails the app: a
// missing, unreadable, malformed, or unknown config yields warnings and no
// overrides so the defaults remain usable.
func Load(path string) Result {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return Result{}
	}
	if err != nil {
		return Result{Warnings: []string{fmt.Sprintf("cannot read %s: %v", path, err)}}
	}

	var raw fileConfig
	meta, err := toml.Decode(string(data), &raw)
	if err != nil {
		return Result{Warnings: []string{fmt.Sprintf("cannot parse %s: %v", path, err)}}
	}
	if undecoded := meta.Undecoded(); len(undecoded) > 0 {
		names := make([]string, 0, len(undecoded))
		for _, key := range undecoded {
			names = append(names, key.String())
		}
		sort.Strings(names)
		return Result{Warnings: []string{
			fmt.Sprintf("unknown config keys in %s: %s", path, strings.Join(names, ", ")),
		}}
	}
	if len(raw.Keys) == 0 {
		return Result{}
	}
	return Result{Overrides: raw.Keys}
}
