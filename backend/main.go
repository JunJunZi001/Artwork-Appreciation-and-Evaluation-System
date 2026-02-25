package main

import (
	"backend/controller"
	"backend/db_tools"
	"fmt"
	"log"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt"
)

func main() {

	// Create a default Gin router engine
	// Database configuration

	user := "root"
	password := "password" //Enter your own MySQL password
	dbName := "fyp_db"     //You can choose the database name you like

	// Set up CORS middleware
	gin.SetMode(gin.ReleaseMode)
	router := gin.Default()
	router.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	})

	// Initialize database
	database, err := db_tools.InitializeDB(user, password, dbName)
	if err != nil {
		log.Fatalf("Database initialization failed: %v", err)
	}

	// Auto migrate user table
	err = db_tools.Migrate(database)
	if err != nil {
		log.Fatalf("Migration failed: %v", err)
	}

	log.Println("Database and user table created successfully.")

	// Inject database instance into context
	router.Use(func(c *gin.Context) {
		c.Set("db", database)
		c.Next()
	})

	// Configure static file service for accessing uploaded images (placed before JWT authentication middleware, allowing unauthenticated access)
	router.Static("/uploads_for_evaluation", "./uploads_for_evaluation")

	// JWT authentication middleware
	router.Use(func(c *gin.Context) {
		// Skip authentication for login and register endpoints
		if c.Request.URL.Path == "/login" || c.Request.URL.Path == "/register" {
			c.Next()
			return
		}

		// Try to get token from Authorization header
		var tokenString string
		authorization := c.GetHeader("Authorization")

		// If Authorization header exists
		if authorization != "" {
			// Parse Bearer token
			const prefix = "Bearer "
			if !strings.HasPrefix(authorization, prefix) {
				c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid authentication token format"})
				c.Abort()
				return
			}
			tokenString = authorization[len(prefix):]
		} else {
			// Try to get token from URL query parameters
			tokenString = c.Query("token")
			if tokenString == "" {
				c.JSON(http.StatusUnauthorized, gin.H{"error": "Authentication token not provided"})
				c.Abort()
				return
			}
		}
		claims := &controller.Claims{}

		// Parse JWT token
		token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
			return controller.JwtKey, nil
		})

		if err != nil || !token.Valid {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid authentication token"})
			c.Abort()
			return
		}

		// Store user information in context
		c.Set("userName", claims.UserName)
		c.Next()
	})

	// User authentication related routes
	router.POST("/register", controller.Register)
	router.POST("/login", controller.Login)

	// Image upload route
	router.POST("/api/upload/image", controller.UploadImage)
	// Evaluation upload route
	router.POST("/api/evaluation/upload", controller.UploadEvaluation)
	// Evaluation history route
	router.GET("/api/evaluation/history", controller.GetEvaluationHistory)

	fmt.Println("Proccessing...")
	//result, err := controller.Call_model() // Get the returned JSON string

	// Define a GET request route
	router.GET("/", func(c *gin.Context) {
		// Call the Call_model function in controller
		if err != nil {
			// If an error occurs, return a 500 error
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": err.Error(),
			})
			return
		}

		// Return the model's output result
		c.JSON(http.StatusOK, gin.H{
			"result": "hello world",
		})
	})

	// Start HTTP server
	if err := router.Run(":8080"); err != nil {
		panic("Failed to run the server: " + err.Error())
	}

}
