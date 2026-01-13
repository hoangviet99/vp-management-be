package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/hoangviet99/vp-management-be/contexts"
	"github.com/hoangviet99/vp-management-be/controllers"
	"github.com/hoangviet99/vp-management-be/middleware"
)

func SetupRoutes(router *gin.Engine, serviceCtx *contexts.ServiceContext) {
	// ===========================================================================
	// CONTROLLER
	// ===========================================================================

	departmentController := controllers.NewDepartmentController(serviceCtx)

	// ===========================================================================
	// ROUTER
	// ===========================================================================

	router.Use(middleware.CORSMiddleware())

	//SetupAuthRoutes(router, serviceCtx)
	router.Use(middleware.VerifyAuth(serviceCtx))

	// Department
	departmentRoutes := router.Group("/v1/departments")
	{
		departmentRoutes.GET("", departmentController.List)
		departmentRoutes.GET("/:id", departmentController.Detail)
		departmentRoutes.POST("", departmentController.Create)
		departmentRoutes.PUT("/:id", departmentController.Update)
		departmentRoutes.DELETE("/:id", departmentController.Delete)
		departmentRoutes.GET("/list-common", departmentController.ListCommon)
	}
}
