package handler

import (
	todo "auth_todo"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
)

// SignUp godoc
// @Summary      User registration
// @Description  Register a new user account
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Param        input body todo.SignUpInput true "User registration data"
// @Success      201 {object} map[string]int "User successfully registered"
// @Failure      400 {object} ErrorResponse "Invalid request body"
// @Failure      409 {object} ErrorResponse "User already exists"
// @Failure      500 {object} ErrorResponse "Internal server error"
// @Router       /auth/sign-up [post]
func (h *Handler) SignUp(ctx *gin.Context) {
	var newUser todo.SignUpInput
	if err := ctx.ShouldBindJSON(&newUser); err != nil {
		NewErrorResponse(ctx, http.StatusBadRequest, err.Error())
		return
	}

	id, err := h.services.Authorization.CreateUser(newUser)
	if err != nil {
		if errors.Is(err, todo.ErrUserAlreadyExists) {
			NewErrorResponse(ctx, http.StatusConflict, err.Error())
			return
		}

		NewErrorResponse(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	ctx.JSON(http.StatusCreated, map[string]any{"id": id})
}

// SignIn godoc
// @Summary      User authorization
// @Description  Authenticate user and return JWT token
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Param        input body todo.SignInInput true "User credentials"
// @Success      200 {object} map[string]string "JWT token"
// @Failure      400 {object} ErrorResponse "Invalid request body"
// @Failure      401 {object} ErrorResponse "Invalid credentials"
// @Failure      500 {object} ErrorResponse "Internal server error"
// @Router       /auth/sign-in [post]
func (h *Handler) SignIn(ctx *gin.Context) {
	var input todo.SignInInput

	if err := ctx.ShouldBindJSON(&input); err != nil {
		NewErrorResponse(ctx, http.StatusBadRequest, err.Error())
		return
	}

	token, err := h.services.Authorization.GenerateToken(input.Username, input.Password)
	if err != nil {
		if errors.Is(err, todo.ErrInvalidCredentials) {
			NewErrorResponse(ctx, http.StatusUnauthorized, err.Error())
			return
		}

		NewErrorResponse(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	ctx.JSON(http.StatusOK, map[string]any{"token": token})
}
