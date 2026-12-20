// Package middleware implement some cross domain middlewares
package middleware

import (
	"errors"
	"net/http"
	"uuid"

	"github.com/gin-gonic/gin"
)

// ListIDKey is the param key for the list_id in the URL
const ListIDKey = "list_id"

var (
	ErrListNotFound = errors.New("list not found")
	ErrListInvalid  = errors.New("invalid list id provided")
)

func ListAccess() gin.HandlerFunc {
	return func(c *gin.Context) {
		listID, err := uuid.Parse(c.Param("list_id"))
		if err != nil {
			c.AbortWithStatus(http.StatusBadRequest)
			return
		}

		c.Set(ListIDKey, listID)
		c.Next()
	}
}
