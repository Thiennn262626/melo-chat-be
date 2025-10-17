package apis

import (
	"fmt"
	"io"
	"melo-chat-be/core/apis/middlewares"
	"os"

	"github.com/gin-gonic/gin"
)

func Setup() *gin.Engine {
	app := gin.New()
	app.RedirectTrailingSlash = false
	// Logging to a file.
	f, _ := os.Create("logs/application.log")
	gin.DisableConsoleColor()
	gin.DefaultWriter = io.MultiWriter(f)
	if os.Getenv("APP_ENV") == "deploy" {
		gin.SetMode(gin.ReleaseMode)
	}
	// Middlewares
	app.Use(gin.LoggerWithFormatter(func(param gin.LogFormatterParams) string {
		return fmt.Sprintf("%s - - [%s] \"%s %s %s %d %s \" \" %s\" \" %s\"\n",
			param.ClientIP,
			param.TimeStamp.Format("02/Jan/2006:15:04:05 -0700"),
			param.Method,
			param.Path,
			param.Request.Proto,
			param.StatusCode,
			param.Latency,
			param.Request.UserAgent(),
			param.ErrorMessage,
		)
	}))
	app.Use(middlewares.RecoveryHandler)
	app.Use(middlewares.CORS())
	app.NoMethod(middlewares.NoMethodHandler())
	app.NoRoute(middlewares.NoRouteHandler())

	return app
}
