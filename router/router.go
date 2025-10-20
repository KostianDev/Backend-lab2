package router

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"bckndlab2/storage"
)

type handler struct {
	store *storage.Store
}

func SetupRouter(store *storage.Store) *gin.Engine {
	r := gin.Default()
	h := handler{store: store}

	r.GET("/", h.handleRoot)

	return r
}

func (h handler) handleRoot(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "Hello, World!"})
}
