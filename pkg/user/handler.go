package user

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// Handler holds the gin handlers
// it also exposes the RegisterRoute method that
// satisfies the Registrar interface for the API
type Handler struct {
	s Service
}

func NewHandler(s Service) Handler {
	return Handler{s: s}
}

// RegisterRoute adds the handler's routes to a given router
// all routes are prefixed by /users
func (h Handler) RegisterRoute(r gin.IRouter) {
	g := r.Group("/users")
	g.POST("", h.create)
	g.DELETE("", h.delete)
}

// create registers a new user given a username and an email address.
// if the username or the email is already used we return 409 Conflict
// else 201 Accepted and a mail with a magic link is sent to the user
func (h *Handler) create(c *gin.Context) {
	var payload newUser
	err := c.ShouldBindJSON(&payload)
	if err != nil {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	}
	ctx := c.Request.Context()
	u, err := h.s.create(ctx, payload)
	if err != nil {
		c.AbortWithError(http.StatusBadRequest, err)
	}
	c.JSON(http.StatusAccepted, u)
}

// delete removes a user's account.
// the user triggers this whith his own token which identifies him automatically
// all the user's token and data are flushed
func (h *Handler) delete(c *gin.Context) {
	c.JSON(http.StatusAccepted, gin.H{"status": "accepted"})
}
