package main

import (
	"eventsAndAttendees/db"
	"eventsAndAttendees/initializers"
	"eventsAndAttendees/middleware"
	"eventsAndAttendees/routes"
	"fmt"
	"log"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
)

func main() {
	//----> Load environment variables
	if err := initializers.LoadEnvVariable(); err != nil {
		log.Fatal(err)
	}

	//----> Connect to database
	DB, err := db.ConnectDatabase()

	//----> Check for error
	if err != nil {
		log.Fatal(err)
	}

	//----> Initialize fiber app.
	app := fiber.New()

	//----> Custom CORS configuration
	app.Use(cors.New(cors.Config{
		AllowOrigins:     "http://localhost:4200, http://localhost:5174", // Comma-separated list of origins
		AllowHeaders:     "Origin, Content-Type, Accept",                 // Allowed headers
		AllowMethods:     "GET, POST, HEAD, PUT, DELETE, PATCH",          // Allowed methods
		AllowCredentials: true,                                           // Set to true if you need to handle cookies/credentials
	}))

	//----> Public routes.
	unprotectedRoutes := app.Group("/api/auth")
	routes.PublicRoutes(unprotectedRoutes, DB)

	//----> Protected routes.
	protectedRoutes := app.Group("/api")
	protectedRoutes.Use(middleware.VerifyTokenJwt)
	routes.ProtectedRoutes(protectedRoutes, DB)

	//----> Admin routes.
	adminRoutes := app.Group("/api")
	adminRoutes.Use(middleware.VerifyTokenJwt, middleware.AdminRolePermission)
	routes.AdminRoutes(adminRoutes, DB)

	err = app.Listen(":5000")
	if err != nil {
		log.Fatal(err)

	}

	fmt.Println("Server is running on port 5000")

}
