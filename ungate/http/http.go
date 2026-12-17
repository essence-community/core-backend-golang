package http

import (
	"fmt"
	"net/http"
	"share"
	"share/utils"
	"strconv"
	"time"
	"ungate/http/ctrl"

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
	conf := share.GetConfig()
	port, ok := conf.GetInt("server.port")
	if !ok || port <= 0 {
		return fmt.Errorf("server.port not set or invalid")
	}
	read, _ := conf.GetString("server.timeout.read")
	write, _ := conf.GetString("server.timeout.write")
	size, _ := conf.GetString("server.maxHeadersSize")
	s := &http.Server{
		Addr:           ":" + strconv.Itoa(port),
		Handler:        Router,
		ReadTimeout:    utils.ParseDuration(read, time.Duration(3600000)),
		WriteTimeout:   utils.ParseDuration(write, time.Duration(3600000)),
		MaxHeaderBytes: utils.ParseSize(size, 1<<20),
	}
	zap.L().Info("Run Server", zap.Int("port", port))
	if err := s.ListenAndServe(); err != nil {
		return fmt.Errorf("failed to start server: %v", err)
	}
	return nil
}
