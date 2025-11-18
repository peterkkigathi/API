package api

import (
	"database/sql"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/nipunapamuditha/contextalarm/middleware"
	"github.com/nipunapamuditha/contextalarm/models"
	"github.com/nipunapamuditha/contextalarm/services"
	"github.com/nipunapamuditha/contextalarm/logging"
)

// PersonalSubscriptionAPI handles HTTP requests for personal subscription management
type PersonalSubscriptionAPI struct {
	subscriptionService *services.SubscriptionService
}

// NewPersonalSubscriptionAPI creates a new PersonalSubscriptionAPI instance
func NewPersonalSubscriptionAPI(subscriptionService *services.SubscriptionService) *PersonalSubscriptionAPI {
	return &PersonalSubscriptionAPI{
		subscriptionService: subscriptionService,
	}
}

// PersonalSubscriptionsResponse represents the response for getting all personal subscriptions
type PersonalSubscriptionsResponse struct {
	Subscriptions []models.PersonalSubscription `json:"subscriptions"`
	Stats         *models.SubscriptionStats     `json:"stats"`
}

// GetUserPersonalSubscriptions handles GET /api/personal-subscriptions
func (api *PersonalSubscriptionAPI) GetUserPersonalSubscriptions(c *gin.Context) {
	userEmail := c.GetString("userEmail")
	if userEmail == "" {
		logging.LogError("personal_subscription_api", "get_user_subscriptions_no_email", 
			nil, map[string]interface{}{
				"endpoint": "/api/personal-subscriptions",
			})
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	// Get subscriptions
	subscriptions, err := api.subscriptionService.GetUserPersonalSubscriptions(userEmail)
	if err != nil {
		logging.LogError("personal_subscription_api", "get_user_subscriptions_error", err, 
			map[string]interface{}{
				"user_email": userEmail,
			})
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve subscriptions"})
		return
	}

	// Get stats
	stats, err := api.subscriptionService.GetPersonalSubscriptionStats(userEmail)
	if err != nil {
		logging.LogError("personal_subscription_api", "get_user_subscription_stats_error", err, 
			map[string]interface{}{
				"user_email": userEmail,
			})
		// Continue without stats if there's an error
		stats = nil
	}

	response := PersonalSubscriptionsResponse{
		Subscriptions: subscriptions,
		Stats:         stats,
	}

	logging.LogInfo("personal_subscription_api", "Retrieved user personal subscriptions successfully", 
		map[string]interface{}{
			"user_email":         userEmail,
			"subscription_count": len(subscriptions),
		})

	c.JSON(http.StatusOK, response)
}

// GetPersonalSubscription handles GET /api/personal-subscriptions/:id
func (api *PersonalSubscriptionAPI) GetPersonalSubscription(c *gin.Context) {
	userEmail := c.GetString("userEmail")
	if userEmail == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid subscription ID"})
		return
	}

	subscription, err := api.subscriptionService.GetPersonalSubscriptionByID(userEmail, id)
	if err != nil {
		logging.LogError("personal_subscription_api", "get_subscription_error", err, 
			map[string]interface{}{
				"user_email":      userEmail,
				"subscription_id": id,
			})
		c.JSON(http.StatusNotFound, gin.H{"error": "Subscription not found"})
		return
	}

	c.JSON(http.StatusOK, subscription)
}

// CreatePersonalSubscription handles POST /api/personal-subscriptions
func (api *PersonalSubscriptionAPI) CreatePersonalSubscription(c *gin.Context) {
	userEmail := c.GetString("userEmail")
	if userEmail == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	var req models.CreateSubscriptionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		logging.LogError("personal_subscription_api", "create_subscription_bind_error", err, 
			map[string]interface{}{
				"user_email": userEmail,
			})
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request data"})
		return
	}

	subscription, err := api.subscriptionService.CreatePersonalSubscription(userEmail, &req)
	if err != nil {
		logging.LogError("personal_subscription_api", "create_subscription_error", err, 
			map[string]interface{}{
				"user_email":        userEmail,
				"subscription_name": req.SubscriptionName,
				"provider":          req.Provider,
			})
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create subscription"})
		return
	}

	logging.LogInfo("personal_subscription_api", "Personal subscription created successfully", 
		map[string]interface{}{
			"id":                subscription.ID,
			"user_email":        userEmail,
			"subscription_name": subscription.SubscriptionName,
		})

	c.JSON(http.StatusCreated, subscription)
}

// UpdatePersonalSubscription handles PUT /api/personal-subscriptions/:id
func (api *PersonalSubscriptionAPI) UpdatePersonalSubscription(c *gin.Context) {
	userEmail := c.GetString("userEmail")
	if userEmail == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid subscription ID"})
		return
	}

	var req models.UpdateSubscriptionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		logging.LogError("personal_subscription_api", "update_subscription_bind_error", err, 
			map[string]interface{}{
				"user_email":      userEmail,
				"subscription_id": id,
			})
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request data"})
		return
	}

	subscription, err := api.subscriptionService.UpdatePersonalSubscription(userEmail, id, &req)
	if err != nil {
		logging.LogError("personal_subscription_api", "update_subscription_error", err, 
			map[string]interface{}{
				"user_email":      userEmail,
				"subscription_id": id,
			})
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update subscription"})
		return
	}

	logging.LogInfo("personal_subscription_api", "Personal subscription updated successfully", 
		map[string]interface{}{
			"id":         subscription.ID,
			"user_email": userEmail,
		})

	c.JSON(http.StatusOK, subscription)
}

// DeletePersonalSubscription handles DELETE /api/personal-subscriptions/:id
func (api *PersonalSubscriptionAPI) DeletePersonalSubscription(c *gin.Context) {
	userEmail := c.GetString("userEmail")
	if userEmail == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid subscription ID"})
		return
	}

	err = api.subscriptionService.DeletePersonalSubscription(userEmail, id)
	if err != nil {
		logging.LogError("personal_subscription_api", "delete_subscription_error", err, 
			map[string]interface{}{
				"user_email":      userEmail,
				"subscription_id": id,
			})
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete subscription"})
		return
	}

	logging.LogInfo("personal_subscription_api", "Personal subscription deleted successfully", 
		map[string]interface{}{
			"user_email":      userEmail,
			"subscription_id": id,
		})

	c.JSON(http.StatusOK, gin.H{"message": "Subscription deleted successfully"})
}

// GetPersonalSubscriptionStats handles GET /api/personal-subscriptions/stats
func (api *PersonalSubscriptionAPI) GetPersonalSubscriptionStats(c *gin.Context) {
	userEmail := c.GetString("userEmail")
	if userEmail == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	stats, err := api.subscriptionService.GetPersonalSubscriptionStats(userEmail)
	if err != nil {
		logging.LogError("personal_subscription_api", "get_subscription_stats_error", err, 
			map[string]interface{}{
				"user_email": userEmail,
			})
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve subscription statistics"})
		return
	}

	logging.LogInfo("personal_subscription_api", "Retrieved personal subscription stats successfully", 
		map[string]interface{}{
			"user_email":          userEmail,
			"total_subscriptions": stats.TotalSubscriptions,
		})

	c.JSON(http.StatusOK, stats)
}

// SetupPersonalSubscriptionRoutes sets up all personal subscription management related routes
func SetupPersonalSubscriptionRoutes(router *gin.RouterGroup, db *sql.DB) {
	subscriptionService := services.NewSubscriptionService(db)
	handler := NewPersonalSubscriptionAPI(subscriptionService)

	// Apply authentication middleware to all personal subscription routes
	protected := router.Group("/")
	protected.Use(middleware.RequireAuth())

	// Personal subscription CRUD routes
	protected.GET("/personal-subscriptions", handler.GetUserPersonalSubscriptions)
	protected.POST("/personal-subscriptions", handler.CreatePersonalSubscription)
	protected.GET("/personal-subscriptions/stats", handler.GetPersonalSubscriptionStats)
	protected.GET("/personal-subscriptions/:id", handler.GetPersonalSubscription)
	protected.PUT("/personal-subscriptions/:id", handler.UpdatePersonalSubscription)
	protected.DELETE("/personal-subscriptions/:id", handler.DeletePersonalSubscription)
}