package controller

import (
	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
)

type UserLoginOrSignupRequest struct {
	Username string `json:"username" validate:"required" binding:"required,printascii,min=4,max=128"`
	Pass     string `json:"pass" validate:"required" binding:"required,printascii,min=4,max=128"`
}

// Request handler to login a user
//
// @Summary 	Login a user
// @Description	Login a new user
// @Tags		auth
// @Produce		json
// @Param 		payload body UserLoginOrSignupRequest true "The user details"
// @Success		200	{object}		nil
// @Failure 	400 {object} 		nil
// @Failure		401	{object}		nil
// @Failure		403	{object}		nil
// @Failure		500	{object}		httputil.HTTPError
// @Router		/auth/v2/login [post]
func (m *Controller) LoginUser(c *gin.Context) {
	var req UserLoginOrSignupRequest
	err := c.ShouldBindJSON(&req)
	if err != nil {
		c.AbortWithStatus(400)
		return
	}

	uid, ok := m.db.CheckUserLogin(req.Username, req.Pass)

	if ok {
		ses := sessions.Default(c)
		ses.Set("userid", uid)
		ses.Set("username", req.Username)
		ses.Set("loginok", true)
		ses.Save()
	} else {
		c.AbortWithStatus(403)
	}
}

// Request handler to create a new user
//
// @Summary 	Create a new user
// @Description	Creates a new user with the provided creds
// @Tags		auth
// @Produce		json
// @Param 		payload body UserLoginOrSignupRequest true "The user details"
// @Success		201	{object}		nil
// @Failure 	400 {object} 		nil
// @Failure		401	{object}		nil
// @Failure		409	{object}		nil
// @Failure		500	{object}		httputil.HTTPError
// @Router		/auth/v2/signup [post]
func (m *Controller) SignupUser(c *gin.Context) {
	var req UserLoginOrSignupRequest
	c.ShouldBindJSON(&req)

	uid, created := m.db.CreateUser(req.Username, req.Pass)
	if created {
		ses := sessions.Default(c)
		ses.Set("userid", uid)
		ses.Set("username", req.Username)
		ses.Set("loginok", true)
		ses.Save()
		c.String(201, "")
	} else {
		c.AbortWithStatus(409)
	}
}

// Request handler to logout current user
//
// @Summary 	Create a new user
// @Description	Creates a new user with the provided creds
// @Tags		auth
// @Produce		json
// @Success		204	{object}		nil
// @Failure		401	{object}		nil
// @Router		/auth/v2/logout [get]
func (m *Controller) LogoutUser(c *gin.Context) {
	ses := sessions.Default(c)
	ses.Clear()
	ses.Save()
	c.Redirect(307, m.config.Urls.DefaultRedirect)
}

// Request handler to logout current user
//
// @Summary 	Check if a user is authorized
// @Description	Check if a user is authorized. Only returns a status and no body
// @Tags		auth
// @Produce		json
// @Success		204	{object}		nil
// @Failure		401	{object}		nil
// @Router		/auth/v2/check [get]
func (m *Controller) CheckUserLogin(c *gin.Context) {
	c.JSON(201, nil)
}
