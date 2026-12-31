// Package handler содержит HTTP-обработчики, middleware и маршрутизацию API.
package handler

import (
	"auth_todo/pkg/service"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	_ "auth_todo/docs"
)

type Handler struct {
	services *service.Service
}

func NewHandler(services *service.Service) *Handler {
	return &Handler{services: services}
}

func (h *Handler) InitRoutes() *gin.Engine {
	router := gin.New()

	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	auth := router.Group("/auth")
	{
		auth.POST("/sign-up", h.SignUp)
		auth.POST("/sign-in", h.SignIn)
	}

	api := router.Group("/api", h.userIDentity)
	{
		lists := api.Group("/lists")
		{
			lists.POST("/", h.CreateList)
			lists.GET("/", h.GetAllLists)
			lists.GET("/:id", h.GetListByID)
			lists.PATCH("/:id", h.UpdateListByID)
			lists.DELETE("/:id", h.DeleteListByID)

			items := lists.Group("/:id/items")
			{
				items.POST("/", h.CreateItem)
				items.GET("/", h.GetAllItems)
			}
		}

		items := api.Group("/items")
		{
			items.GET("/:id", h.GetItemByID)
			items.PATCH("/:id", h.UpdateItemByID)
			items.DELETE("/:id", h.DeleteItemByID)
		}
	}

	return router
}
