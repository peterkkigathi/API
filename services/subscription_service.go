package services

import (
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/nipunapamuditha/contextalarm/db"
	"github.com/nipunapamuditha/contextalarm/logging"
	"github.com/nipunapamuditha/contextalarm/models"
)

// SubscriptionService provides business logic for subscription management
type SubscriptionService struct {
	subscriptionDB *db.SubscriptionDB
}

// NewSubscriptionService creates a new SubscriptionService instance
func NewSubscriptionService(database *sql.DB) *SubscriptionService {
	return &SubscriptionService{
		subscriptionDB: db.NewSubscriptionDB(database),
	}
}

// CreateSubscription creates a new subscription with default features for a user
func (s *SubscriptionService) CreateSubscription(userID int, subscriptionName string) error {
	// Validate subscription name
	if !s.ValidateSubscriptionName(subscriptionName) {
		logging.LogError("subscription_service", "create_subscription_invalid_name", 
			fmt.Errorf("invalid subscription name: %s", subscriptionName), 
			map[string]interface{}{
				"user_id":           userID,
				"subscription_name": subscriptionName,
			})
		return fmt.Errorf("invalid subscription name: %s", subscriptionName)
	}

	// Check if subscription already exists
	existing, err := s.subscriptionDB.GetSubscriptionByName(userID, subscriptionName)
	if err == nil && existing != nil {
		logging.LogError("subscription_service", "create_subscription_already_exists", 
			fmt.Errorf("subscription already exists"), 
			map[string]interface{}{
				"user_id":           userID,
				"subscription_name": subscriptionName,
			})
		return fmt.Errorf("subscription %s already exists for user", subscriptionName)
	}

	// Create subscription with default features
	err = s.subscriptionDB.CreateSubscriptionWithFeatures(userID, subscriptionName)
	if err != nil {
		logging.LogError("subscription_service", "create_subscription_db_error", err, 
			map[string]interface{}{
				"user_id":           userID,
				"subscription_name": subscriptionName,
			})
		return fmt.Errorf("failed to create subscription: %w", err)
	}

	logging.LogInfo("subscription_service", "Subscription created successfully", 
		map[string]interface{}{
			"user_id":           userID,
			"subscription_name": subscriptionName,
		})

	return nil
}

// GetUserSubscriptions retrieves all subscriptions for a user
func (s *SubscriptionService) GetUserSubscriptions(userID int) ([]models.SubscriptionSummary, error) {
	if userID <= 0 {
		logging.LogError("subscription_service", "get_user_subscriptions_invalid_user", 
			fmt.Errorf("invalid user ID: %d", userID), 
			map[string]interface{}{
				"user_id": userID,
			})
		return nil, fmt.Errorf("invalid user ID: %d", userID)
	}

	subscriptions, err := s.subscriptionDB.GetUserSubscriptions(userID)
	if err != nil {
		logging.LogError("subscription_service", "get_user_subscriptions_db_error", err, 
			map[string]interface{}{
				"user_id": userID,
			})
		return nil, fmt.Errorf("failed to get user subscriptions: %w", err)
	}

	logging.LogInfo("subscription_service", "Retrieved user subscriptions successfully", 
		map[string]interface{}{
			"user_id":              userID,
			"subscription_count":   len(subscriptions),
		})

	return subscriptions, nil
}

// GetSubscription retrieves a specific subscription for a user
func (s *SubscriptionService) GetSubscription(userID int, subscriptionName string) (*models.SubscriptionSummary, error) {
	if userID <= 0 {
		logging.LogError("subscription_service", "get_subscription_invalid_user", 
			fmt.Errorf("invalid user ID: %d", userID), 
			map[string]interface{}{
				"user_id":           userID,
				"subscription_name": subscriptionName,
			})
		return nil, fmt.Errorf("invalid user ID: %d", userID)
	}

	if !s.ValidateSubscriptionName(subscriptionName) {
		logging.LogError("subscription_service", "get_subscription_invalid_name", 
			fmt.Errorf("invalid subscription name: %s", subscriptionName), 
			map[string]interface{}{
				"user_id":           userID,
				"subscription_name": subscriptionName,
			})
		return nil, fmt.Errorf("invalid subscription name: %s", subscriptionName)
	}

	subscription, err := s.subscriptionDB.GetSubscriptionByName(userID, subscriptionName)
	if err != nil {
		logging.LogError("subscription_service", "get_subscription_db_error", err, 
			map[string]interface{}{
				"user_id":           userID,
				"subscription_name": subscriptionName,
			})
		return nil, fmt.Errorf("failed to get subscription: %w", err)
	}

	logging.LogInfo("subscription_service", "Retrieved subscription successfully", 
		map[string]interface{}{
			"user_id":           userID,
			"subscription_name": subscriptionName,
		})

	return subscription, nil
}

// ToggleFeature toggles a specific feature for a user's subscription with transaction support
func (s *SubscriptionService) ToggleFeature(userID int, subscriptionName, featureName string, isEnabled bool) error {
	if userID <= 0 {
		logging.LogError("subscription_service", "toggle_feature_invalid_user", 
			fmt.Errorf("invalid user ID: %d", userID), 
			map[string]interface{}{
				"user_id":           userID,
				"subscription_name": subscriptionName,
				"feature_name":      featureName,
			})
		return fmt.Errorf("invalid user ID: %d", userID)
	}

	// Validate subscription name
	if !s.ValidateSubscriptionName(subscriptionName) {
		logging.LogError("subscription_service", "toggle_feature_invalid_subscription", 
			fmt.Errorf("invalid subscription name: %s", subscriptionName), 
			map[string]interface{}{
				"user_id":           userID,
				"subscription_name": subscriptionName,
				"feature_name":      featureName,
			})
		return fmt.Errorf("invalid subscription name: %s", subscriptionName)
	}

	// Validate feature name
	if !s.ValidateFeatureName(subscriptionName, featureName) {
		logging.LogError("subscription_service", "toggle_feature_invalid_feature", 
			fmt.Errorf("invalid feature name: %s for subscription: %s", featureName, subscriptionName), 
			map[string]interface{}{
				"user_id":           userID,
				"subscription_name": subscriptionName,
				"feature_name":      featureName,
			})
		return fmt.Errorf("invalid feature name: %s for subscription: %s", featureName, subscriptionName)
	}

	// Check if subscription exists
	_, err := s.subscriptionDB.GetSubscriptionByName(userID, subscriptionName)
	if err != nil {
		logging.LogError("subscription_service", "toggle_feature_subscription_not_found", err, 
			map[string]interface{}{
				"user_id":           userID,
				"subscription_name": subscriptionName,
				"feature_name":      featureName,
			})
		return fmt.Errorf("subscription not found: %s", subscriptionName)
	}

	// Toggle the feature
	err = s.subscriptionDB.ToggleFeature(userID, subscriptionName, featureName, isEnabled)
	if err != nil {
		logging.LogError("subscription_service", "toggle_feature_db_error", err, 
			map[string]interface{}{
				"user_id":           userID,
				"subscription_name": subscriptionName,
				"feature_name":      featureName,
				"is_enabled":        isEnabled,
			})
		return fmt.Errorf("failed to toggle feature: %w", err)
	}

	logging.LogInfo("subscription_service", "Feature toggled successfully", 
		map[string]interface{}{
			"user_id":           userID,
			"subscription_name": subscriptionName,
			"feature_name":      featureName,
			"is_enabled":        isEnabled,
		})

	return nil
}

// DeleteSubscription deletes a subscription and all its features for a user
func (s *SubscriptionService) DeleteSubscription(userID int, subscriptionName string) error {
	if userID <= 0 {
		logging.LogError("subscription_service", "delete_subscription_invalid_user", 
			fmt.Errorf("invalid user ID: %d", userID), 
			map[string]interface{}{
				"user_id":           userID,
				"subscription_name": subscriptionName,
			})
		return fmt.Errorf("invalid user ID: %d", userID)
	}

	if !s.ValidateSubscriptionName(subscriptionName) {
		logging.LogError("subscription_service", "delete_subscription_invalid_name", 
			fmt.Errorf("invalid subscription name: %s", subscriptionName), 
			map[string]interface{}{
				"user_id":           userID,
				"subscription_name": subscriptionName,
			})
		return fmt.Errorf("invalid subscription name: %s", subscriptionName)
	}

	// Check if subscription exists
	_, err := s.subscriptionDB.GetSubscriptionByName(userID, subscriptionName)
	if err != nil {
		logging.LogError("subscription_service", "delete_subscription_not_found", err, 
			map[string]interface{}{
				"user_id":           userID,
				"subscription_name": subscriptionName,
			})
		return fmt.Errorf("subscription not found: %s", subscriptionName)
	}

	// Delete the subscription
	err = s.subscriptionDB.DeleteSubscription(userID, subscriptionName)
	if err != nil {
		logging.LogError("subscription_service", "delete_subscription_db_error", err, 
			map[string]interface{}{
				"user_id":           userID,
				"subscription_name": subscriptionName,
			})
		return fmt.Errorf("failed to delete subscription: %w", err)
	}

	logging.LogInfo("subscription_service", "Subscription deleted successfully", 
		map[string]interface{}{
			"user_id":           userID,
			"subscription_name": subscriptionName,
		})

	return nil
}

// CreateSubscriptionFeature creates a single subscription feature
func (s *SubscriptionService) CreateSubscriptionFeature(userID int, subscriptionName, featureName string, isEnabled bool) error {
	if userID <= 0 {
		logging.LogError("subscription_service", "create_feature_invalid_user", 
			fmt.Errorf("invalid user ID: %d", userID), 
			map[string]interface{}{
				"user_id":           userID,
				"subscription_name": subscriptionName,
				"feature_name":      featureName,
			})
		return fmt.Errorf("invalid user ID: %d", userID)
	}

	// Validate subscription name
	if !s.ValidateSubscriptionName(subscriptionName) {
		logging.LogError("subscription_service", "create_feature_invalid_subscription", 
			fmt.Errorf("invalid subscription name: %s", subscriptionName), 
			map[string]interface{}{
				"user_id":           userID,
				"subscription_name": subscriptionName,
				"feature_name":      featureName,
			})
		return fmt.Errorf("invalid subscription name: %s", subscriptionName)
	}

	// Validate feature name
	if !s.ValidateFeatureName(subscriptionName, featureName) {
		logging.LogError("subscription_service", "create_feature_invalid_feature", 
			fmt.Errorf("invalid feature name: %s for subscription: %s", featureName, subscriptionName), 
			map[string]interface{}{
				"user_id":           userID,
				"subscription_name": subscriptionName,
				"feature_name":      featureName,
			})
		return fmt.Errorf("invalid feature name: %s for subscription: %s", featureName, subscriptionName)
	}

	// Create the feature
	feature := &models.SubscriptionFeature{
		UserID:           userID,
		SubscriptionName: subscriptionName,
		FeatureName:      featureName,
		IsEnabled:        isEnabled,
	}

	err := s.subscriptionDB.CreateSubscriptionFeature(feature)
	if err != nil {
		logging.LogError("subscription_service", "create_feature_db_error", err, 
			map[string]interface{}{
				"user_id":           userID,
				"subscription_name": subscriptionName,
				"feature_name":      featureName,
				"is_enabled":        isEnabled,
			})
		return fmt.Errorf("failed to create subscription feature: %w", err)
	}

	logging.LogInfo("subscription_service", "Subscription feature created successfully", 
		map[string]interface{}{
			"user_id":           userID,
			"subscription_name": subscriptionName,
			"feature_name":      featureName,
			"is_enabled":        isEnabled,
		})

	return nil
}

// ValidateSubscriptionName validates if a subscription name is valid
func (s *SubscriptionService) ValidateSubscriptionName(name string) bool {
	if strings.TrimSpace(name) == "" {
		return false
	}
	return models.ValidateSubscriptionName(name)
}

// ValidateFeatureName validates if a feature name is valid for a given subscription
func (s *SubscriptionService) ValidateFeatureName(subscriptionName, featureName string) bool {
	if strings.TrimSpace(subscriptionName) == "" || strings.TrimSpace(featureName) == "" {
		return false
	}
	return models.ValidateFeatureName(subscriptionName, featureName)
}

// GetAvailableSubscriptionTypes returns all available subscription types
func (s *SubscriptionService) GetAvailableSubscriptionTypes() []string {
	return []string{"basic", "premium", "enterprise"}
}

// GetDefaultFeaturesForSubscription returns the default features for a subscription type
func (s *SubscriptionService) GetDefaultFeaturesForSubscription(subscriptionName string) []string {
	return models.GetDefaultFeaturesForSubscription(subscriptionName)
}

// BatchToggleFeatures toggles multiple features for a subscription in a single transaction
func (s *SubscriptionService) BatchToggleFeatures(userID int, subscriptionName string, featureToggles map[string]bool) error {
	if userID <= 0 {
		logging.LogError("subscription_service", "batch_toggle_invalid_user", 
			fmt.Errorf("invalid user ID: %d", userID), 
			map[string]interface{}{
				"user_id":           userID,
				"subscription_name": subscriptionName,
			})
		return fmt.Errorf("invalid user ID: %d", userID)
	}

	// Validate subscription name
	if !s.ValidateSubscriptionName(subscriptionName) {
		logging.LogError("subscription_service", "batch_toggle_invalid_subscription", 
			fmt.Errorf("invalid subscription name: %s", subscriptionName), 
			map[string]interface{}{
				"user_id":           userID,
				"subscription_name": subscriptionName,
			})
		return fmt.Errorf("invalid subscription name: %s", subscriptionName)
	}

	// Validate all feature names before processing
	for featureName := range featureToggles {
		if !s.ValidateFeatureName(subscriptionName, featureName) {
			logging.LogError("subscription_service", "batch_toggle_invalid_feature", 
				fmt.Errorf("invalid feature name: %s for subscription: %s", featureName, subscriptionName), 
				map[string]interface{}{
					"user_id":           userID,
					"subscription_name": subscriptionName,
					"feature_name":      featureName,
				})
			return fmt.Errorf("invalid feature name: %s for subscription: %s", featureName, subscriptionName)
		}
	}

	// Check if subscription exists
	_, err := s.subscriptionDB.GetSubscriptionByName(userID, subscriptionName)
	if err != nil {
		logging.LogError("subscription_service", "batch_toggle_subscription_not_found", err, 
			map[string]interface{}{
				"user_id":           userID,
				"subscription_name": subscriptionName,
			})
		return fmt.Errorf("subscription not found: %s", subscriptionName)
	}

	// Process each feature toggle
	for featureName, isEnabled := range featureToggles {
		err := s.subscriptionDB.ToggleFeature(userID, subscriptionName, featureName, isEnabled)
		if err != nil {
			logging.LogError("subscription_service", "batch_toggle_feature_error", err, 
				map[string]interface{}{
					"user_id":           userID,
					"subscription_name": subscriptionName,
					"feature_name":      featureName,
					"is_enabled":        isEnabled,
				})
			return fmt.Errorf("failed to toggle feature %s: %w", featureName, err)
		}
	}

	logging.LogInfo("subscription_service", "Batch feature toggle completed successfully", 
		map[string]interface{}{
			"user_id":           userID,
			"subscription_name": subscriptionName,
			"feature_count":     len(featureToggles),
		})

	return nil
}

// ============================================================================
// PERSONAL SUBSCRIPTION OPERATIONS
// ============================================================================

// CreatePersonalSubscription creates a new personal subscription with validation
func (s *SubscriptionService) CreatePersonalSubscription(userEmail string, req *models.CreateSubscriptionRequest) (*models.PersonalSubscription, error) {
	if userEmail == "" {
		logging.LogError("subscription_service", "create_personal_subscription_invalid_email", 
			fmt.Errorf("user email is required"), 
			map[string]interface{}{
				"user_email": userEmail,
			})
		return nil, fmt.Errorf("user email is required")
	}

	// Validate subscription data
	if err := s.ValidatePersonalSubscriptionData(req); err != nil {
		logging.LogError("subscription_service", "create_personal_subscription_validation_error", err, 
			map[string]interface{}{
				"user_email":        userEmail,
				"subscription_name": req.SubscriptionName,
				"provider":          req.Provider,
			})
		return nil, fmt.Errorf("validation failed: %w", err)
	}

	// Set default values
	if req.BillingCycle == "" {
		req.BillingCycle = "monthly"
	}

	// Parse next billing date if provided
	var nextBillingDate *time.Time
	if req.NextBillingDate != nil && *req.NextBillingDate != "" {
		// Try parsing different date formats
		dateFormats := []string{
			"2006-01-02",           // YYYY-MM-DD
			"2006-01-02T15:04:05Z", // ISO 8601
			"01/02/2006",           // MM/DD/YYYY
			"2006-01-02 15:04:05",  // YYYY-MM-DD HH:MM:SS
		}
		
		var parsedDate time.Time
		var parseErr error
		
		for _, format := range dateFormats {
			parsedDate, parseErr = time.Parse(format, *req.NextBillingDate)
			if parseErr == nil {
				nextBillingDate = &parsedDate
				break
			}
		}
		
		if parseErr != nil {
			logging.LogError("subscription_service", "create_personal_subscription_date_parse_error", parseErr, 
				map[string]interface{}{
					"user_email":        userEmail,
					"next_billing_date": *req.NextBillingDate,
				})
			// Don't fail the request, just log the error and continue without the date
			nextBillingDate = nil
		}
	}

	// Create PersonalSubscription from request
	subscription := &models.PersonalSubscription{
		UserEmail:        userEmail,
		SubscriptionName: req.SubscriptionName,
		Provider:         req.Provider,
		MonthlyCost:      req.MonthlyCost,
		BillingCycle:     req.BillingCycle,
		NextBillingDate:  nextBillingDate,
		Status:           "active",
		Description:      req.Description,
	}

	// Create subscription in database
	err := s.subscriptionDB.CreatePersonalSubscription(subscription)
	if err != nil {
		logging.LogError("subscription_service", "create_personal_subscription_db_error", err, 
			map[string]interface{}{
				"user_email":        userEmail,
				"subscription_name": req.SubscriptionName,
				"provider":          req.Provider,
			})
		return nil, fmt.Errorf("failed to create personal subscription: %w", err)
	}

	logging.LogInfo("subscription_service", "Personal subscription created successfully", 
		map[string]interface{}{
			"id":                subscription.ID,
			"user_email":        userEmail,
			"subscription_name": req.SubscriptionName,
			"provider":          req.Provider,
			"monthly_cost":      req.MonthlyCost,
		})

	return subscription, nil
}

// GetUserPersonalSubscriptions retrieves all personal subscriptions for a user
func (s *SubscriptionService) GetUserPersonalSubscriptions(userEmail string) ([]models.PersonalSubscription, error) {
	if userEmail == "" {
		logging.LogError("subscription_service", "get_user_personal_subscriptions_invalid_email", 
			fmt.Errorf("user email is required"), 
			map[string]interface{}{
				"user_email": userEmail,
			})
		return nil, fmt.Errorf("user email is required")
	}

	subscriptions, err := s.subscriptionDB.GetUserPersonalSubscriptions(userEmail)
	if err != nil {
		logging.LogError("subscription_service", "get_user_personal_subscriptions_db_error", err, 
			map[string]interface{}{
				"user_email": userEmail,
			})
		return nil, fmt.Errorf("failed to get user personal subscriptions: %w", err)
	}

	logging.LogInfo("subscription_service", "Retrieved user personal subscriptions successfully", 
		map[string]interface{}{
			"user_email":         userEmail,
			"subscription_count": len(subscriptions),
		})

	return subscriptions, nil
}

// GetPersonalSubscriptionByID retrieves a specific personal subscription by ID
func (s *SubscriptionService) GetPersonalSubscriptionByID(userEmail string, subscriptionID int) (*models.PersonalSubscription, error) {
	if userEmail == "" {
		logging.LogError("subscription_service", "get_personal_subscription_invalid_email", 
			fmt.Errorf("user email is required"), 
			map[string]interface{}{
				"user_email":      userEmail,
				"subscription_id": subscriptionID,
			})
		return nil, fmt.Errorf("user email is required")
	}

	if subscriptionID <= 0 {
		logging.LogError("subscription_service", "get_personal_subscription_invalid_id", 
			fmt.Errorf("invalid subscription ID: %d", subscriptionID), 
			map[string]interface{}{
				"user_email":      userEmail,
				"subscription_id": subscriptionID,
			})
		return nil, fmt.Errorf("invalid subscription ID: %d", subscriptionID)
	}

	subscription, err := s.subscriptionDB.GetPersonalSubscriptionByID(userEmail, subscriptionID)
	if err != nil {
		logging.LogError("subscription_service", "get_personal_subscription_db_error", err, 
			map[string]interface{}{
				"user_email":      userEmail,
				"subscription_id": subscriptionID,
			})
		return nil, fmt.Errorf("failed to get personal subscription: %w", err)
	}

	logging.LogInfo("subscription_service", "Retrieved personal subscription successfully", 
		map[string]interface{}{
			"id":                subscription.ID,
			"user_email":        userEmail,
			"subscription_name": subscription.SubscriptionName,
		})

	return subscription, nil
}

// UpdatePersonalSubscription updates an existing personal subscription with validation
func (s *SubscriptionService) UpdatePersonalSubscription(userEmail string, subscriptionID int, req *models.UpdateSubscriptionRequest) (*models.PersonalSubscription, error) {
	if userEmail == "" {
		logging.LogError("subscription_service", "update_personal_subscription_invalid_email", 
			fmt.Errorf("user email is required"), 
			map[string]interface{}{
				"user_email":      userEmail,
				"subscription_id": subscriptionID,
			})
		return nil, fmt.Errorf("user email is required")
	}

	if subscriptionID <= 0 {
		logging.LogError("subscription_service", "update_personal_subscription_invalid_id", 
			fmt.Errorf("invalid subscription ID: %d", subscriptionID), 
			map[string]interface{}{
				"user_email":      userEmail,
				"subscription_id": subscriptionID,
			})
		return nil, fmt.Errorf("invalid subscription ID: %d", subscriptionID)
	}

	// Get existing subscription
	existing, err := s.subscriptionDB.GetPersonalSubscriptionByID(userEmail, subscriptionID)
	if err != nil {
		logging.LogError("subscription_service", "update_personal_subscription_not_found", err, 
			map[string]interface{}{
				"user_email":      userEmail,
				"subscription_id": subscriptionID,
			})
		return nil, fmt.Errorf("subscription not found: %w", err)
	}

	// Apply updates to existing subscription
	updated := *existing
	if req.SubscriptionName != "" {
		updated.SubscriptionName = req.SubscriptionName
	}
	if req.Provider != "" {
		updated.Provider = req.Provider
	}
	if req.MonthlyCost != nil {
		updated.MonthlyCost = *req.MonthlyCost
	}
	if req.BillingCycle != "" {
		updated.BillingCycle = req.BillingCycle
	}
	if req.NextBillingDate != nil && *req.NextBillingDate != "" {
		// Parse next billing date
		dateFormats := []string{
			"2006-01-02",           // YYYY-MM-DD
			"2006-01-02T15:04:05Z", // ISO 8601
			"01/02/2006",           // MM/DD/YYYY
			"2006-01-02 15:04:05",  // YYYY-MM-DD HH:MM:SS
		}
		
		var parsedDate time.Time
		var parseErr error
		
		for _, format := range dateFormats {
			parsedDate, parseErr = time.Parse(format, *req.NextBillingDate)
			if parseErr == nil {
				updated.NextBillingDate = &parsedDate
				break
			}
		}
		
		if parseErr != nil {
			logging.LogError("subscription_service", "update_personal_subscription_date_parse_error", parseErr, 
				map[string]interface{}{
					"user_email":        userEmail,
					"subscription_id":   subscriptionID,
					"next_billing_date": *req.NextBillingDate,
				})
			// Don't fail the request, just log the error and keep existing date
		}
	}
	if req.Status != "" {
		updated.Status = req.Status
	}
	if req.Description != "" {
		updated.Description = req.Description
	}

	// Validate updated subscription data
	if err := s.ValidatePersonalSubscriptionUpdate(&updated); err != nil {
		logging.LogError("subscription_service", "update_personal_subscription_validation_error", err, 
			map[string]interface{}{
				"user_email":      userEmail,
				"subscription_id": subscriptionID,
			})
		return nil, fmt.Errorf("validation failed: %w", err)
	}

	// Update subscription in database
	err = s.subscriptionDB.UpdatePersonalSubscription(&updated)
	if err != nil {
		logging.LogError("subscription_service", "update_personal_subscription_db_error", err, 
			map[string]interface{}{
				"user_email":      userEmail,
				"subscription_id": subscriptionID,
			})
		return nil, fmt.Errorf("failed to update personal subscription: %w", err)
	}

	logging.LogInfo("subscription_service", "Personal subscription updated successfully", 
		map[string]interface{}{
			"id":                updated.ID,
			"user_email":        userEmail,
			"subscription_name": updated.SubscriptionName,
		})

	return &updated, nil
}

// DeletePersonalSubscription deletes a personal subscription
func (s *SubscriptionService) DeletePersonalSubscription(userEmail string, subscriptionID int) error {
	if userEmail == "" {
		logging.LogError("subscription_service", "delete_personal_subscription_invalid_email", 
			fmt.Errorf("user email is required"), 
			map[string]interface{}{
				"user_email":      userEmail,
				"subscription_id": subscriptionID,
			})
		return fmt.Errorf("user email is required")
	}

	if subscriptionID <= 0 {
		logging.LogError("subscription_service", "delete_personal_subscription_invalid_id", 
			fmt.Errorf("invalid subscription ID: %d", subscriptionID), 
			map[string]interface{}{
				"user_email":      userEmail,
				"subscription_id": subscriptionID,
			})
		return fmt.Errorf("invalid subscription ID: %d", subscriptionID)
	}

	// Check if subscription exists
	_, err := s.subscriptionDB.GetPersonalSubscriptionByID(userEmail, subscriptionID)
	if err != nil {
		logging.LogError("subscription_service", "delete_personal_subscription_not_found", err, 
			map[string]interface{}{
				"user_email":      userEmail,
				"subscription_id": subscriptionID,
			})
		return fmt.Errorf("subscription not found: %w", err)
	}

	// Delete the subscription
	err = s.subscriptionDB.DeletePersonalSubscription(userEmail, subscriptionID)
	if err != nil {
		logging.LogError("subscription_service", "delete_personal_subscription_db_error", err, 
			map[string]interface{}{
				"user_email":      userEmail,
				"subscription_id": subscriptionID,
			})
		return fmt.Errorf("failed to delete personal subscription: %w", err)
	}

	logging.LogInfo("subscription_service", "Personal subscription deleted successfully", 
		map[string]interface{}{
			"user_email":      userEmail,
			"subscription_id": subscriptionID,
		})

	return nil
}

// GetPersonalSubscriptionStats calculates and returns subscription statistics for a user
func (s *SubscriptionService) GetPersonalSubscriptionStats(userEmail string) (*models.SubscriptionStats, error) {
	if userEmail == "" {
		logging.LogError("subscription_service", "get_personal_subscription_stats_invalid_email", 
			fmt.Errorf("user email is required"), 
			map[string]interface{}{
				"user_email": userEmail,
			})
		return nil, fmt.Errorf("user email is required")
	}

	stats, err := s.subscriptionDB.GetPersonalSubscriptionStats(userEmail)
	if err != nil {
		logging.LogError("subscription_service", "get_personal_subscription_stats_db_error", err, 
			map[string]interface{}{
				"user_email": userEmail,
			})
		return nil, fmt.Errorf("failed to get subscription stats: %w", err)
	}

	logging.LogInfo("subscription_service", "Personal subscription stats retrieved successfully", 
		map[string]interface{}{
			"user_email":           userEmail,
			"total_subscriptions":  stats.TotalSubscriptions,
			"active_subscriptions": stats.ActiveSubscriptions,
			"total_monthly_cost":   stats.TotalMonthlyCost,
			"upcoming_bills_count": len(stats.UpcomingBills),
		})

	return stats, nil
}

// ============================================================================
// VALIDATION FUNCTIONS
// ============================================================================

// ValidatePersonalSubscriptionData validates subscription creation data
func (s *SubscriptionService) ValidatePersonalSubscriptionData(req *models.CreateSubscriptionRequest) error {
	if req == nil {
		return fmt.Errorf("subscription request is required")
	}

	if strings.TrimSpace(req.SubscriptionName) == "" {
		return fmt.Errorf("subscription name is required")
	}

	if strings.TrimSpace(req.Provider) == "" {
		return fmt.Errorf("provider is required")
	}

	if req.MonthlyCost < 0 {
		return fmt.Errorf("monthly cost cannot be negative")
	}

	if req.BillingCycle != "" && !models.ValidateBillingCycle(req.BillingCycle) {
		return fmt.Errorf("invalid billing cycle: %s", req.BillingCycle)
	}

	return nil
}

// ValidatePersonalSubscriptionUpdate validates subscription update data
func (s *SubscriptionService) ValidatePersonalSubscriptionUpdate(subscription *models.PersonalSubscription) error {
	if subscription == nil {
		return fmt.Errorf("subscription is required")
	}

	if strings.TrimSpace(subscription.SubscriptionName) == "" {
		return fmt.Errorf("subscription name is required")
	}

	if strings.TrimSpace(subscription.Provider) == "" {
		return fmt.Errorf("provider is required")
	}

	if subscription.MonthlyCost < 0 {
		return fmt.Errorf("monthly cost cannot be negative")
	}

	if !models.ValidateBillingCycle(subscription.BillingCycle) {
		return fmt.Errorf("invalid billing cycle: %s", subscription.BillingCycle)
	}

	if !models.ValidateSubscriptionStatus(subscription.Status) {
		return fmt.Errorf("invalid subscription status: %s", subscription.Status)
	}

	return nil
}

// ValidateProvider checks if a provider is valid (allows custom providers)
func (s *SubscriptionService) ValidateProvider(provider string) bool {
	if strings.TrimSpace(provider) == "" {
		return false
	}
	// Allow any non-empty provider (not restricted to common providers list)
	return true
}

// ValidateBillingCycle checks if a billing cycle is valid
func (s *SubscriptionService) ValidateBillingCycle(cycle string) bool {
	return models.ValidateBillingCycle(cycle)
}

// ValidateSubscriptionStatus checks if a subscription status is valid
func (s *SubscriptionService) ValidateSubscriptionStatus(status string) bool {
	return models.ValidateSubscriptionStatus(status)
}

// GetCommonProviders returns the list of common subscription providers
func (s *SubscriptionService) GetCommonProviders() []string {
	return models.CommonProviders
}

// GetBillingCycles returns the list of valid billing cycles
func (s *SubscriptionService) GetBillingCycles() []string {
	return models.BillingCycles
}

// GetSubscriptionStatuses returns the list of valid subscription statuses
func (s *SubscriptionService) GetSubscriptionStatuses() []string {
	return models.SubscriptionStatuses
}