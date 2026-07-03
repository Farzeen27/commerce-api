package main

import (
	"commerce-api/common"
	controllers "commerce-api/controllers"
	"commerce-api/router"
	"commerce-api/scheduler"
	"os"

	"github.com/gin-gonic/gin"
)

func init() {
	//common.LoadConfig() //Environment variables are used for configuring credentials.
}

func main() {

	//ServIP := "0.0.0.0"

	r := gin.Default()

	r.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "Commerce API is running",
		})
	})

	common.InitCloudinary()
	common.InitFirebase()
	go scheduler.StartScheduler()

	router.UserRoutes(r, &controllers.UserRestApi{})
	router.ProductRoutes(r, &controllers.ProductRestApi{})
	router.CategoryRoutes(r, &controllers.CategoryRestApi{})
	router.BannerRoutes(r, &controllers.BannerRestApi{})
	router.WishlistRoutes(r, &controllers.WishlistRestApi{})
	router.CartRoutes(r, &controllers.CartRestApi{})
	router.OrderRoutes(r, &controllers.OrderRestApi{})
	router.CollectionRoutes(r, &controllers.CollectionRestApi{})
	router.AddressRoutes(r, &controllers.AddressRestApi{})
	router.ReviewRoutes(r, &controllers.ReviewRestApi{})
	router.HealthRoutes(r)

	// address := ServIP + ":" + common.Config.RestApiServerPort

	// log.Println("Listen. Rest " + ServIP + ":" + common.Config.RestApiServerPort)
	// r.Run(address)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	r.Run(":" + port)

}
