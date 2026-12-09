package main

import (
	"context"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"qdpanel/internal/api"
	"qdpanel/internal/appstore"
	"qdpanel/internal/auth"
	"qdpanel/internal/capability"
	"qdpanel/internal/config"
	"qdpanel/internal/kvstore"
	"qdpanel/internal/sysinfo"
)

const defaultAdminPassword = "password"

func main() {
	resetPassword := flag.String("reset-password", "", "重置指定管理员密码后退出（首次安装可用）")

	cfg := config.Load()
	store, err := kvstore.Open(cfg.DataDir)
	if err != nil {
		log.Fatalf("打开数据目录失败: %v", err)
	}
	seed(store, *resetPassword)

	caps := capability.New()
	detector := caps
	appMgr := appstore.NewManager()
	handler := api.New(store, cfg, detector, sysinfo.New(), appMgr)
	handler.StartDDNSScheduler(10 * time.Minute)

	server := &http.Server{
		Addr:              cfg.Addr,
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	go func() {
		sig := make(chan os.Signal, 1)
		signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
		<-sig
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		server.Shutdown(ctx)
	}()

	log.Printf("QdPanel %s 已启动，监听 %s，数据目录 %s", api.Version, cfg.Addr, cfg.DataDir)
	if entry := securityEntry(store); entry != "" {
		log.Printf("安全入口: /%s", entry)
	}
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("服务启动失败: %v", err)
	}
}

func seed(store *kvstore.Store, resetPassword string) {
	var generated string
	err := store.Update(func(s *kvstore.State) error {
		if s.JWTSecret == "" {
			s.JWTSecret = auth.RandomToken(32)
		}
		if s.Settings.PanelTitle == "" {
			s.Settings.PanelTitle = "QdPanel"
			s.Settings.Theme = "light"
			s.Settings.Language = "zh-CN"
			s.Settings.MonitorDays = 7
			s.Settings.SSHPort = 22
			s.Settings.TimeZone = "Asia/Shanghai"
		}
		if len(s.Settings.DockerMirrors) == 0 {
			s.Settings.DockerMirrors = append([]string{}, kvstore.DefaultDockerMirrors...)
		}
		if resetPassword != "" {
			username := "admin"
			if u, ok := s.Users[username]; ok {
				u.Password = auth.HashPassword(resetPassword)
			} else {
				s.Users[username] = &kvstore.User{
					Username: username, Password: auth.HashPassword(resetPassword),
					Role: "admin", CreatedAt: time.Now().Unix(),
				}
			}
			return nil
		}
		if len(s.Users) == 0 {
			generated = defaultAdminPassword
			s.Users["admin"] = &kvstore.User{
				Username: "admin", Password: auth.HashPassword(generated),
				Role: "admin", CreatedAt: time.Now().Unix(),
			}
		}
		return nil
	})
	if err != nil {
		log.Fatalf("初始化数据失败: %v", err)
	}
	if resetPassword != "" {
		log.Printf("管理员密码已重置")
		os.Exit(0)
	}
	if generated != "" {
		log.Printf("首次启动，已创建默认管理员 admin，初始密码: %s（请登录后立即修改）", generated)
	}}

func securityEntry(store *kvstore.Store) string {
	var entry string
	store.View(func(s *kvstore.State) { entry = s.Settings.SecurityEntry })
	return entry
}
