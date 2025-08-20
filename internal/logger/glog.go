package glog

import (
	"fmt"
	"path"
	"runtime"
	"time"
)

func Info(args ...interface{}) {
	ZapLog.Named(funcName()).Info(args...)
}

func Infof(template string, args ...interface{}) {
	ZapLog.Named(funcName()).Infof(template, args...)
}

func Warn(args ...interface{}) {
	ZapLog.Named(funcName()).Warn(args...)
}

func Warnf(template string, args ...interface{}) {
	ZapLog.Named(funcName()).Warnf(template, args...)
}

func Error(args ...interface{}) {
	ZapLog.Named(funcName()).Error(args...)
}

func Errorf(template string, args ...interface{}) {
	ZapLog.Named(funcName()).Errorf(template, args...)
}

func funcName() string {
	pc, _, _, _ := runtime.Caller(2)
	funcName := runtime.FuncForPC(pc).Name()
	return fmt.Sprintf("%d_%s", time.Now().UnixNano(), path.Base(funcName))
}
