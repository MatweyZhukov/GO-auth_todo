package handler

import (
	todo "auth_todo"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// CreateList godoc
// @Summary      Create todo list
// @Description  Create a new todo list for the authenticated user
// @Tags         Lists
// @Security     ApiKeyAuth
// @Accept       json
// @Produce      json
// @Param        input body todo.TodoList true "Todo list data"
// @Success      201 {object} map[string]int "Created todo list ID"
// @Failure      400 {object} ErrorResponse
// @Failure      401 {object} ErrorResponse
// @Failure      500 {object} ErrorResponse
// @Router       /api/lists [post]
func (h *Handler) CreateList(ctx *gin.Context) {
	userID, err := getuserID(ctx)
	if err != nil {
		return
	}

	var newList todo.TodoList
	if err := ctx.ShouldBindJSON(&newList); err != nil {
		NewErrorResponse(ctx, http.StatusBadRequest, err.Error())
		return
	}

	id, err := h.services.TodoList.CreateList(userID, newList)
	if err != nil {
		NewErrorResponse(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	ctx.JSON(http.StatusCreated, map[string]any{"id": id})
}

// GetAllLists godoc
// @Summary      Get all todo lists
// @Description  Get all todo lists belonging to the authenticated user
// @Tags         Lists
// @Security     ApiKeyAuth
// @Produce      json
// @Success      200 {array} todo.TodoList
// @Failure      401 {object} ErrorResponse
// @Failure      500 {object} ErrorResponse
// @Router       /api/lists [get]
func (h *Handler) GetAllLists(ctx *gin.Context) {
	userID, err := getuserID(ctx)
	if err != nil {
		return
	}

	lists, err := h.services.TodoList.GetAllLists(userID)
	if err != nil {
		NewErrorResponse(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	ctx.JSON(http.StatusOK, lists)
}

// GetListByID godoc
// @Summary      Get todo list by ID
// @Description  Get a specific todo list belonging to the authenticated user
// @Tags         Lists
// @Security     ApiKeyAuth
// @Produce      json
// @Param        id path int true "Todo list ID"
// @Success      200 {object} todo.TodoList
// @Failure      400 {object} ErrorResponse
// @Failure      401 {object} ErrorResponse
// @Failure      404 {object} ErrorResponse
// @Failure      500 {object} ErrorResponse
// @Router       /api/lists/{id} [get]
func (h *Handler) GetListByID(ctx *gin.Context) {
	userID, err := getuserID(ctx)
	if err != nil {
		return
	}

	listID, err := strconv.Atoi(ctx.Param("id"))
	if err != nil || listID <= 0 {
		NewErrorResponse(ctx, http.StatusBadRequest, "invalid list id")
		return
	}

	list, err := h.services.TodoList.GetListByID(userID, listID)
	if err != nil {
		if errors.Is(err, todo.ErrListNotFound) {
			NewErrorResponse(ctx, http.StatusNotFound, "todo list not found")
			return
		}

		NewErrorResponse(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	ctx.JSON(http.StatusOK, list)
}

// UpdateListByID godoc
// @Summary      Update todo list
// @Description  Update a specific todo list belonging to the authenticated user
// @Tags         Lists
// @Security     ApiKeyAuth
// @Accept       json
// @Param        id path int true "Todo list ID"
// @Param        input body todo.UpdateListBody true "Fields to update"
// @Success      204 "Todo list updated successfully"
// @Failure      400 {object} ErrorResponse
// @Failure      401 {object} ErrorResponse
// @Failure      404 {object} ErrorResponse
// @Failure      500 {object} ErrorResponse
// @Router       /api/lists/{id} [patch]
func (h *Handler) UpdateListByID(ctx *gin.Context) {
	userID, err := getuserID(ctx)
	if err != nil {
		return
	}

	listID, err := strconv.Atoi(ctx.Param("id"))
	if err != nil || listID <= 0 {
		NewErrorResponse(ctx, http.StatusBadRequest, "invalid list id")
		return
	}

	var updatedList todo.UpdateListBody
	decoder := json.NewDecoder(ctx.Request.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&updatedList); err != nil {
		NewErrorResponse(ctx, http.StatusBadRequest, err.Error())
		return
	}

	if err := h.services.TodoList.UpdateListByID(userID, listID, updatedList); err != nil {
		if errors.Is(err, todo.ErrListNotFound) {
			NewErrorResponse(ctx, http.StatusNotFound, "todo list not found")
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

// DeleteListByID godoc
// @Summary      Delete todo list
// @Description  Delete a specific todo list belonging to the authenticated user
// @Tags         Lists
// @Security     ApiKeyAuth
// @Param        id path int true "Todo list ID"
// @Success      204 "Todo list deleted successfully"
// @Failure      400 {object} ErrorResponse
// @Failure      401 {object} ErrorResponse
// @Failure      404 {object} ErrorResponse
// @Failure      500 {object} ErrorResponse
// @Router       /api/lists/{id} [delete]
func (h *Handler) DeleteListByID(ctx *gin.Context) {
	userID, err := getuserID(ctx)
	if err != nil {
		return
	}

	listID, err := strconv.Atoi(ctx.Param("id"))
	if err != nil || listID <= 0 {
		NewErrorResponse(ctx, http.StatusBadRequest, "invalid list id")
		return
	}

	if err := h.services.TodoList.DeleteListByID(userID, listID); err != nil {
		if errors.Is(err, todo.ErrListNotFound) {
			NewErrorResponse(ctx, http.StatusNotFound, "todo list not found")
			return
		}

		NewErrorResponse(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	ctx.Status(http.StatusNoContent)
}
