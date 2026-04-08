package main

import (
	"99team-user-service/config"
	"99team-user-service/internal/handler"
	"99team-user-service/internal/infrastructure/database"
	"99team-user-service/internal/infrastructure/database/query"
	"99team-user-service/internal/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {

	// Load environment variables
	env, err := config.LoadConfig(".env")
	if err != nil {
		panic(err)
	}

	// Initialize database connection
	dbConfig := database.DbConfig{
		Host:     env["DB_HOST"],
		Port:     env["DB_PORT"],
		User:     env["DB_USER"],
		Password: env["DB_PASSWORD"],
		Name:     env["DB_NAME"],
	}

	postgre, err := database.NewDatabase(dbConfig)
	if err != nil {
		panic(err)
	}
	defer postgre.Close()

	// Initialize repositories, services, and handlers
	userRepo := query.NewQuery(postgre.DB)

	// Initialize services
	service := service.NewUserService(userRepo)

	// Initialize handlers
	handler := handler.NewUserHandler(service)

	// Set up Gin router and routes
	router := gin.Default()
	router.GET("/users", handler.GetAll)
	router.GET("/users/:id", handler.GetById)
	router.GET("/users/list", handler.GetByIds)
	router.POST("/users", handler.Create)

	server := &http.Server{
		Addr:    env["APP_PORT"],
		Handler: router,
	}

	// Start the server
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		panic(err)
	}

}
