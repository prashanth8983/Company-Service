package main

import (
	"net/http"
	"os"

	"company-service/pkg/configs/mongo"
	"company-service/pkg/consts"
	"company-service/pkg/dto/common"
	m_company "company-service/pkg/models/company/m_company"
	companies_route "company-service/pkg/routes/companies"
	members_route "company-service/pkg/routes/members"
	stats_route "company-service/pkg/routes/stats"
	"company-service/pkg/services/utils/logger"

	"github.com/gin-contrib/requestid"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	defer handlePanic()

	// Load .env file
	if err := godotenv.Load(); err != nil {
		logger.Info("No .env file found, using environment variables")
	}

	r := gin.New()

	// Request ID middleware
	r.Use(requestid.New(
		requestid.WithGenerator(func() string {
			return "-"
		}),
		requestid.WithCustomHeaderStrKey("correlationId"),
	))

	// Recovery middleware
	r.Use(gin.CustomRecovery(func(c *gin.Context, recovered interface{}) {
		httpResp := common.HttpErrorResponse{
			Error: consts.ERROR_SERVER,
			Status: common.StatusResponse{
				Msg:   consts.DEFAULT,
				Error: true,
			},
		}
		if a := recover(); a != nil {
			logger.Error("Panic recovery: " + a.(string))
		}
		c.JSON(http.StatusInternalServerError, httpResp)
	}))

	// 404 handler
	r.NoRoute(func(c *gin.Context) {
		c.JSON(http.StatusNotFound, gin.H{
			"error":   "APINotFound",
			"message": "Invalid request",
		})
	})

	// Connect MongoDB
	mongo.Connect()

	// Initialize collections
	m_company.SetCollection(mongo.GetCollection(m_company.COLLECTION, m_company.DATABASE))

	// Register routes
	companies_route.Route(r)
	members_route.Route(r)
	stats_route.Route(r)

	// Health check
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "healthy",
			"service": "company-service",
		})
	})

	// Start HTTP server
	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "8080"
	}

	logger.Info("Starting company-service on port " + port)
	r.Run(":" + port)
}

func handlePanic() {
	if a := recover(); a != nil {
		logger.Error("Failed to start server: " + a.(string))
	}
}
