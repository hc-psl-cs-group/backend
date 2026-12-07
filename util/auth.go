package util

import (
	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
)

func AuthCheck(c *gin.Context) {
	ses := sessions.Default(c)
	ok, valid := ses.Get("loginok").(bool)
	if valid && ok {
		c.Next()
	} else {
		c.AbortWithStatus(401)
	}
}
