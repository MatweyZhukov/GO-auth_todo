package handler

import (
	todo "auth_todo"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// CreateItem godoc
// @Summary      Create todo item
// @Description  Create a new todo item in the specified list
// @Tags         Items
// @Security     ApiKeyAuth
// @Accept       json
// @Produce      json
// @Param        id path int true "List ID"
// @Param        input body todo.TodoItem true "Todo item data"
// @Success      201 {object} map[string]int "Todo item successfully created"
// @Failure      400 {object} ErrorResponse "Invalid request or list ID"
// @Failure      401 {object} ErrorResponse "Unauthorized"
// @Failure      404 {object} ErrorResponse "List not found"
// @Failure      500 {object} ErrorResponse "Internal server error"
// @Router       /api/lists/{id}/items [post]
func (h *Handler) CreateItem(ctx *gin.Context) {
	userID, err := getuserID(ctx)
	if err != nil {
		return
	}

	listID, err := strconv.Atoi(ctx.Param("id"))
	if err != nil || listID <= 0 {
		NewErrorResponse(ctx, http.StatusBadRequest, "invalid list id")
		return
	}

	var newItem todo.TodoItem
	if err := ctx.ShouldBindJSON(&newItem); err != nil {
		NewErrorResponse(ctx, http.StatusBadRequest, err.Error())
		return
	}

	id, err := h.services.TodoItem.CreateItem(userID, listID, newItem)
	if err != nil {
		if errors.Is(err, todo.ErrListNotFound) {
			NewErrorResponse(ctx, http.StatusNotFound, "list not found")
			return
		}

		NewErrorResponse(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	ctx.JSON(http.StatusCreated, map[string]any{"id": id})
}

// GetAllItems godoc
// @Summary      Get all todo items
// @Description  Get all todo items from the specified list
// @Tags         Items
// @Security     ApiKeyAuth
// @Produce      json
// @Param        id path int true "List ID"
// @Success      200 {array} todo.TodoItem "List of todo items"
// @Failure      400 {object} ErrorResponse "Invalid list ID"
// @Failure      401 {object} ErrorResponse "Unauthorized"
// @Failure      404 {object} ErrorResponse "List not found"
// @Failure      500 {object} ErrorResponse "Internal server error"
// @Router       /api/lists/{id}/items [get]
func (h *Handler) GetAllItems(ctx *gin.Context) {
	userID, err := getuserID(ctx)
	if err != nil {
		return
	}

	listID, err := strconv.Atoi(ctx.Param("id"))
	if err != nil || listID <= 0 {
		NewErrorResponse(ctx, http.StatusBadRequest, "invalid list id")
		return
	}

	items, err := h.services.TodoItem.GetAllItems(userID, listID)
	if err != nil {
		if errors.Is(err, todo.ErrListNotFound) {
			NewErrorResponse(ctx, http.StatusNotFound, "list not found")
			return
		}

		NewErrorResponse(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	ctx.JSON(http.StatusOK, items)
}

// GetItemByID godoc
// @Summary      Get todo item by ID
// @Description  Get a specific todo item by its ID
// @Tags         Items
// @Security     ApiKeyAuth
// @Produce      json
// @Param        id path int true "Todo item ID"
// @Success      200 {object} todo.TodoItem "Todo item"
// @Failure      400 {object} ErrorResponse "Invalid item ID"
// @Failure      401 {object} ErrorResponse "Unauthorized"
// @Failure      404 {object} ErrorResponse "Todo item not found"
// @Failure      500 {object} ErrorResponse "Internal server error"
// @Router       /api/items/{id} [get]
func (h *Handler) GetItemByID(ctx *gin.Context) {
	userID, err := getuserID(ctx)
	if err != nil {
		return
	}

	itemID, err := strconv.Atoi(ctx.Param("id"))
	if err != nil || itemID <= 0 {
		NewErrorResponse(ctx, http.StatusBadRequest, "invalid item id")
		return
	}

	item, err := h.services.TodoItem.GetItemByID(userID, itemID)
	if err != nil {
		if errors.Is(err, todo.ErrItemNotFound) {
			NewErrorResponse(ctx, http.StatusNotFound, "todo item not found")
			return
		}

		NewErrorResponse(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	ctx.JSON(http.StatusOK, item)
}

// UpdateItemByID godoc
// @Summary      Update todo item
// @Description  Update fields of an existing todo item
// @Tags         Items
// @Security     ApiKeyAuth
// @Accept       json
// @Produce      json
// @Param        id path int true "Todo item ID"
// @Param        input body todo.UpdateItemBody true "Fields to update"
// @Success      204 "Todo item successfully updated"
// @Failure      400 {object} ErrorResponse "Invalid item ID, request body or no update fields"
// @Failure      401 {object} ErrorResponse "Unauthorized"
// @Failure      404 {object} ErrorResponse "Todo item not found"
// @Failure      500 {object} ErrorResponse "Internal server error"
// @Router       /api/items/{id} [patch]
func (h *Handler) UpdateItemByID(ctx *gin.Context) {
	userID, err := getuserID(ctx)
	if err != nil {
		return
	}

	itemID, err := strconv.Atoi(ctx.Param("id"))
	if err != nil || itemID <= 0 {
		NewErrorResponse(ctx, http.StatusBadRequest, "invalid item id")
		return
	}

	var updatedItem todo.UpdateItemBody
	decoder := json.NewDecoder(ctx.Request.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&updatedItem); err != nil {
		NewErrorResponse(ctx, http.StatusBadRequest, err.Error())
		return
	}

	if err := h.services.TodoItem.UpdateItemByID(userID, itemID, updatedItem); err != nil {
		if errors.Is(err, todo.ErrItemNotFound) {
			NewErrorResponse(ctx, http.StatusNotFound, "todo item not found")
			return
		}

		if errors.Is(err, todo.ErrNoUpdateFields) {
			NewErrorResponse(ctx, http.StatusBadRequest, err.Error())
			return
		}

		NewErrorResponse(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	ctx.Status(http.StatusNoContent)
}

// DeleteItemByID godoc
// @Summary      Delete todo item
// @Description  Delete an existing todo item by its ID
// @Tags         Items
// @Security     ApiKeyAuth
// @Produce      json
// @Param        id path int true "Todo item ID"
// @Success      204 "Todo item successfully deleted"
// @Failure      400 {object} ErrorResponse "Invalid item ID"
// @Failure      401 {object} ErrorResponse "Unauthorized"
// @Failure      404 {object} ErrorResponse "Todo item not found"
// @Failure      500 {object} ErrorResponse "Internal server error"
// @Router       /api/items/{id} [delete]
func (h *Handler) DeleteItemByID(ctx *gin.Context) {
	userID, err := getuserID(ctx)
	if err != nil {
		return
	}

	itemID, err := strconv.Atoi(ctx.Param("id"))
	if err != nil || itemID <= 0 {
		NewErrorResponse(ctx, http.StatusBadRequest, "invalid item id")
		return
	}

	if err := h.services.TodoItem.DeleteItemByID(userID, itemID); err != nil {
		if errors.Is(err, todo.ErrItemNotFound) {
			NewErrorResponse(ctx, http.StatusNotFound, "todo item not found")
			return
		}

		NewErrorResponse(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	ctx.Status(http.StatusNoContent)
}
