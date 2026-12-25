package contestant

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type IContestantService interface {
	Create(ctx context.Context, co *Contestant) error
}

type ContestantHandler struct {
	ginGroup *gin.RouterGroup
	service  IContestantService
}

func NewContestantHandler(ginGroup *gin.RouterGroup, service IContestantService) *ContestantHandler {
	return &ContestantHandler{ginGroup, service}
}

func (c *ContestantHandler) RegisterRoutes() {
	c.ginGroup.POST("", c.Create)
}

func (c *ContestantHandler) Create(ctx *gin.Context) {
	var dto ContestantCreateRequest
	if err := ctx.ShouldBindJSON(&dto); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	contestant, err := New(
		dto.Handle,
		dto.Email,
		dto.Password,
		dto.Name,
		&dto.Country,
		&dto.City,
		&dto.University,
	)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	timeoutCtx, cancel := context.WithTimeout(context.Background(), time.Second*1)
	defer cancel()
	err = c.service.Create(timeoutCtx, contestant)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{})
}
