package router

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"bckndlab2/src/internal/storage"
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

	r.POST("/category", h.createCategory)
	r.GET("/category", h.listCategories)
	r.DELETE("/category", h.deleteCategory)

	r.POST("/record", h.createRecord)
	r.GET("/record", h.listRecords)
	r.GET("/record/:id", h.getRecord)
	r.DELETE("/record/:id", h.deleteRecord)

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

type categoryRequest struct {
	Name string `json:"name"`
}

func (h handler) createCategory(c *gin.Context) {
	var req categoryRequest
	if err := c.ShouldBindJSON(&req); err != nil || req.Name == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid payload"})
		return
	}

	category := h.store.CreateCategory(req.Name)
	c.JSON(http.StatusCreated, category)
}

func (h handler) listCategories(c *gin.Context) {
	categories := h.store.ListCategories()
	c.JSON(http.StatusOK, categories)
}

func (h handler) deleteCategory(c *gin.Context) {
	idStr := c.Query("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid category id"})
		return
	}

	if err := h.store.DeleteCategory(id); err != nil {
		if errors.Is(err, storage.ErrCategoryNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "category not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete category"})
		return
	}

	c.Status(http.StatusNoContent)
}

type createRecordRequest struct {
	UserID     int     `json:"user_id"`
	CategoryID int     `json:"category_id"`
	Amount     float64 `json:"amount"`
}

func (h handler) createRecord(c *gin.Context) {
	var req createRecordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid payload"})
		return
	}

	record, err := h.store.CreateRecord(req.UserID, req.CategoryID, req.Amount)
	if err != nil {
		switch {
		case errors.Is(err, storage.ErrUserNotFound):
			c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
		case errors.Is(err, storage.ErrCategoryNotFound):
			c.JSON(http.StatusNotFound, gin.H{"error": "category not found"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create record"})
		}
		return
	}

	c.JSON(http.StatusCreated, record)
}

func (h handler) getRecord(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid record id"})
		return
	}

	record, err := h.store.GetRecord(id)
	if err != nil {
		if errors.Is(err, storage.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "record not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch record"})
		return
	}

	c.JSON(http.StatusOK, record)
}

func (h handler) deleteRecord(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid record id"})
		return
	}

	if err := h.store.DeleteRecord(id); err != nil {
		if errors.Is(err, storage.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "record not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete record"})
		return
	}

	c.Status(http.StatusNoContent)
}

func (h handler) listRecords(c *gin.Context) {
	userIDParam := c.Query("user_id")
	categoryIDParam := c.Query("category_id")

	var (
		userID     *int
		categoryID *int
	)

	if userIDParam != "" {
		id, err := strconv.Atoi(userIDParam)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user_id"})
			return
		}
		userID = &id
	}

	if categoryIDParam != "" {
		id, err := strconv.Atoi(categoryIDParam)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid category_id"})
			return
		}
		categoryID = &id
	}

	records, err := h.store.FilterRecords(userID, categoryID)
	if err != nil {
		if errors.Is(err, storage.ErrRecordFilterInvalid) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "user_id or category_id is required"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list records"})
		return
	}

	c.JSON(http.StatusOK, records)
}
