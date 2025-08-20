//go:build !windows
// +build !windows

package daemon

import (
	"buildSignature/internal/config"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"golang.org/x/sys/unix"
)

func getProgName() string {
	fullPath, _ := exec.LookPath(os.Args[0])
	fname := filepath.Base(fullPath)
	return fname
}

func RedirectStderr() {
	logConf := config.GetLogger()
	filename := logConf.PanicLogPath
	if filename == "" {
		filename = fmt.Sprintf(filepath.Dir(logConf.LogPath)+"/stderr_%v.log", getProgName())
	}
	_, err := os.Stat(filename)
	if err == nil {
		fmt.Println(fmt.Sprintf("path %s 存在\n", filename))
	} else if os.IsNotExist(err) {
		fmt.Println(fmt.Sprintf("path %s 不存在\n", filename))
		newFile, err := os.OpenFile(filename, os.O_CREATE|os.O_WRONLY, 0666)
		if err != nil {
			fmt.Println(fmt.Sprintf("new file failed, err = %s", err.Error()))
			return
		}
		newFile.Close()
	} else {
		fmt.Println(fmt.Sprintf("failed to check path %s, err = %s", filename, err.Error()))
		return
	}
	//打开文件，
	file, err := os.OpenFile(filename, os.O_RDWR|os.O_CREATE|os.O_APPEND, 0666)
	if err != nil {
		fmt.Println(fmt.Sprintf("open redirect file failed, err = %s", err.Error()))
		return
	}

	if err = unix.Dup2(int(file.Fd()), int(os.Stderr.Fd())); err != nil {
		fmt.Println(fmt.Sprintf("redirect failed, cannot redirect panic info, err = %s", err.Error()))
		return
	}
}
