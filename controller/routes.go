package controller

import (
	"github.com/TwiN/logr"
	"github.com/gin-gonic/gin"
	"github.com/hc-psl-cs-group/backend/docs"

	"github.com/janishutz/oidclogin"

	swaggerfiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func (c *Controller) AddRoutes(r *gin.Engine) {
	// Assets
	responses := r.Group("/responses", oidclogin.EnsureLogin(false))
	responses.PUT("/record", c.RecordResponse)

	users := r.Group("/user", oidclogin.EnsureLogin(false))
	users.POST("/group", c.UpdateUserGroup)
	users.GET("/group", c.GetUserGroup)
	users.PUT("/log", c.StoreLogs)

	// ── Healthcheck ──────────────────────────────────────────────────
	r.GET("/healthz", func(c *gin.Context) { c.JSON(200, gin.H{"status": true}) })

	// ── Swagger ──────────────────────────────────────────────────────
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerfiles.Handler))
	docs.SwaggerInfo.BasePath = "/"

	logr.Info("\n\n\n==> API documentation available at http://localhost:8080/swagger/index.html <==\n\n\n")
}
