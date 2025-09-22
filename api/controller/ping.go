package controller

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type HealthController struct{}

func NewHealthController() *HealthController {
	return &HealthController{}
}

func (*HealthController) PingCheck(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{"status": "pong"})
}
