
package main

import (
	"os"
	"strconv"
)

type Config struct {
	Listen          string
	DataDir         string
	AdminUser       string
	AdminPassword   string
	Engine          string
	EngineBinary    string
	EngineConfig    string
	EngineApply     bool
	EngineRestart   bool
	RealityPort     int
	RealityServer   string
	RealityDest     string
	RealityPrivate  string
	RealityPublic   string
	RealityShortID  string
	TelegramToken   string
	TelegramChatID  string
	NodeToken       string
}

func env(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}

func envBool(key string, fallback bool) bool {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value == "true" || value == "1"
}

func LoadConfig() Config {
	port, err := strconv.Atoi(env("PAYA_REALITY_PORT", "8443"))
	if err != nil || port < 1 || port > 65535 {
		port = 8443
	}

	return Config{
		Listen:         env("PAYA_LISTEN", "127.0.0.1:8080"),
		DataDir:        env("PAYA_DATA_DIR", "./data"),
		AdminUser:      env("PAYA_ADMIN_USER", "admin"),
		AdminPassword:  os.Getenv("PAYA_ADMIN_PASSWORD"),
		Engine:         env("PAYA_ENGINE", "sing-box"),
		EngineBinary:   env("PAYA_ENGINE_BINARY", "/usr/bin/sing-box"),
		EngineConfig:   env("PAYA_ENGINE_CONFIG", "/etc/sing-box/config.json"),
		EngineApply:    envBool("PAYA_ENGINE_APPLY", false),
		EngineRestart:  envBool("PAYA_ENGINE_RESTART", false),
		RealityPort:    port,
		RealityServer:  env("PAYA_REALITY_SERVER", "example.com"),
		RealityDest:    env("PAYA_REALITY_DEST", "example.com:443"),
		RealityPrivate: os.Getenv("PAYA_REALITY_PRIVATE_KEY"),
		RealityPublic:  os.Getenv("PAYA_REALITY_PUBLIC_KEY"),
		RealityShortID: env("PAYA_REALITY_SHORT_ID", "0123456789abcdef"),
		TelegramToken:  os.Getenv("PAYA_TELEGRAM_TOKEN"),
		TelegramChatID: os.Getenv("PAYA_TELEGRAM_CHAT_ID"),
		NodeToken:      os.Getenv("PAYA_NODE_TOKEN"),
	}
}
