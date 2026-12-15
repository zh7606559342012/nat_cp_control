// Control 主程序：融合接入网关控制服务（框架仿 nat_cp main/main.go）。
//
// 启动流程：配置加载（conf）→ 日志初始化（conf）→
// 模块初始化与启动编排（modules）。
package main

import (
	"context"
	"errors"
	"flag"
	"os"
	"os/signal"
	"syscall"

	"github.com/sirupsen/logrus"

	"natcpcontrol/main/conf"
	"natcpcontrol/main/modules"
)

// Version 由 make_package.sh 在编译时通过 -ldflags 注入，未注入时为 dev。
var Version = "dev"

func main() {
	cfgPath := flag.String("config", "conf/control.yaml", "path to control.yaml")
	flag.Parse()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	cfg, err := conf.Load(*cfgPath)
	if err != nil {
		logrus.WithError(err).Fatal("load config failed")
	}
	conf.InitLogger(cfg.LogLevel, cfg.LogPath)
	logrus.WithField("version", Version).Info("natcp-control starting")

	if err := modules.Run(ctx, cfg, Version); err != nil && !errors.Is(err, context.Canceled) {
		logrus.WithError(err).Fatal("control exited with error")
		os.Exit(1)
	}
	logrus.Info("control stopped")
}
