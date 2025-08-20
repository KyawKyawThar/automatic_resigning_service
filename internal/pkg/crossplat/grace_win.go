//go:build windows
// +build windows

package crossplat

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"runtime"
	"syscall"
	"time"

	glog "buildSignature/internal/logger"
)

func ServeGracefulHttp(srv *http.Server) error {
	//use net/http to serve, facebook/gracehttp doesn't support windows
	go func() {
		if err := recover(); err != nil {
			var buf [4096]byte
			n := runtime.Stack(buf[:], false)
			tmpStr := fmt.Sprintf("err: %v, panic==> %s\n", err, string(buf[:n]))
			glog.Errorf(tmpStr)
		}
		if err := srv.ListenAndServe(); err != nil {
			glog.Error(err)
		}
	}()
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGHUP, syscall.SIGINT, syscall.SIGTERM, syscall.SIGQUIT)
	<-quit
	tNow := time.Now()
	ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		glog.Infof("http server shutdown, err:%v", err)
	}
	glog.Infof("http server shutdown after %.1f seconds", time.Since(tNow).Seconds())
	return nil
}

func NotifyGracefulReload() error {
	//do nothing on windows
	return errors.New("do nothing,facebook/gracehttp doesn't support windows, u must restart app manually")
}
