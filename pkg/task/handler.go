package task

import (
	"context"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type Handler struct {
	s Service
}

func NewHandler(s Service) Handler {
	return Handler{s: s}
}

func (h Handler) AddRoutes(r gin.IRouter) {
	gr := r.Group("/lists/:list_id/tasks")
	gr.POST("", h.create)
	gr.GET("", h.list)
	gr.GET("/:task_id", h.get)
	gr.DELETE("/:task_id", h.delete)
}

func (h Handler) create(c *gin.Context) {
	ctx, cancel := context.WithCancel(c.Request.Context())
	defer cancel()

	var t newTask

	err := c.ShouldBindBodyWithJSON(&t)
	if err != nil {
		_ = c.AbortWithError(http.StatusBadRequest, errors.New("invalid body"))
		return
	}

	task, err := h.s.Create(ctx, t.AsTask())
	if err != nil {
		_ = c.AbortWithError(http.StatusInternalServerError, err)
		return
	}
	c.JSON(http.StatusAccepted, task)
}

func (h Handler) list(c *gin.Context) {
	ctx, cancel := context.WithCancel(c.Request.Context())
	defer cancel()

	listID := c.Param("list_id")
	if listID == "" {
		_ = c.AbortWithError(http.StatusBadRequest, errors.New("list id missing"))
		return
	}

	listUUID, err := uuid.Parse(listID)
	if err != nil {
		_ = c.AbortWithError(http.StatusBadRequest, errors.New("invalid list id"))
		return
	}

	tasks, err := h.s.List(ctx, listUUID)
	if err != nil {
		_ = c.AbortWithError(http.StatusBadRequest, err)
		return
	}
	c.JSON(http.StatusOK, tasks)
}

func (h Handler) delete(c *gin.Context) {
	ctx, cancel := context.WithCancel(c.Request.Context())
	defer cancel()

	listID := c.Param("list_id")
	if listID == "" {
		_ = c.AbortWithError(http.StatusBadRequest, errors.New("list id missing"))
		return
	}

	listUUID, err := uuid.Parse(listID)
	if err != nil {
		_ = c.AbortWithError(http.StatusBadRequest, errors.New("invalid list id"))
		return
	}

	taskID := c.Param("task_id")
	if listID == "" {
		_ = c.AbortWithError(http.StatusBadRequest, errors.New("task id missing"))
		return
	}

	taskUUID, err := uuid.Parse(taskID)
	if err != nil {
		_ = c.AbortWithError(http.StatusBadRequest, errors.New("invalid task id"))
		return
	}

	err = h.s.Delete(ctx, listUUID, taskUUID)
	if err != nil {
		_ = c.AbortWithError(http.StatusBadRequest, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "task deleted"})
}

func (h Handler) get(c *gin.Context) {
	ctx, cancel := context.WithCancel(c.Request.Context())
	defer cancel()

	listID := c.Param("list_id")
	if listID == "" {
		_ = c.AbortWithError(http.StatusBadRequest, errors.New("list id missing"))
		return
	}

	listUUID, err := uuid.Parse(listID)
	if err != nil {
		_ = c.AbortWithError(http.StatusBadRequest, errors.New("invalid list id"))
		return
	}

	taskID := c.Param("task_id")
	if listID == "" {
		_ = c.AbortWithError(http.StatusBadRequest, errors.New("task id missing"))
		return
	}

	taskUUID, err := uuid.Parse(taskID)
	if err != nil {
		_ = c.AbortWithError(http.StatusBadRequest, errors.New("invalid task id"))
		return
	}

	task, err := h.s.Get(ctx, listUUID, taskUUID)
	if err != nil {
		_ = c.AbortWithError(http.StatusBadRequest, err)
		return
	}
	c.JSON(http.StatusOK, task)
}
