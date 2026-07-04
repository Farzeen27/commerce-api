package main

import (
	"commerce-api/common"
	controllers "commerce-api/controllers"
	repos "commerce-api/repository"
	"commerce-api/router"
	"commerce-api/scheduler"
	"commerce-api/services"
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

	addressRepo := &repos.AddressRepository{}
	bannerRepo := &repos.BannerRepository{}
	cartRepo := &repos.CartRepository{}
	categoryRepo := &repos.CategoryRepository{}
	collectionRepo := &repos.CollectionRepository{}
	orderRepo := &repos.OrderRepository{}
	productRepo := &repos.ProductRepository{}
	reviewRepo := &repos.ReviewRepository{}
	userRepo := &repos.UserRepository{}
	wishlistRepo := &repos.WishlistRepository{}

	addressService := &services.AddressServices{AddressRepo: addressRepo}
	bannerService := &services.BannerServices{BannerRepo: bannerRepo}
	cartService := &services.CartServices{CartRepo: cartRepo}
	categoryService := &services.CategoryServices{CategoryRepo: categoryRepo}
	collectionService := &services.CollectionServices{CollectionRepo: collectionRepo}
	orderService := &services.OrderServices{OrderRepo: orderRepo}
	productService := &services.ProductServices{ProductRepo: productRepo}
	reviewService := &services.ReviewServices{ReviewRepo: reviewRepo}
	userService := &services.UserServices{UserRepo: userRepo}
	wishlistService := &services.WishlistServices{WishlistRepo: wishlistRepo}

	addressController := &controllers.AddressRestApi{AddressService: addressService}
	bannerController := &controllers.BannerRestApi{BannerService: bannerService}
	cartController := &controllers.CartRestApi{CartService: cartService}
	categoryController := &controllers.CategoryRestApi{CategoryService: categoryService}
	collectionController := &controllers.CollectionRestApi{CollectionService: collectionService}
	orderController := &controllers.OrderRestApi{OrderService: orderService}
	productController := &controllers.ProductRestApi{ProductService: productService}
	reviewController := &controllers.ReviewRestApi{ReviewService: reviewService}
	userController := &controllers.UserRestApi{UserService: userService, FireBaseApp: common.FirebaseApp}
	wishlistController := &controllers.WishlistRestApi{WishlistService: wishlistService}

	router.UserRoutes(r, userController)
	router.ProductRoutes(r, productController)
	router.CategoryRoutes(r, categoryController)
	router.BannerRoutes(r, bannerController)
	router.WishlistRoutes(r, wishlistController)
	router.CartRoutes(r, cartController)
	router.OrderRoutes(r, orderController)
	router.CollectionRoutes(r, collectionController)
	router.AddressRoutes(r, addressController)
	router.ReviewRoutes(r, reviewController)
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
