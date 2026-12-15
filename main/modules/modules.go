// Package modules 负责模块初始化与启动编排（框架仿 nat_cp main/modules）。
package modules

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/sirupsen/logrus"

	"natcpcontrol/main/conf"
	"natcpcontrol/main/server"
)

// Run 启动 HTTP 服务并阻塞到 ctx 取消（SIGINT/SIGTERM），
// 退出时优雅关闭，不丢正在处理的请求。
func Run(ctx context.Context, cfg *conf.Config, version string) error {
	log := logrus.WithField("module", "modules")

	srv := &http.Server{
		Addr:    cfg.Listen,
		Handler: server.NewEngine(cfg.BsAgentURL, version),
	}

	errCh := make(chan error, 1)
	go func() {
		log.WithField("listen", cfg.Listen).Info("http server starting")
		errCh <- srv.ListenAndServe()
	}()

	select {
	case err := <-errCh:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-ctx.Done():
		log.Info("shutting down http server")
		shCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		return srv.Shutdown(shCtx)
	}
}
