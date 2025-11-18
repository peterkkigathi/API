package api

import (
	"database/sql"
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/nipunapamuditha/contextalarm/middleware"
	"github.com/nipunapamuditha/contextalarm/models"
	"github.com/nipunapamuditha/contextalarm/services"
	"github.com/nipunapamuditha/contextalarm/utils"
)

// SubscriptionHandler handles subscription management API endpoints
type SubscriptionHandler struct {
	subscriptionService *services.SubscriptionService
}

// NewSubscriptionHandler creates a new SubscriptionHandler instance
func NewSubscriptionHandler(db *sql.DB) *SubscriptionHandler {
	return &SubscriptionHandler{
		subscriptionService: services.NewSubscriptionService(db),
	}
}

// GetSubscriptions handles GET /api/subscriptions - Get all user's personal subscriptions
func (h *SubscriptionHandler) GetSubscriptions(c *gin.Context) {
	userEmail, exists := c.Get("userEmail")
	if !exists {
		utils.JSONError(c, http.StatusUnauthorized, utils.ErrorCodeAuthenticationNeeded, "User not authenticated", nil, nil)
		return
	}

	subscriptions, err := h.subscriptionService.GetUserPersonalSubscriptions(userEmail.(string))
	if err != nil {
		log.Printf("Error fetching user personal subscriptions: %v", err)
		utils.JSONError(c, http.StatusInternalServerError, utils.ErrorCodeServerError, "Failed to fetch subscriptions", err.Error(), nil)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"subscriptions": subscriptions,
		"count":         len(subscriptions),
	})
}

// GetSubscription handles GET /api/subscriptions/:id - Get specific personal subscription by ID
func (h *SubscriptionHandler) GetSubscription(c *gin.Context) {
	userEmail, exists := c.Get("userEmail")
	if !exists {
		utils.JSONError(c, http.StatusUnauthorized, utils.ErrorCodeAuthenticationNeeded, "User not authenticated", nil, nil)
		return
	}

	subscriptionIDStr := c.Param("id")
	if subscriptionIDStr == "" {
		utils.JSONError(c, http.StatusBadRequest, utils.ErrorCodeBadRequest, "Subscription ID is required", nil, nil)
		return
	}

	subscriptionID, err := strconv.Atoi(subscriptionIDStr)
	if err != nil {
		utils.JSONError(c, http.StatusBadRequest, utils.ErrorCodeBadRequest, "Invalid subscription ID", err.Error(), nil)
		return
	}

	subscription, err := h.subscriptionService.GetPersonalSubscriptionByID(userEmail.(string), subscriptionID)
	if err != nil {
		log.Printf("Error fetching personal subscription: %v", err)
		if strings.Contains(err.Error(), "not found") {
			utils.JSONError(c, http.StatusNotFound, utils.ErrorCodeNotFound, "Subscription not found", nil, nil)
		} else {
			utils.JSONError(c, http.StatusInternalServerError, utils.ErrorCodeServerError, "Failed to fetch subscription", err.Error(), nil)
		}
		return
	}

	c.JSON(http.StatusOK, subscription)
}

// CreateSubscription handles POST /api/subscriptions - Create new personal subscription
func (h *SubscriptionHandler) CreateSubscription(c *gin.Context) {
	userEmail, exists := c.Get("userEmail")
	if !exists {
		utils.JSONError(c, http.StatusUnauthorized, utils.ErrorCodeAuthenticationNeeded, "User not authenticated", nil, nil)
		return
	}

	var req models.CreateSubscriptionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.JSONError(c, http.StatusBadRequest, utils.ErrorCodeBadRequest, "Invalid request format", err.Error(), nil)
		return
	}

	subscription, err := h.subscriptionService.CreatePersonalSubscription(userEmail.(string), &req)
	if err != nil {
		log.Printf("Error creating personal subscription: %v", err)
		if strings.Contains(err.Error(), "validation failed") {
			utils.JSONError(c, http.StatusBadRequest, utils.ErrorCodeValidation, "Validation failed", err.Error(), nil)
		} else {
			utils.JSONError(c, http.StatusInternalServerError, utils.ErrorCodeServerError, "Failed to create subscription", err.Error(), nil)
		}
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message":      "Subscription created successfully",
		"subscription": subscription,
	})
}

// UpdateSubscription handles PUT /api/subscriptions/:id - Update personal subscription details
func (h *SubscriptionHandler) UpdateSubscription(c *gin.Context) {
	userEmail, exists := c.Get("userEmail")
	if !exists {
		utils.JSONError(c, http.StatusUnauthorized, utils.ErrorCodeAuthenticationNeeded, "User not authenticated", nil, nil)
		return
	}

	subscriptionIDStr := c.Param("id")
	if subscriptionIDStr == "" {
		utils.JSONError(c, http.StatusBadRequest, utils.ErrorCodeBadRequest, "Subscription ID is required", nil, nil)
		return
	}

	subscriptionID, err := strconv.Atoi(subscriptionIDStr)
	if err != nil {
		utils.JSONError(c, http.StatusBadRequest, utils.ErrorCodeBadRequest, "Invalid subscription ID", err.Error(), nil)
		return
	}

	var req models.UpdateSubscriptionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.JSONError(c, http.StatusBadRequest, utils.ErrorCodeBadRequest, "Invalid request format", err.Error(), nil)
		return
	}

	subscription, err := h.subscriptionService.UpdatePersonalSubscription(userEmail.(string), subscriptionID, &req)
	if err != nil {
		log.Printf("Error updating personal subscription: %v", err)
		if strings.Contains(err.Error(), "not found") {
			utils.JSONError(c, http.StatusNotFound, utils.ErrorCodeNotFound, "Subscription not found", nil, nil)
		} else if strings.Contains(err.Error(), "validation failed") {
			utils.JSONError(c, http.StatusBadRequest, utils.ErrorCodeValidation, "Validation failed", err.Error(), nil)
		} else {
			utils.JSONError(c, http.StatusInternalServerError, utils.ErrorCodeServerError, "Failed to update subscription", err.Error(), nil)
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":      "Subscription updated successfully",
		"subscription": subscription,
	})
}

// ToggleFeature handles PUT /api/subscriptions/:name/features/:feature - Toggle feature
func (h *SubscriptionHandler) ToggleFeature(c *gin.Context) {
	userEmail, exists := c.Get("userEmail")
	if !exists {
		utils.JSONError(c, http.StatusUnauthorized, utils.ErrorCodeAuthenticationNeeded, "User not authenticated", nil, nil)
		return
	}

	subscriptionName := c.Param("name")
	featureName := c.Param("feature")

	if subscriptionName == "" {
		utils.JSONError(c, http.StatusBadRequest, utils.ErrorCodeBadRequest, "Subscription name is required", nil, nil)
		return
	}

	if featureName == "" {
		utils.JSONError(c, http.StatusBadRequest, utils.ErrorCodeBadRequest, "Feature name is required", nil, nil)
		return
	}

	var req models.ToggleFeatureRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.JSONError(c, http.StatusBadRequest, utils.ErrorCodeBadRequest, "Invalid request format", err.Error(), nil)
		return
	}

	userID := h.getUserIDFromEmail(userEmail.(string))

	err := h.subscriptionService.ToggleFeature(userID, subscriptionName, featureName, req.IsEnabled)
	if err != nil {
		log.Printf("Error toggling feature: %v", err)
		if err.Error() == "subscription not found: "+subscriptionName {
			utils.JSONError(c, http.StatusNotFound, utils.ErrorCodeNotFound, "Subscription not found", nil, nil)
		} else if err.Error() == "invalid feature name: "+featureName+" for subscription: "+subscriptionName {
			utils.JSONError(c, http.StatusBadRequest, utils.ErrorCodeValidation, "Invalid feature name", 
				"Feature not available for this subscription type", 
				map[string]string{"feature_name": "Invalid feature for subscription"})
		} else {
			utils.JSONError(c, http.StatusInternalServerError, utils.ErrorCodeServerError, "Failed to toggle feature", err.Error(), nil)
		}
		return
	}

	// Fetch updated subscription to return current state
	subscription, err := h.subscriptionService.GetSubscription(userID, subscriptionName)
	if err != nil {
		log.Printf("Error fetching updated subscription: %v", err)
		// Still return success since the toggle was successful
		c.JSON(http.StatusOK, gin.H{
			"message":           "Feature toggled successfully",
			"subscription_name": subscriptionName,
			"feature_name":      featureName,
			"is_enabled":        req.IsEnabled,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":      "Feature toggled successfully",
		"subscription": subscription,
	})
}

// DeleteSubscription handles DELETE /api/subscriptions/:id - Delete personal subscription
func (h *SubscriptionHandler) DeleteSubscription(c *gin.Context) {
	userEmail, exists := c.Get("userEmail")
	if !exists {
		utils.JSONError(c, http.StatusUnauthorized, utils.ErrorCodeAuthenticationNeeded, "User not authenticated", nil, nil)
		return
	}

	subscriptionIDStr := c.Param("id")
	if subscriptionIDStr == "" {
		utils.JSONError(c, http.StatusBadRequest, utils.ErrorCodeBadRequest, "Subscription ID is required", nil, nil)
		return
	}

	subscriptionID, err := strconv.Atoi(subscriptionIDStr)
	if err != nil {
		utils.JSONError(c, http.StatusBadRequest, utils.ErrorCodeBadRequest, "Invalid subscription ID", err.Error(), nil)
		return
	}

	err = h.subscriptionService.DeletePersonalSubscription(userEmail.(string), subscriptionID)
	if err != nil {
		log.Printf("Error deleting personal subscription: %v", err)
		if strings.Contains(err.Error(), "not found") {
			utils.JSONError(c, http.StatusNotFound, utils.ErrorCodeNotFound, "Subscription not found", nil, nil)
		} else {
			utils.JSONError(c, http.StatusInternalServerError, utils.ErrorCodeServerError, "Failed to delete subscription", err.Error(), nil)
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":       "Subscription deleted successfully",
		"subscription_id": subscriptionID,
	})
}

// GetSubscriptionStats handles GET /api/subscriptions/stats - Get subscription statistics
func (h *SubscriptionHandler) GetSubscriptionStats(c *gin.Context) {
	userEmail, exists := c.Get("userEmail")
	if !exists {
		utils.JSONError(c, http.StatusUnauthorized, utils.ErrorCodeAuthenticationNeeded, "User not authenticated", nil, nil)
		return
	}

	stats, err := h.subscriptionService.GetPersonalSubscriptionStats(userEmail.(string))
	if err != nil {
		log.Printf("Error fetching subscription stats: %v", err)
		utils.JSONError(c, http.StatusInternalServerError, utils.ErrorCodeServerError, "Failed to fetch subscription statistics", err.Error(), nil)
		return
	}

	c.JSON(http.StatusOK, stats)
}

// GetAvailableSubscriptionTypes handles GET /api/subscriptions/types - Get available subscription types
func (h *SubscriptionHandler) GetAvailableSubscriptionTypes(c *gin.Context) {
	types := h.subscriptionService.GetAvailableSubscriptionTypes()
	
	// Build response with types and their default features
	response := make(map[string]interface{})
	for _, subscriptionType := range types {
		features := h.subscriptionService.GetDefaultFeaturesForSubscription(subscriptionType)
		response[subscriptionType] = gin.H{
			"features": features,
			"count":    len(features),
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"subscription_types": response,
		"available_types":    types,
	})
}

// getUserIDFromEmail converts email to user ID
// In a real implementation, this would query the users table to get the actual user ID
// For now, we'll use a simple hash function to generate a consistent ID from email
func (h *SubscriptionHandler) getUserIDFromEmail(email string) int {
	// Simple hash function for demo purposes
	// In production, you should query the users table: SELECT id FROM users WHERE email = ?
	hash := 0
	for _, char := range email {
		hash = hash*31 + int(char)
	}
	// Ensure positive number
	if hash < 0 {
		hash = -hash
	}
	// Ensure it's not 0
	if hash == 0 {
		hash = 1
	}
	return hash
}

// SetupSubscriptionRoutes sets up all subscription management related routes
func SetupSubscriptionRoutes(router *gin.RouterGroup, db *sql.DB) {
	handler := NewSubscriptionHandler(db)

	// Apply authentication middleware to all subscription routes
	protected := router.Group("/")
	protected.Use(middleware.RequireAuth())

	// Personal subscription CRUD routes
	protected.GET("/subscriptions", handler.GetSubscriptions)
	protected.POST("/subscriptions", handler.CreateSubscription)
	
	// Special endpoints (must come before parameterized routes)
	protected.GET("/subscriptions/stats", handler.GetSubscriptionStats)
	protected.GET("/subscriptions/types", handler.GetAvailableSubscriptionTypes)
	
	// Parameterized routes
	protected.GET("/subscriptions/:id", handler.GetSubscription)
	protected.PUT("/subscriptions/:id", handler.UpdateSubscription)
	protected.DELETE("/subscriptions/:id", handler.DeleteSubscription)

	// Legacy feature toggle route - moved to avoid conflict with :id routes
	protected.PUT("/subscription-features/:name/:feature", handler.ToggleFeature)
}