package main

import (
	"buildSignature/internal/router"
	"context"
	"flag"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/json-iterator/go/extra"

	"buildSignature/internal/config"
	"buildSignature/internal/config/apollo"
	_const "buildSignature/internal/config/const"
	glog "buildSignature/internal/logger"
	"buildSignature/internal/pkg/daemon"
	"buildSignature/internal/pkg/validator"
)

var (
	devMode  = flag.Bool("dev", false, "Run in development mode (loads test.yaml and skips external dependencies)")
	prodMode = flag.Bool("prod", false, "Run in production mode (loads prod.yaml)")
	preMode  = flag.Bool("pre", false, "Run in pre-production mode (loads pre.yaml)")
	CommitID string //git commit id 	 CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags "-s -w  -X 'main.CommitID=$(git rev-parse HEAD)'" -o $binaryName

)

func main() {
	flag.Parse()

	var confPath string
	var appEnv string

	// Determine config path and environment based on flags
	if *prodMode {
		confPath = "internal/config/yaml/prod.yaml"
		appEnv = "prod"
	} else if *preMode {
		confPath = "internal/config/yaml/pre.yaml"
		appEnv = "pre"
	} else {
		// Default to dev mode if no other mode is specified
		*devMode = true
		confPath = "internal/config/yaml/test.yaml"
		appEnv = "dev"
	}

	//读取入口配置文件 初始化apollo 及 日志配置文件
	if err := config.InitViper(confPath); err != nil {
		fmt.Printf("main.InitViper for env %s failed, err:%v\n", appEnv, err)
		panic(err)
	}
	// Manually set the environment in the config
	config.GetConfig().App.Env = appEnv
	//通过apollo 加载所有配置
	if err := apollo.LoadAllNameSpace(); err != nil {
		glog.Errorf("main.LoadAllNameSpace, err:%v", err)
		if !*devMode {
			panic(err)
		}
		glog.Warn("Running in DEV mode - Apollo connection failure is ignored")
	}
	//初始化apollo配置检测, 检测到变化通知自身平滑重启
	if config.GetConfig().App.Env == "dev" && !*devMode {
		go apollo.ReloadSelfServiceOnApolloChanged()
	}

	//初始化日志
	apolloLogConf := config.GetLogger()
	//加载panic 日志 记录
	daemon.RedirectStderr()
	glog.InitLog(apolloLogConf.LogLevel, apolloLogConf.LogPath, apolloLogConf.LogType)

	// Skip other external dependencies in dev mode
	if !*devMode {

		// 初始化数据库 - COMMENTED OUT FOR DEV MODE
		// TODO: Uncomment for production
		//if err := mysql.InitMysql(); err != nil {
		//	glog.Errorf("main.dBInit, err:%v", err)
		//	panic(err)
		//}
		//defer mysql.Close()

		glog.Infof("ℹ️  External dependencies disabled (Redis removed)")
	} else {
		glog.Infof("⚠️  DEV MODE: Skipping database initialization")
	}

	engine := gin.New()
	validator.InitValidators() //自定义校验器
	//设置gin模式,生产模式使用release
	if strings.ToLower(config.GetFileConfig().Cluster) == "prod" {
		gin.SetMode(gin.ReleaseMode)
	}
	// 解决跨域问题
	corsConfig := cors.DefaultConfig()
	corsConfig.AllowAllOrigins = true
	corsConfig.AddAllowHeaders(_const.ClientType, _const.HeaderToken, _const.Version)
	engine.Use(cors.New(corsConfig), gin.Recovery())
	//捕获panic
	engine.Use(func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				var buf [4096]byte
				n := runtime.Stack(buf[:], false)
				tmpStr := fmt.Sprintf("terr: %v, tpanic==> %s\n", err, string(buf[:n]))
				glog.Errorf(tmpStr)
			}
		}()
		c.Next()
	})

	// 设置路由
	var wg sync.WaitGroup
	router.ApiRouter(engine, &wg)

	// Get port from environment or config
	port := os.Getenv("HTTP_PORT")
	if port == "" {
		if config.GetConfig() != nil && config.GetConfig().App.HttpPort != "" {
			port = config.GetConfig().App.HttpPort
		} else {
			port = "8080" // fallback default
		}

	}

	httpSrv := &http.Server{
		Addr:    ":" + port,
		Handler: engine,
	}

	glog.Info("#######################################################")
	glog.Infof("build-signature-service START HTTP PORT:%s commitId:%s,pid=%d", port, CommitID, os.Getpid())
	if *devMode {
		glog.Info("🔧 DEVELOPMENT MODE ENABLED - External dependencies disabled")
	}
	glog.Info("#######################################################")
	//解决反序列化编码问题
	extra.RegisterFuzzyDecoders()

	//平滑关闭或者重启当前服务
	go func() {
		glog.Info("Starting HTTP server...")
		if err := httpSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			glog.Errorf("HTTP server ListenAndServe: %v", err)
			panic(err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	glog.Info("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := httpSrv.Shutdown(ctx); err != nil {
		glog.Errorf("Server forced to shutdown: %v", err)
	}

	glog.Info("Server exiting. Waiting for background jobs to complete...")
	wg.Wait()
	glog.Info("All background jobs completed. Exiting.")
}
