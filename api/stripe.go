package api

import (
	"database/sql"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/nipunapamuditha/contextalarm/logging"
	"github.com/nipunapamuditha/contextalarm/middleware"
	"github.com/nipunapamuditha/contextalarm/stripe"
	"github.com/nipunapamuditha/contextalarm/utils"
)

type StripeHandler struct {
	DB            *sql.DB
	StripeService *stripe.StripeService
}

func NewStripeHandler(db *sql.DB, stripeService *stripe.StripeService) *StripeHandler {
	return &StripeHandler{
		DB:            db,
		StripeService: stripeService,
	}
}

// SetupStripeRoutes sets up all Stripe-related routes
func SetupStripeRoutes(router *gin.RouterGroup, db *sql.DB, stripeService *stripe.StripeService) {
	handler := NewStripeHandler(db, stripeService)

	// Payment routes (require authentication)
	stripeGroup := router.Group("/stripe")
	stripeGroup.Use(middleware.RequireAuth())
	{
		// Create checkout session for pro plan subscription
		stripeGroup.POST("/create-checkout-session", handler.CreateCheckoutSession)

		// Create payment intent for one-time payments
		stripeGroup.POST("/create-payment-intent", handler.CreatePaymentIntent)

		// Get subscription status
		stripeGroup.GET("/subscription-status", handler.GetSubscriptionStatus)

		// Cancel subscription
		stripeGroup.POST("/cancel-subscription", handler.CancelSubscription)

		// Resume subscription
		stripeGroup.POST("/resume-subscription", handler.ResumeSubscription)
	}

	// Public routes (no authentication required)
	{
		// Get pricing information - register on the main router group
		router.GET("/stripe/pricing", handler.GetPricing)
		logging.LogInfo("api", "Pricing route registered", map[string]interface{}{
			"route": "/v1/stripe/pricing",
		})
	}

	// Webhook route (no authentication required - Stripe handles security)
	router.POST("/stripe/webhook", handler.HandleWebhook)
}

// CreateCheckoutSession handles POST /api/v1/stripe/create-checkout-session
func (h *StripeHandler) CreateCheckoutSession(c *gin.Context) {
	userEmail, exists := c.Get("userEmail")
	if !exists {
		logging.LogError("api", "user_not_authenticated", fmt.Errorf("user not authenticated"), map[string]interface{}{
			"path":   c.Request.URL.Path,
			"method": c.Request.Method,
		})
		utils.JSONError(c, http.StatusUnauthorized, utils.ErrorCodeAuthenticationNeeded, "User not authenticated", nil, nil)
		return
	}

	logging.LogInfo("api", "CreateCheckoutSession handler called", map[string]interface{}{
		"user_email": userEmail.(string),
		"path":       c.Request.URL.Path,
		"method":     c.Request.Method,
	})

	var req stripe.CreateCheckoutSessionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		logging.LogError("api", "invalid_request_format", err, map[string]interface{}{
			"user_email": userEmail.(string),
			"path":       c.Request.URL.Path,
		})
		utils.JSONError(c, http.StatusBadRequest, utils.ErrorCodeBadRequest, "Invalid request format", err, nil)
		return
	}

	// Validate URLs
	if req.SuccessURL == "" || req.CancelURL == "" {
		logging.LogError("api", "missing_urls", fmt.Errorf("success or cancel URL missing"), map[string]interface{}{
			"user_email":  userEmail.(string),
			"success_url": req.SuccessURL,
			"cancel_url":  req.CancelURL,
		})
		utils.JSONError(c, http.StatusBadRequest, utils.ErrorCodeBadRequest, "Success and cancel URLs are required", nil, nil)
		return
	}

	logging.LogInfo("api", "Creating checkout session", map[string]interface{}{
		"user_email":  userEmail.(string),
		"success_url": req.SuccessURL,
		"cancel_url":  req.CancelURL,
	})

	response, err := h.StripeService.CreateCheckoutSession(c, userEmail.(string), req)
	if err != nil {
		logging.LogError("api", "create_checkout_session_failed", err, map[string]interface{}{
			"user_email": userEmail.(string),
			"path":       c.Request.URL.Path,
		})
		utils.JSONError(c, http.StatusInternalServerError, utils.ErrorCodeServerError, "Failed to create checkout session", err.Error(), nil)
		return
	}

	logging.LogInfo("api", "CreateCheckoutSession success", map[string]interface{}{
		"user_email": userEmail.(string),
		"session_id": response.SessionID,
	})

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    response,
	})
}

// CreatePaymentIntent handles POST /api/v1/stripe/create-payment-intent
func (h *StripeHandler) CreatePaymentIntent(c *gin.Context) {
	userEmail, exists := c.Get("userEmail")
	if !exists {
		utils.JSONError(c, http.StatusUnauthorized, utils.ErrorCodeAuthenticationNeeded, "User not authenticated", nil, nil)
		return
	}

	var req struct {
		Amount int64 `json:"amount" binding:"required,min=50"` // Minimum 50 cents
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.JSONError(c, http.StatusBadRequest, utils.ErrorCodeBadRequest, "Invalid request format", err, nil)
		return
	}

	response, err := h.StripeService.CreatePaymentIntent(c, userEmail.(string), req.Amount)
	if err != nil {
		utils.JSONError(c, http.StatusInternalServerError, utils.ErrorCodeServerError, "Failed to create payment intent", err, nil)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    response,
	})
}

// GetSubscriptionStatus handles GET /api/v1/stripe/subscription-status
func (h *StripeHandler) GetSubscriptionStatus(c *gin.Context) {
	userEmail, exists := c.Get("userEmail")
	if !exists {
		logging.LogError("api", "user_not_authenticated", fmt.Errorf("user not authenticated"), map[string]interface{}{
			"path":   c.Request.URL.Path,
			"method": c.Request.Method,
		})
		utils.JSONError(c, http.StatusUnauthorized, utils.ErrorCodeAuthenticationNeeded, "User not authenticated", nil, nil)
		return
	}

	logging.LogInfo("api", "GetSubscriptionStatus handler called", map[string]interface{}{
		"user_email": userEmail.(string),
		"path":       c.Request.URL.Path,
		"method":     c.Request.Method,
	})

	status, err := h.StripeService.GetSubscriptionStatus(userEmail.(string))
	if err != nil {
		logging.LogError("api", "get_subscription_status_failed", err, map[string]interface{}{
			"user_email": userEmail.(string),
			"path":       c.Request.URL.Path,
		})
		utils.JSONError(c, http.StatusInternalServerError, utils.ErrorCodeServerError, "Failed to get subscription status", err.Error(), nil)
		return
	}

	logging.LogInfo("api", "GetSubscriptionStatus success", map[string]interface{}{
		"user_email": userEmail.(string),
		"status":     status,
	})

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    status,
	})
}

// CancelSubscription handles POST /api/v1/stripe/cancel-subscription
func (h *StripeHandler) CancelSubscription(c *gin.Context) {
	userEmail, exists := c.Get("userEmail")
	if !exists {
		utils.JSONError(c, http.StatusUnauthorized, utils.ErrorCodeAuthenticationNeeded, "User not authenticated", nil, nil)
		return
	}

	status, err := h.StripeService.CancelSubscription(userEmail.(string))
	if err != nil {
		utils.JSONError(c, http.StatusInternalServerError, utils.ErrorCodeServerError, "Failed to cancel subscription", err, nil)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Subscription cancelled successfully. You will continue to have access until the end of your billing period.",
		"data":    status,
	})
}

// ResumeSubscription handles POST /api/v1/stripe/resume-subscription
func (h *StripeHandler) ResumeSubscription(c *gin.Context) {
	userEmail, exists := c.Get("userEmail")
	if !exists {
		utils.JSONError(c, http.StatusUnauthorized, utils.ErrorCodeAuthenticationNeeded, "User not authenticated", nil, nil)
		return
	}

	logging.LogInfo("api", "ResumeSubscription handler called", map[string]interface{}{
		"user_email": userEmail.(string),
		"path":       c.Request.URL.Path,
		"method":     c.Request.Method,
	})

	status, err := h.StripeService.ResumeSubscription(userEmail.(string))
	if err != nil {
		logging.LogError("api", "resume_subscription_failed", err, map[string]interface{}{
			"user_email": userEmail.(string),
			"path":       c.Request.URL.Path,
		})
		utils.JSONError(c, http.StatusInternalServerError, utils.ErrorCodeServerError, "Failed to resume subscription", err.Error(), nil)
		return
	}

	logging.LogInfo("api", "ResumeSubscription success", map[string]interface{}{
		"user_email": userEmail.(string),
	})

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Subscription resumed successfully. Billing will resume at the next period.",
		"data":    status,
	})
}

// HandleWebhook handles POST /api/v1/stripe/webhook
func (h *StripeHandler) HandleWebhook(c *gin.Context) {
	logging.LogInfo("api", "Stripe webhook received", map[string]interface{}{
		"path":       c.Request.URL.Path,
		"method":     c.Request.Method,
		"user_agent": c.Request.UserAgent(),
		"ip":         c.ClientIP(),
	})

	err := h.StripeService.HandleWebhook(c)
	if err != nil {
		logging.LogError("api", "webhook_processing_failed", err, map[string]interface{}{
			"path": c.Request.URL.Path,
			"ip":   c.ClientIP(),
		})
		// Log the error but return 200 to Stripe to prevent retries
		c.JSON(http.StatusOK, gin.H{"error": err.Error()})
		return
	}

	logging.LogInfo("api", "Stripe webhook processed successfully", map[string]interface{}{
		"path": c.Request.URL.Path,
	})

	c.JSON(http.StatusOK, gin.H{"received": true})
}

// GetPricing handles GET /api/v1/stripe/pricing
func (h *StripeHandler) GetPricing(c *gin.Context) {
	logging.LogInfo("api", "GetPricing handler called", map[string]interface{}{
		"path":   c.Request.URL.Path,
		"method": c.Request.Method,
		"url":    c.Request.URL.String(),
	})

	pricing, err := h.StripeService.GetPricing()
	if err != nil {
		logging.LogError("api", "get_pricing_failed", err, map[string]interface{}{
			"path": c.Request.URL.Path,
		})
		utils.JSONError(c, http.StatusInternalServerError, utils.ErrorCodeServerError, "Failed to get pricing information", err.Error(), nil)
		return
	}

	logging.LogInfo("api", "GetPricing success", map[string]interface{}{
		"path": c.Request.URL.Path,
	})

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    pricing,
	})
}
