package router

import (
	"buildSignature/internal/handler"
	"buildSignature/internal/response"
	"sync"

	"github.com/gin-gonic/gin"
)

// ApiRouter 路由
func ApiRouter(router *gin.Engine, wg *sync.WaitGroup) {
	// 创建handler实例
	metricsHandler := handler.NewMetricsHandler()
	signingHandler := handler.NewSigningHandler(wg)

	// API路由组
	api := router.Group("/api/resign")
	{
		// iOS và Android resign and build routes (align với Java)
		app := api.Group("/app")
		{
			app.POST("/resignandbuild", signingHandler.ResignAndbuild)          // Java: resignAndbuild
			app.POST("/test/resignandbuild", signingHandler.ResignAndbuildTest) // Java: resignAndbuildTest
		}

		// iOS và Android replace and resign routes (align với Java)
		replace := api.Group("/replaceandresign")
		{
			replace.POST("/android", signingHandler.ReplaceAndResign) // Java: replaceResignAndroidbuild
			replace.POST("/ios", signingHandler.ReplaceAndResign)     // Java: replaceResignIosbuild
		}

		// 健康检查
		api.GET("/health", func(c *gin.Context) {
			response.SuccessWithCode(c, 200, gin.H{
				"message": "service is healthy",
				"service": "channel-resign-service",
			})
		})
	}

	// Metrics路由组
	metrics := router.Group("/metrics")
	{
		metrics.GET("/json", metricsHandler.GetMetrics)
	}
}
