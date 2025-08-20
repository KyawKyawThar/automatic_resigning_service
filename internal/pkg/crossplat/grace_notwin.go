//go:build !windows
// +build !windows

package crossplat

import (
	"net/http"
	"os"
	"syscall"

	"github.com/facebookgo/grace/gracehttp"
)

// 非windows系统直接使用 facebook的gracehttp
func ServeGracefulHttp(srv *http.Server) error {
	return gracehttp.Serve(srv)
}

func NotifyGracefulReload() error {
	p, err := os.FindProcess(os.Getpid())
	if err != nil {
		return err
	}
	err = p.Signal(syscall.SIGUSR2)
	return err
}
