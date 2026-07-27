package router

import (
	"lost-and-found/controller"
	_ "lost-and-found/docs"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func SetupRouter() *gin.Engine {
	router := gin.Default()

	router.Use(cors.Default())

	// Swagger UI
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// 用户管理路由
	users := router.Group("api/v1/users")
	{
		users.POST("/register", controller.UserRegister)
		users.POST("/login", controller.UserLogin)
		users.GET("/me", controller.GetUserInfo)
		users.PUT("/me", controller.UpdateUserInfo)
		users.GET("/:id", controller.GetUserPublishInfo)
		users.GET("/:id/items", controller.GetUserPublishItems)
	}

	// 分类管理路由
	categories := router.Group("api/v1/categories")
	{
		categories.GET("/", controller.GetCategories)
		categories.GET("/:id", controller.GetCategoriesInfoByID)
	}

	// 发布失物路由
	items := router.Group("api/v1/items")
	{
		items.GET("/", controller.GetAllItems)
		items.GET("/:id", controller.GetItemsByID)
		items.POST("/", controller.CreateItems)
		items.PUT("/:id", controller.UpdateItemsByID)
		items.DELETE("/:id", controller.DeleteItemsByID)
		items.PUT("/:id/status", controller.UpdateItemsStatusByID)
	}

	// 招领模块路由
	claims := router.Group("api/v1/claims")
	{
		claims.POST("/", controller.InitiateClaim)
		claims.PUT("/:id/approve", controller.ApproveClaim)
		claims.PUT("/:id/reject", controller.RejectClaim)
		claims.PUT("/:id/complete", controller.CompleteClaim)
		claims.GET("/my-claims", controller.GetMyClaimLists)
		claims.GET("/my-received", controller.GetMyReceivedClaimLists)
	}

	// 收藏模块路由
	favorites := router.Group("api/v1/favorites")
	{
		favorites.POST("/", controller.LostCollection)
		favorites.DELETE("/:item_id", controller.DeleteLostCollection)
		favorites.GET("/", controller.GetMyCollectionLists)
	}

	return router
}
