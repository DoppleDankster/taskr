package task

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	s Service
}

func NewHandler(s Service) Handler {
	return Handler{s: s}
}

func (h Handler) AddRoutes(r gin.IRouter) {
	gr := r.Group("/task")
	gr.POST("", h.create)
}

func (h Handler) create(c *gin.Context) {
	var t newTask

	err := c.ShouldBindBodyWithJSON(&t)
	if err != nil {
		c.AbortWithError(http.StatusBadRequest, errors.New("invalid body"))
	}

	task, err := h.s.Create(c, t.AsTask())
	if err != nil {
		c.AbortWithError(http.StatusInternalServerError, err)
	}
	c.JSON(http.StatusAccepted, task)
}
