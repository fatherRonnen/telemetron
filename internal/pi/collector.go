// SPDX-License-Identifier: Apache-2.0

// Package pi registers the "pi" collector mode for the pi (roundhouse)
// coding agent. It reuses the openclaw collector logic since the session
// file format is structurally identical, differing only in the default
// session directory path.
package pi

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/inceptionstack/telemetron/internal/collectorapi"
	"github.com/inceptionstack/telemetron/internal/config"
	"github.com/inceptionstack/telemetron/internal/openclaw"
	"github.com/inceptionstack/telemetron/internal/status"
	"github.com/mitchellh/mapstructure"
)

const Mode = "pi"

func init() {
	collectorapi.Register(collectorapi.Spec{
		Name:          Mode,
		Description:   "Pi (roundhouse) coding agent session tailer",
		Factory:       newCollector,
		DecodeFn:      decodeConfig,
		DefaultConfig: defaultConfig,
	})
}

// Config mirrors openclaw.Config since the collector logic is identical.
type Config struct {
	SessionDir    string        `mapstructure:"session_dir" yaml:"session_dir"`
	FlushInterval time.Duration `mapstructure:"flush_interval" yaml:"flush_interval"`
	ScanInterval  time.Duration `mapstructure:"scan_interval" yaml:"scan_interval"`
	StateFile     string        `mapstructure:"state_file" yaml:"state_file"`
}

func newCollector(rawConfig any, store *status.Store, _ config.Config) (collectorapi.Collector, error) {
	decoded, err := decodeConfig(rawConfig)
	if err != nil {
		return nil, err
	}
	cfg := decoded.(Config)
	// Delegate to the openclaw collector with our config values.
	return openclaw.NewCollector(openclaw.Config{
		SessionDir:    cfg.SessionDir,
		FlushInterval: cfg.FlushInterval,
		ScanInterval:  cfg.ScanInterval,
		StateFile:     cfg.StateFile,
	}, store)
}

func decodeConfig(raw any) (any, error) {
	cfg := Config{}
	decoder, err := mapstructure.NewDecoder(&mapstructure.DecoderConfig{
		DecodeHook:       mapstructure.StringToTimeDurationHookFunc(),
		ErrorUnused:      true,
		Result:           &cfg,
		TagName:          "mapstructure",
		WeaklyTypedInput: true,
	})
	if err != nil {
		return nil, err
	}
	if err := decoder.Decode(raw); err != nil {
		return nil, err
	}
	if strings.TrimSpace(cfg.SessionDir) == "" {
		return nil, fmt.Errorf("pi.session_dir is required")
	}
	if cfg.FlushInterval <= 0 {
		return nil, fmt.Errorf("pi.flush_interval must be > 0")
	}
	if cfg.ScanInterval <= 0 {
		return nil, fmt.Errorf("pi.scan_interval must be > 0")
	}
	if strings.TrimSpace(cfg.StateFile) == "" {
		return nil, fmt.Errorf("pi.state_file is required")
	}
	return cfg, nil
}

func defaultConfig(paths config.Paths) any {
	return Config{
		SessionDir:    defaultSessionDir(),
		FlushInterval: 15 * time.Second,
		ScanInterval:  15 * time.Second,
		StateFile:     filepath.Join(paths.StateDir, "pi.state.json"),
	}
}

func defaultSessionDir() string {
	return resolveSessionDir(runtime.GOOS, os.Getenv("HOME"))
}

func resolveSessionDir(goos, home string) string {
	home = strings.TrimSpace(home)
	if home == "" {
		return ""
	}
	// Pi/roundhouse stores sessions at ~/.roundhouse/sessions/main/
	return filepath.Join(home, ".roundhouse", "sessions", "main")
}
