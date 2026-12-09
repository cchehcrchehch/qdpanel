package config

import (
	"flag"
	"os"
	"path/filepath"
)

type Config struct {
	Addr      string
	DataDir   string
	WebDir    string
	Mode      string // admin（主面板）或 user（子面板）
	MasterURL string // 子面板关联的主面板地址
}

func Load() *Config {
	cfg := &Config{}
	flag.StringVar(&cfg.Addr, "addr", env("QDP_ADDR", "0.0.0.0:8090"), "listen address")
	flag.StringVar(&cfg.DataDir, "data", env("QDP_DATA", "/opt/qdpanel/data"), "data directory")
	flag.StringVar(&cfg.WebDir, "web", env("QDP_WEB", ""), "frontend dist directory")
	flag.StringVar(&cfg.Mode, "mode", env("QDP_MODE", "admin"), "panel mode: admin or user")
	flag.StringVar(&cfg.MasterURL, "master", env("QDP_MASTER", ""), "master panel url for user mode")
	flag.Parse()
	if cfg.Mode != "user" {
		cfg.Mode = "admin"
	}

	if cfg.WebDir == "" {
		if exe, err := os.Executable(); err == nil {
			candidate := filepath.Join(filepath.Dir(exe), "webdist")
			if st, err := os.Stat(candidate); err == nil && st.IsDir() {
				cfg.WebDir = candidate
			}
		}
	}
	return cfg
}

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
