package http

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"share"
	"share/utils"
	"strconv"
	"syscall"
	"time"
	"ungate/cluster"
	"ungate/http/ctrl"
	"ungate/http/notify"
	uplugin "ungate/plugin"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

var Router *gin.Engine

func Init() error {
	gin.SetMode(gin.ReleaseMode)
	Router = gin.New()
	if err := ctrl.LoadRouterContext(Router); err != nil {
		return err
	}
	for _, store := range ctrl.SessionStores() {
		notify.Default.AddStore(store.SessionStore, store.SecretParam)
	}
	notify.Default.StartCheck()
	RegisterProcessRuntime()
	if err := uplugin.GetPluginManager().StartRuntime(); err != nil {
		return err
	}
	clusterNode := cluster.StartProcess()
	conf := share.GetConfig()
	port, ok := conf.GetInt("server.port")
	if !ok || port <= 0 {
		clusterNode.Stop()
		return fmt.Errorf("server.port not set or invalid")
	}
	read, _ := conf.GetString("server.timeout.read")
	write, _ := conf.GetString("server.timeout.write")
	size, _ := conf.GetString("server.maxHeadersSize")
	s := &http.Server{
		Addr:           ":" + strconv.Itoa(port),
		Handler:        notify.Default.Wrap(Router),
		ReadTimeout:    utils.ParseDuration(read, time.Duration(3600000)),
		WriteTimeout:   utils.ParseDuration(write, time.Duration(3600000)),
		MaxHeaderBytes: utils.ParseSize(size, 1<<20),
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		<-ctx.Done()
		shutCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := s.Shutdown(shutCtx); err != nil && !errors.Is(err, http.ErrServerClosed) {
			zap.L().Error("shutdown server", zap.Error(err))
		}
	}()
	zap.L().Info("Run Server", zap.Int("port", port))
	err := s.ListenAndServe()
	clusterNode.Stop()
	uplugin.GetPluginManager().StopRuntime()
	if err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("failed to start server: %v", err)
	}
	return nil
}
