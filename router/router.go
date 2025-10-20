package router

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"bckndlab2/storage"
)

type handler struct {
	store *storage.Store
}

func SetupRouter(store *storage.Store) *gin.Engine {
	r := gin.Default()
	h := handler{store: store}

	r.POST("/user", h.createUser)
	r.GET("/users", h.listUsers)
	r.GET("/user/:id", h.getUser)
	r.DELETE("/user/:id", h.deleteUser)

	return r
}

type createUserRequest struct {
	Name string `json:"name"`
}

func (h handler) createUser(c *gin.Context) {
	var req createUserRequest
	if err := c.ShouldBindJSON(&req); err != nil || req.Name == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid payload"})
		return
	}

	user := h.store.CreateUser(req.Name)
	c.JSON(http.StatusCreated, user)
}

func (h handler) listUsers(c *gin.Context) {
	users := h.store.ListUsers()
	c.JSON(http.StatusOK, users)
}

func (h handler) getUser(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user id"})
		return
	}

	user, err := h.store.GetUser(id)
	if err != nil {
		if errors.Is(err, storage.ErrUserNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch user"})
		return
	}

	c.JSON(http.StatusOK, user)
}

func (h handler) deleteUser(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user id"})
		return
	}

	if err := h.store.DeleteUser(id); err != nil {
		if errors.Is(err, storage.ErrUserNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete user"})
		return
	}

	c.Status(http.StatusNoContent)
}
