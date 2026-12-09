package controller

import (
	"github.com/TwiN/logr"
	"github.com/gin-gonic/gin"
	"github.com/hc-psl-cs-group/backend/docs"
	"github.com/hc-psl-cs-group/backend/util"

	swaggerfiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func (c *Controller) AddRoutes(r *gin.Engine) {
	// Assets
	responses := r.Group("/responses", util.AuthCheck)
	responses.PUT("/record", c.RecordResponse)
	responses.GET("/get", c.GetResponses)

	users := r.Group("/user", util.AuthCheck)
	users.POST("/group", c.UpdateUserGroup)
	users.GET("/group", c.GetUserGroup)
	users.PUT("/log", c.StoreLogs)

	auth := r.Group("/auth/v2")
	auth.POST("/login", c.LoginUser)
	auth.POST("/signup", c.SignupUser)
	auth.GET("/logout", c.LogoutUser)
	auth.GET("/check", util.AuthCheck, c.CheckUserLogin)

	// ── Healthcheck ──────────────────────────────────────────────────
	r.GET("/healthz", func(c *gin.Context) { c.JSON(200, gin.H{"status": true}) })

	// ── Swagger ──────────────────────────────────────────────────────
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerfiles.Handler))
	docs.SwaggerInfo.BasePath = "/"

	logr.Info("\n\n\n==> API documentation available at http://localhost:8080/swagger/index.html <==\n\n\n")
}
