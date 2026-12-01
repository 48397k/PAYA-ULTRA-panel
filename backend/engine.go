
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

type Engine struct {
	Config Config
	DB     *Database
}

func (e *Engine) Version() (string, error) {
	out, err := exec.Command(
		e.Config.EngineBinary,
		"version",
	).CombinedOutput()

	return strings.TrimSpace(string(out)), err
}

func (e *Engine) Validate(path string) error {
	var args []string

	switch e.Config.Engine {
	case "sing-box":
		args = []string{"check", "-c", path}
	case "xray":
		args = []string{"run", "-test", "-config", path}
	default:
		return fmt.Errorf("unsupported engine: %s", e.Config.Engine)
	}

	out, err := exec.Command(
		e.Config.EngineBinary,
		args...,
	).CombinedOutput()

	if err != nil {
		return fmt.Errorf(
			"configuration validation failed: %s",
			strings.TrimSpace(string(out)),
		)
	}

	return nil
}

func (e *Engine) BuildConfig() ([]byte, error) {
	clients := e.DB.GetClients()

	if e.Config.Engine == "sing-box" {
		type User struct {
			Name string `json:"name"`
			UUID string `json:"uuid"`
		}

		type Reality struct {
			Enabled    bool     `json:"enabled"`
			Handshake  any      `json:"handshake"`
			PrivateKey string   `json:"private_key"`
			ShortID    []string `json:"short_id"`
		}

		type TLS struct {
			Enabled  bool    `json:"enabled"`
			ServerName string `json:"server_name"`
			Reality  Reality `json:"reality"`
		}

		type Inbound struct {
			Type       string `json:"type"`
			Tag        string `json:"tag"`
			Listen     string `json:"listen"`
			ListenPort int    `json:"listen_port"`
			Users      []User `json:"users"`
			TLS        TLS    `json:"tls"`
		}

		users := []User{}

		for _, c := range clients {
			if c.Enabled && (c.ExpiresAt.IsZero() || time.Now().Before(c.ExpiresAt)) {
				users = append(users, User{
					Name: c.Name,
					UUID: c.UUID,
				})
			}
		}

		in := Inbound{
			Type:       "vless",
			Tag:        "paya-vless-in",
			Listen:     "::",
			ListenPort: e.Config.RealityPort,
			Users:      users,
			TLS: TLS{
				Enabled:   true,
				ServerName: e.Config.RealityServer,
				Reality: Reality{
					Enabled:    true,
					Handshake: map[string]any{
						"server": e.Config.RealityDest,
						"server_port": 443,
					},
					PrivateKey: e.Config.RealityPrivate,
					ShortID:    []string{e.Config.RealityShortID},
				},
			},
		}

		cfg := map[string]any{
			"log": map[string]any{"level": "info"},
			"inbounds": []Inbound{in},
			"outbounds": []any{
				map[string]any{"type": "direct", "tag": "direct"},
			},
			"route": map[string]any{"final": "direct"},
		}

		return json.MarshalIndent(cfg, "", "  ")
	}

	return nil, fmt.Errorf(
		"Xray configuration generation is not enabled in this build",
	)
}

func (e *Engine) Apply() error {
	if !e.Config.EngineApply {
		return fmt.Errorf("engine apply is disabled")
	}

	data, err := e.BuildConfig()
	if err != nil {
		return err
	}

	target := e.Config.EngineConfig

	if err := os.MkdirAll(filepath.Dir(target), 0750); err != nil {
		return err
	}

	tmp := target + ".paya-new"

	if err := os.WriteFile(tmp, data, 0600); err != nil {
		return err
	}

	if err := e.Validate(tmp); err != nil {
		os.Remove(tmp)
		return err
	}

	if _, err := os.Stat(target); err == nil {
		backup := target + ".backup-" +
			time.Now().Format("20060102-150405")

		if err := os.Rename(target, backup); err != nil {
			os.Remove(tmp)
			return err
		}
	}

	if err := os.Rename(tmp, target); err != nil {
		return err
	}

	if e.Config.EngineRestart {
		service := e.Config.Engine

		out, err := exec.Command(
			"systemctl",
			"restart",
			service,
		).CombinedOutput()

		if err != nil {
			return fmt.Errorf(
				"restart failed: %s",
				strings.TrimSpace(string(out)),
			)
		}
	}

	return nil
}
