package glog

import (
	"os"
	"strings"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"gopkg.in/natefinch/lumberjack.v2"
)

var (
	ZapLog   *zap.SugaredLogger // 简易版日志文件
	logLevel = zap.NewAtomicLevel()
)

func getLogWriter(logPath, logType string) zapcore.WriteSyncer {
	if logType == "file" {
		w := zapcore.AddSync(&lumberjack.Logger{
			Filename:   logPath,
			MaxSize:    512, // MB
			LocalTime:  true,
			Compress:   true,
			MaxBackups: 8, // 最多保留 n 个备份
		})
		return w
	} else {
		return zapcore.Lock(os.Stdout) //标准输出
	}
}

func getEncoder(logType string) zapcore.Encoder {
	var encoder zapcore.Encoder
	if logType == "file" {
		c := zap.NewProductionEncoderConfig()
		c.EncodeTime = zapcore.ISO8601TimeEncoder
		encoder = zapcore.NewJSONEncoder(c)
	} else {
		encoder = zapcore.NewConsoleEncoder(zap.NewDevelopmentEncoderConfig())
	}
	return encoder
}

// InitLog 初始化日志文件
func InitLog(logConfLevel, logPath, logType string) zapcore.WriteSyncer {
	loglevel := zapcore.InfoLevel
	switch logConfLevel {
	case "INFO":
		loglevel = zapcore.InfoLevel
	case "ERROR":
		loglevel = zapcore.ErrorLevel
	}
	setLevel(loglevel)
	if "" == strings.TrimSpace(logPath) {
		logPath = "/data/logs/fdapi/fdapi.log"
	}
	// Create a core that writes to both console and file
	consoleWriter := zapcore.Lock(os.Stdout)
	fileWriter := getLogWriter(logPath, "file") // Always create a file writer

	core := zapcore.NewTee(
		zapcore.NewCore(getEncoder("console"), consoleWriter, loglevel),
		zapcore.NewCore(getEncoder("file"), fileWriter, loglevel),
	)

	ZapLog = zap.New(core, zap.AddCaller(), zap.AddCallerSkip(1)).Sugar()
	return fileWriter
}

func setLevel(level zapcore.Level) {
	logLevel.SetLevel(level)
}
