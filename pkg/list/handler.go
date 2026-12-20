package list

import "github.com/gin-gonic/gin"

type Handler struct {
	s *Service
}

func NewHandler(s *Service) Handler {
	return Handler{s: s}
}

func (h Handler) AddRoutes(r gin.IRouter) {
	gr := r.Group("/lists")
	gr.GET("", h.list)
	gr.POST("", h.create)
	gr.GET("/:list_id", h.get)
	gr.PATCH("/:list_id", h.update)
	gr.DELETE("/:list_id", h.delete)
}

func (h Handler) get(c *gin.Context) {
}

func (h Handler) list(c *gin.Context) {
}

func (h Handler) create(c *gin.Context) {
}

func (h Handler) update(c *gin.Context) {
}

func (h Handler) delete(c *gin.Context) {
}
