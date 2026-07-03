package router

import (
	controller "commerce-api/controllers"
	"commerce-api/middleware"

	"github.com/gin-gonic/gin"
)

func UserRoutes(r *gin.Engine, h *controller.UserRestApi) {

	user := r.Group("/user")
	{
		user.POST("/register", h.Register)
		user.POST("/login", h.Login)
	}

	protected := r.Group("/user")
	protected.Use(middleware.JWTAuth())
	{
		protected.PUT("/update", h.UpdateUser)
		protected.GET("/getbyid", h.GetById)
		protected.POST("/logout", h.Logout)
		protected.GET("/getallcustomers", h.GetAllCustomers)
	}

}

func ProductRoutes(r *gin.Engine, h *controller.ProductRestApi) {

	product := r.Group("/product")
	{
		product.GET("/getall", h.GetAll)
	}
	protected := r.Group("/product")
	protected.Use(middleware.JWTAuth())
	{
		protected.POST("/create", h.Create)
		protected.PUT("/update", h.Update)
		protected.GET("/getbybarcode", h.GetProductByBarcode)
		protected.PUT("/delete", h.Delete)
	}
}

func CategoryRoutes(r *gin.Engine, h *controller.CategoryRestApi) {

	category := r.Group("/category")
	{
		category.GET("/getall", h.GetAll)
	}
	protected := r.Group("/category")
	protected.Use(middleware.JWTAuth())
	{
		protected.POST("/create", h.Create)
		protected.PUT("/update", h.Update)
		protected.GET("/getbyid", h.GetById)
		protected.PUT("/delete", h.Delete)
	}
}

func BannerRoutes(r *gin.Engine, h *controller.BannerRestApi) {

	protected := r.Group("/banner")
	protected.Use(middleware.JWTAuth())
	{
		protected.POST("/create", h.Create)
		protected.PUT("/update", h.Update)
		protected.GET("/getall", h.GetAll)
		protected.PUT("/delete", h.Delete)
	}
}

func WishlistRoutes(r *gin.Engine, h *controller.WishlistRestApi) {

	protected := r.Group("/wishlist")
	protected.Use(middleware.JWTAuth())
	{
		protected.POST("/create", h.Create)
		protected.GET("/getallbyuserid", h.GetAllByUserId)
		protected.PUT("/delete", h.Delete)
	}
}

func CartRoutes(r *gin.Engine, h *controller.CartRestApi) {

	protected := r.Group("/cart")
	protected.Use(middleware.JWTAuth())
	{
		protected.POST("/create", h.Create)
		protected.GET("/getallbyuserid", h.GetAllByUserId)
		protected.PUT("/update", h.Update)
	}
}

func OrderRoutes(r *gin.Engine, h *controller.OrderRestApi) {

	protected := r.Group("/order")
	protected.Use(middleware.JWTAuth())

	{
		protected.POST("/create", h.Create)
		protected.GET("/getallbyuserid", h.GetAllByUserId)
		protected.PUT("/verifypayment", h.VerifyPayment)
		protected.PUT("/updatedeliverystatus", h.UpdateDeliveryStatus)
		protected.POST("/cancel", h.Cancel)
	}
}

func CollectionRoutes(r *gin.Engine, h *controller.CollectionRestApi) {

	collection := r.Group("/collection")
	{
		collection.GET("/getall", h.GetAll)
	}

	protected := r.Group("/collection")
	protected.Use(middleware.JWTAuth())
	{
		protected.POST("/create", h.Create)
		protected.PUT("/update", h.Update)
		protected.PUT("/delete", h.Delete)
	}
}

func AddressRoutes(r *gin.Engine, h *controller.AddressRestApi) {

	protected := r.Group("/address")
	protected.Use(middleware.JWTAuth())
	{
		protected.POST("/create", h.Create)
		protected.PUT("/update", h.Update)
		protected.GET("/getallbyuserid", h.GetAllByUserId)
		protected.PUT("/delete", h.Delete)
	}
}

func ReviewRoutes(r *gin.Engine, h *controller.ReviewRestApi) {
	review := r.Group("/review")
	{
		review.GET("/getall", h.GetAll)
	}
	protected := r.Group("/review")
	protected.Use(middleware.JWTAuth())
	{
		protected.POST("/create", h.Create)
		protected.PUT("/update", h.Update)
		protected.PUT("/delete", h.Delete)
	}
}

func HealthRoutes(r *gin.Engine) {

	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "running",
		})
	})

}
