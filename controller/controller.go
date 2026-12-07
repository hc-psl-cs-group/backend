package controller

import (
	"github.com/hc-psl-cs-group/backend/config"
	"github.com/hc-psl-cs-group/backend/model"
)

type Controller struct {
	db     *model.DBConnector
	config *config.Config
}

func NewController(dbcon *model.DBConnector, conf *config.Config) *Controller {
	return &Controller{
		db:     dbcon,
		config: conf,
	}
}
