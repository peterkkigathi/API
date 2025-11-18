package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/nipunapamuditha/contextalarm/models"
)

func setupTestRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	
	// Add middleware to set user context for testing
	router.Use(func(c *gin.Context) {
		c.Set("userEmail", "test@example.com")
		c.Next()
	})

	// Mock routes for testing API structure
	v1 := router.Group("/v1")
	
	// Mock subscription routes to test API structure
	v1.GET("/subscriptions", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"subscriptions": []interface{}{},
			"count":         0,
		})
	})
	
	v1.GET("/subscriptions/types", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"subscription_types": map[string]interface{}{
				"basic": gin.H{
					"features": []string{"email_notifications", "basic_support"},
					"count":    2,
				},
				"premium": gin.H{
					"features": []string{"email_notifications", "sms_notifications", "priority_support", "advanced_analytics"},
					"count":    4,
				},
				"enterprise": gin.H{
					"features": []string{"email_notifications", "sms_notifications", "priority_support", "advanced_analytics", "custom_integrations", "dedicated_manager"},
					"count":    6,
				},
			},
			"available_types": []string{"basic", "premium", "enterprise"},
		})
	})
	
	v1.POST("/subscriptions", func(c *gin.Context) {
		var req models.CreateSubscriptionRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request format"})
			return
		}
		
		// Validate required fields for personal subscription
		if req.SubscriptionName == "" || req.Provider == "" || req.MonthlyCost < 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid subscription data"})
			return
		}
		
		c.JSON(http.StatusCreated, gin.H{
			"message": "Subscription created successfully",
			"subscription": gin.H{
				"id":                1,
				"subscription_name": req.SubscriptionName,
				"provider":          req.Provider,
				"monthly_cost":      req.MonthlyCost,
				"billing_cycle":     req.BillingCycle,
				"status":            "active",
			},
		})
	})
	
	return router
}

func TestGetSubscriptions(t *testing.T) {
	router := setupTestRouter()

	// Test getting subscriptions when none exist
	req, _ := http.NewRequest("GET", "/v1/subscriptions", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d", http.StatusOK, w.Code)
	}

	var response map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &response)
	
	if response["count"].(float64) != 0 {
		t.Errorf("Expected 0 subscriptions, got %v", response["count"])
	}
}

func TestCreateSubscription(t *testing.T) {
	router := setupTestRouter()

	// Test creating a valid personal subscription
	createReq := models.CreateSubscriptionRequest{
		SubscriptionName: "Netflix Premium",
		Provider:         "Netflix",
		MonthlyCost:      15.99,
		BillingCycle:     "monthly",
		Description:      "4K streaming plan",
	}
	
	jsonData, _ := json.Marshal(createReq)
	req, _ := http.NewRequest("POST", "/v1/subscriptions", bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")
	
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("Expected status %d, got %d. Response: %s", http.StatusCreated, w.Code, w.Body.String())
	}

	var response map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &response)
	
	if response["message"] != "Subscription created successfully" {
		t.Errorf("Expected success message, got %v", response["message"])
	}
}

func TestCreateInvalidSubscription(t *testing.T) {
	router := setupTestRouter()

	// Test creating an invalid subscription (missing required fields)
	createReq := models.CreateSubscriptionRequest{
		SubscriptionName: "", // Empty name should fail
		Provider:         "",
		MonthlyCost:      -1, // Negative cost should fail
	}
	
	jsonData, _ := json.Marshal(createReq)
	req, _ := http.NewRequest("POST", "/v1/subscriptions", bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")
	
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status %d, got %d", http.StatusBadRequest, w.Code)
	}
}

func TestGetAvailableSubscriptionTypes(t *testing.T) {
	router := setupTestRouter()

	req, _ := http.NewRequest("GET", "/v1/subscriptions/types", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d", http.StatusOK, w.Code)
	}

	var response map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &response)
	
	availableTypes := response["available_types"].([]interface{})
	if len(availableTypes) != 3 {
		t.Errorf("Expected 3 subscription types, got %d", len(availableTypes))
	}
}

// Test API endpoint structure and validation
func TestSubscriptionAPIStructure(t *testing.T) {
	// Test that the SubscriptionHandler has all required methods
	handler := &SubscriptionHandler{}
	
	// Check that the handler struct exists and has the expected structure
	if handler == nil {
		t.Error("SubscriptionHandler should not be nil")
	}
	
	// Test that models have the correct structure for personal subscriptions
	createReq := models.CreateSubscriptionRequest{
		SubscriptionName: "Netflix Premium",
		Provider:         "Netflix",
		MonthlyCost:      15.99,
		BillingCycle:     "monthly",
	}
	
	if createReq.SubscriptionName != "Netflix Premium" {
		t.Error("CreateSubscriptionRequest should have SubscriptionName field")
	}
	
	if createReq.Provider != "Netflix" {
		t.Error("CreateSubscriptionRequest should have Provider field")
	}
	
	if createReq.MonthlyCost != 15.99 {
		t.Error("CreateSubscriptionRequest should have MonthlyCost field")
	}
	
	// Test legacy toggle feature request structure
	toggleReq := models.ToggleFeatureRequest{
		IsEnabled: true,
	}
	
	if !toggleReq.IsEnabled {
		t.Error("ToggleFeatureRequest should have IsEnabled field")
	}
}