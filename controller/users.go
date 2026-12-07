package controller

import (
	"errors"

	"github.com/TwiN/logr"
	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
	"github.com/hc-psl-cs-group/backend/httputil"
)

type UserGroupRequest struct {
	GroupID string `json:"groupId" validate:"required" binding:"required,printascii,min=0"`
}

// Request handler to store response to questionnaire
//
// @Summary 	Store response to a qustionnaire
// @Description	Creates a new response for to a questionnaire for the current user
// @Tags		users
// @Produce		json
// @Param 		payload body UserGroupRequest true "The group this user should belong to"
// @Success		204	{object}		nil
// @Failure 	400 {object} 		nil
// @Failure		401	{object}		nil
// @Failure		500	{object}		httputil.HTTPError
// @Router		/user/group [post]
func (m *Controller) UpdateUserGroup(c *gin.Context) {
	var req UserGroupRequest
	err := c.BindJSON(&req)
	if err != nil {
		logr.Debugf("Failed to parse body to record response, error: %v", err)
		c.AbortWithStatus(400)
		return
	}

	uid, ok := sessions.Default(c).Get("userid").(uint)
	if !ok {
		c.AbortWithStatus(401)
		return
	}

	ok = m.db.UpdateUserGroup(uid, req.GroupID)
	if ok {
		c.JSON(204, nil)
	} else {
		httputil.NewError(c, 500, errors.New("ERR_UPDATE_USER_GROUP"))
		c.Abort()
	}
}

// Request handler to get user group
//
// @Summary 	Get the user's group
// @Description	Creates a new response for to a questionnaire for the current user
// @Tags		users
// @Produce		json
// @Success		200	{object}		UserGroupRequest
// @Failure		401	{object}		nil
// @Failure		500	{object}		httputil.HTTPError
// @Router		/user/group [get]
func (m *Controller) GetUserGroup(c *gin.Context) {
	uid, ok := sessions.Default(c).Get("userid").(uint)
	if !ok {
		c.AbortWithStatus(401)
		return
	}

	user, ok := m.db.GetUser(uid)
	if ok {
		c.Writer.Header().Set("Cache-Control", "no-cache")
		c.JSON(200, UserGroupRequest{
			GroupID: user.Group,
		})
	} else {
		httputil.NewError(c, 500, errors.New("ERR_GET_USER"))
		c.Abort()
	}
}
