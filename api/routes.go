package api

import "github.com/gin-gonic/gin"

func RegisterRoutes(router *gin.Engine, controller *Controller) {
	orders := router.Group("/orders")
	{
		orders.POST("", controller.CreateOrder)
		orders.GET("", controller.ListOrders)
		orders.GET("/:id", controller.GetOrder)
		orders.PUT("/:id/status", controller.UpdateOrderStatus)
	}
}
