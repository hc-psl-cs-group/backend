package controller

import (
	"errors"

	"github.com/TwiN/logr"
	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
	"github.com/hc-psl-cs-group/backend/httputil"
	"github.com/hc-psl-cs-group/backend/model"
)

// Request handler to store logs
//
// @Summary 	Store logs for the current user
// @Description	Bulk-ingest log events for the current user.
// @Tags		user
// @Produce		json
// @Param 		payload body []model.LogEventRequest true "The events"
// @Success		201	{object}		nil
// @Failure		400	{object}		nil
// @Failure		401	{object}		nil
// @Failure		500	{object}		httputil.HTTPError
// @Router		/user/log [put]
func (m *Controller) StoreLogs(c *gin.Context) {
	uid, ok := sessions.Default(c).Get("userid").(uint)
	if !ok {
		c.AbortWithStatus(401)
		return
	}

	var req []model.LogEventRequest
	err := c.BindJSON(&req)
	if err != nil {
		logr.Debugf("Failed to parse body to create log events: %v", err)
		c.AbortWithStatus(400)
		return
	}

	err = m.db.StoreLogs(uint(uid), req)
	if err != nil {
		httputil.NewError(c, 500, errors.New("ERR_CREATE_LOGS"))
		return
	}
	c.JSON(201, nil)
}
