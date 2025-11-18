package db

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/nipunapamuditha/contextalarm/logging"
	"github.com/nipunapamuditha/contextalarm/models"
)

// SubscriptionDB provides database operations for subscription features and personal subscriptions
type SubscriptionDB struct {
	db *sql.DB
}

// NewSubscriptionDB creates a new SubscriptionDB instance
func NewSubscriptionDB(db *sql.DB) *SubscriptionDB {
	return &SubscriptionDB{db: db}
}

// CreateSubscriptionFeature creates a new subscription feature record
func (sdb *SubscriptionDB) CreateSubscriptionFeature(feature *models.SubscriptionFeature) error {
	query := `
		INSERT INTO subscription_features (user_id, subscription_name, feature_name, is_enabled, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?)
		ON DUPLICATE KEY UPDATE 
			is_enabled = VALUES(is_enabled),
			updated_at = VALUES(updated_at)
	`
	
	now := time.Now()
	feature.CreatedAt = now
	feature.UpdatedAt = now
	
	result, err := sdb.db.Exec(query, 
		feature.UserID, 
		feature.SubscriptionName, 
		feature.FeatureName, 
		feature.IsEnabled,
		feature.CreatedAt,
		feature.UpdatedAt,
	)
	
	if err != nil {
		logging.LogError("subscription_db", "create_subscription_feature", err, map[string]interface{}{
			"user_id":           feature.UserID,
			"subscription_name": feature.SubscriptionName,
			"feature_name":      feature.FeatureName,
		})
		return fmt.Errorf("failed to create subscription feature: %w", err)
	}
	
	if feature.ID == 0 {
		id, err := result.LastInsertId()
		if err == nil {
			feature.ID = int(id)
		}
	}
	
	logging.LogInfo("subscription_db", "Subscription feature created successfully", map[string]interface{}{
		"user_id":           feature.UserID,
		"subscription_name": feature.SubscriptionName,
		"feature_name":      feature.FeatureName,
		"is_enabled":        feature.IsEnabled,
	})
	
	return nil
}

// GetUserSubscriptions retrieves all subscriptions for a user
func (sdb *SubscriptionDB) GetUserSubscriptions(userID int) ([]models.SubscriptionSummary, error) {
	query := `
		SELECT subscription_name, feature_name, is_enabled, created_at, updated_at
		FROM subscription_features
		WHERE user_id = ?
		ORDER BY subscription_name, feature_name
	`
	
	rows, err := sdb.db.Query(query, userID)
	if err != nil {
		logging.LogError("subscription_db", "get_user_subscriptions", err, map[string]interface{}{
			"user_id": userID,
		})
		return nil, fmt.Errorf("failed to get user subscriptions: %w", err)
	}
	defer rows.Close()
	
	subscriptionMap := make(map[string][]models.SubscriptionFeature)
	
	for rows.Next() {
		var feature models.SubscriptionFeature
		feature.UserID = userID
		
		err := rows.Scan(
			&feature.SubscriptionName,
			&feature.FeatureName,
			&feature.IsEnabled,
			&feature.CreatedAt,
			&feature.UpdatedAt,
		)
		if err != nil {
			logging.LogError("subscription_db", "scan_subscription_feature", err, map[string]interface{}{
				"user_id": userID,
			})
			continue
		}
		
		subscriptionMap[feature.SubscriptionName] = append(subscriptionMap[feature.SubscriptionName], feature)
	}
	
	if err = rows.Err(); err != nil {
		logging.LogError("subscription_db", "rows_iteration_error", err, map[string]interface{}{
			"user_id": userID,
		})
		return nil, fmt.Errorf("error iterating subscription rows: %w", err)
	}
	
	// Convert map to slice of SubscriptionSummary
	var summaries []models.SubscriptionSummary
	for subscriptionName, features := range subscriptionMap {
		enabledCount := 0
		var lastUpdated time.Time
		
		for _, feature := range features {
			if feature.IsEnabled {
				enabledCount++
			}
			if feature.UpdatedAt.After(lastUpdated) {
				lastUpdated = feature.UpdatedAt
			}
		}
		
		summary := models.SubscriptionSummary{
			Name:          subscriptionName,
			Features:      features,
			EnabledCount:  enabledCount,
			TotalFeatures: len(features),
			LastUpdated:   lastUpdated,
		}
		
		summaries = append(summaries, summary)
	}
	
	logging.LogInfo("subscription_db", "Retrieved user subscriptions successfully", map[string]interface{}{
		"user_id":              userID,
		"subscription_count":   len(summaries),
	})
	
	return summaries, nil
}

// GetSubscriptionByName retrieves a specific subscription for a user
func (sdb *SubscriptionDB) GetSubscriptionByName(userID int, subscriptionName string) (*models.SubscriptionSummary, error) {
	query := `
		SELECT feature_name, is_enabled, created_at, updated_at
		FROM subscription_features
		WHERE user_id = ? AND subscription_name = ?
		ORDER BY feature_name
	`
	
	rows, err := sdb.db.Query(query, userID, subscriptionName)
	if err != nil {
		logging.LogError("subscription_db", "get_subscription_by_name", err, map[string]interface{}{
			"user_id":           userID,
			"subscription_name": subscriptionName,
		})
		return nil, fmt.Errorf("failed to get subscription: %w", err)
	}
	defer rows.Close()
	
	var features []models.SubscriptionFeature
	enabledCount := 0
	var lastUpdated time.Time
	
	for rows.Next() {
		var feature models.SubscriptionFeature
		feature.UserID = userID
		feature.SubscriptionName = subscriptionName
		
		err := rows.Scan(
			&feature.FeatureName,
			&feature.IsEnabled,
			&feature.CreatedAt,
			&feature.UpdatedAt,
		)
		if err != nil {
			logging.LogError("subscription_db", "scan_subscription_feature", err, map[string]interface{}{
				"user_id":           userID,
				"subscription_name": subscriptionName,
			})
			continue
		}
		
		if feature.IsEnabled {
			enabledCount++
		}
		if feature.UpdatedAt.After(lastUpdated) {
			lastUpdated = feature.UpdatedAt
		}
		
		features = append(features, feature)
	}
	
	if err = rows.Err(); err != nil {
		logging.LogError("subscription_db", "rows_iteration_error", err, map[string]interface{}{
			"user_id":           userID,
			"subscription_name": subscriptionName,
		})
		return nil, fmt.Errorf("error iterating subscription rows: %w", err)
	}
	
	if len(features) == 0 {
		return nil, fmt.Errorf("subscription not found")
	}
	
	summary := &models.SubscriptionSummary{
		Name:          subscriptionName,
		Features:      features,
		EnabledCount:  enabledCount,
		TotalFeatures: len(features),
		LastUpdated:   lastUpdated,
	}
	
	logging.LogInfo("subscription_db", "Retrieved subscription successfully", map[string]interface{}{
		"user_id":           userID,
		"subscription_name": subscriptionName,
		"feature_count":     len(features),
		"enabled_count":     enabledCount,
	})
	
	return summary, nil
}

// ToggleFeature toggles a specific feature for a user's subscription
func (sdb *SubscriptionDB) ToggleFeature(userID int, subscriptionName, featureName string, isEnabled bool) error {
	query := `
		UPDATE subscription_features 
		SET is_enabled = ?, updated_at = ?
		WHERE user_id = ? AND subscription_name = ? AND feature_name = ?
	`
	
	now := time.Now()
	result, err := sdb.db.Exec(query, isEnabled, now, userID, subscriptionName, featureName)
	if err != nil {
		logging.LogError("subscription_db", "toggle_feature", err, map[string]interface{}{
			"user_id":           userID,
			"subscription_name": subscriptionName,
			"feature_name":      featureName,
			"is_enabled":        isEnabled,
		})
		return fmt.Errorf("failed to toggle feature: %w", err)
	}
	
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		logging.LogError("subscription_db", "toggle_feature_rows_affected", err, map[string]interface{}{
			"user_id":           userID,
			"subscription_name": subscriptionName,
			"feature_name":      featureName,
		})
		return fmt.Errorf("failed to get rows affected: %w", err)
	}
	
	if rowsAffected == 0 {
		return fmt.Errorf("feature not found or no changes made")
	}
	
	logging.LogInfo("subscription_db", "Feature toggled successfully", map[string]interface{}{
		"user_id":           userID,
		"subscription_name": subscriptionName,
		"feature_name":      featureName,
		"is_enabled":        isEnabled,
	})
	
	return nil
}

// CreateSubscriptionWithFeatures creates a new subscription with default features
func (sdb *SubscriptionDB) CreateSubscriptionWithFeatures(userID int, subscriptionName string) error {
	// Start transaction
	tx, err := sdb.db.Begin()
	if err != nil {
		logging.LogError("subscription_db", "begin_transaction", err, map[string]interface{}{
			"user_id":           userID,
			"subscription_name": subscriptionName,
		})
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()
	
	// Get default features for the subscription type
	defaultFeatures := models.GetDefaultFeaturesForSubscription(subscriptionName)
	if len(defaultFeatures) == 0 {
		return fmt.Errorf("invalid subscription name: %s", subscriptionName)
	}
	
	// Insert each feature
	query := `
		INSERT INTO subscription_features (user_id, subscription_name, feature_name, is_enabled, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?)
		ON DUPLICATE KEY UPDATE updated_at = VALUES(updated_at)
	`
	
	now := time.Now()
	for _, featureName := range defaultFeatures {
		_, err := tx.Exec(query, userID, subscriptionName, featureName, false, now, now)
		if err != nil {
			logging.LogError("subscription_db", "create_subscription_feature", err, map[string]interface{}{
				"user_id":           userID,
				"subscription_name": subscriptionName,
				"feature_name":      featureName,
			})
			return fmt.Errorf("failed to create feature %s: %w", featureName, err)
		}
	}
	
	// Commit transaction
	if err := tx.Commit(); err != nil {
		logging.LogError("subscription_db", "commit_transaction", err, map[string]interface{}{
			"user_id":           userID,
			"subscription_name": subscriptionName,
		})
		return fmt.Errorf("failed to commit transaction: %w", err)
	}
	
	logging.LogInfo("subscription_db", "Subscription created successfully", map[string]interface{}{
		"user_id":           userID,
		"subscription_name": subscriptionName,
		"feature_count":     len(defaultFeatures),
	})
	
	return nil
}

// DeleteSubscription deletes all features for a user's subscription
func (sdb *SubscriptionDB) DeleteSubscription(userID int, subscriptionName string) error {
	query := `DELETE FROM subscription_features WHERE user_id = ? AND subscription_name = ?`
	
	result, err := sdb.db.Exec(query, userID, subscriptionName)
	if err != nil {
		logging.LogError("subscription_db", "delete_subscription", err, map[string]interface{}{
			"user_id":           userID,
			"subscription_name": subscriptionName,
		})
		return fmt.Errorf("failed to delete subscription: %w", err)
	}
	
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		logging.LogError("subscription_db", "delete_subscription_rows_affected", err, map[string]interface{}{
			"user_id":           userID,
			"subscription_name": subscriptionName,
		})
		return fmt.Errorf("failed to get rows affected: %w", err)
	}
	
	if rowsAffected == 0 {
		return fmt.Errorf("subscription not found")
	}
	
	logging.LogInfo("subscription_db", "Subscription deleted successfully", map[string]interface{}{
		"user_id":           userID,
		"subscription_name": subscriptionName,
		"rows_deleted":      rowsAffected,
	})
	
	return nil
}

// ============================================================================
// PERSONAL SUBSCRIPTION OPERATIONS
// ============================================================================

// CreatePersonalSubscription creates a new personal subscription record
func (sdb *SubscriptionDB) CreatePersonalSubscription(subscription *models.PersonalSubscription) error {
	query := `
		INSERT INTO personal_subscriptions (user_email, subscription_name, provider, monthly_cost, billing_cycle, next_billing_date, status, description, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	
	now := time.Now()
	subscription.CreatedAt = now
	subscription.UpdatedAt = now
	
	result, err := sdb.db.Exec(query,
		subscription.UserEmail,
		subscription.SubscriptionName,
		subscription.Provider,
		subscription.MonthlyCost,
		subscription.BillingCycle,
		subscription.NextBillingDate,
		subscription.Status,
		subscription.Description,
		subscription.CreatedAt,
		subscription.UpdatedAt,
	)
	
	if err != nil {
		logging.LogError("subscription_db", "create_personal_subscription", err, map[string]interface{}{
			"user_email":        subscription.UserEmail,
			"subscription_name": subscription.SubscriptionName,
			"provider":          subscription.Provider,
		})
		return fmt.Errorf("failed to create personal subscription: %w", err)
	}
	
	id, err := result.LastInsertId()
	if err != nil {
		logging.LogError("subscription_db", "get_last_insert_id", err, map[string]interface{}{
			"user_email": subscription.UserEmail,
		})
		return fmt.Errorf("failed to get subscription ID: %w", err)
	}
	
	subscription.ID = int(id)
	
	logging.LogInfo("subscription_db", "Personal subscription created successfully", map[string]interface{}{
		"id":                subscription.ID,
		"user_email":        subscription.UserEmail,
		"subscription_name": subscription.SubscriptionName,
		"provider":          subscription.Provider,
		"monthly_cost":      subscription.MonthlyCost,
	})
	
	return nil
}

// GetUserPersonalSubscriptions retrieves all personal subscriptions for a user
func (sdb *SubscriptionDB) GetUserPersonalSubscriptions(userEmail string) ([]models.PersonalSubscription, error) {
	query := `
		SELECT id, user_email, subscription_name, provider, monthly_cost, billing_cycle, next_billing_date, status, description, created_at, updated_at
		FROM personal_subscriptions
		WHERE user_email = ?
		ORDER BY subscription_name
	`
	
	rows, err := sdb.db.Query(query, userEmail)
	if err != nil {
		logging.LogError("subscription_db", "get_user_personal_subscriptions", err, map[string]interface{}{
			"user_email": userEmail,
		})
		return nil, fmt.Errorf("failed to get user personal subscriptions: %w", err)
	}
	defer rows.Close()
	
	var subscriptions []models.PersonalSubscription
	
	for rows.Next() {
		var subscription models.PersonalSubscription
		
		err := rows.Scan(
			&subscription.ID,
			&subscription.UserEmail,
			&subscription.SubscriptionName,
			&subscription.Provider,
			&subscription.MonthlyCost,
			&subscription.BillingCycle,
			&subscription.NextBillingDate,
			&subscription.Status,
			&subscription.Description,
			&subscription.CreatedAt,
			&subscription.UpdatedAt,
		)
		if err != nil {
			logging.LogError("subscription_db", "scan_personal_subscription", err, map[string]interface{}{
				"user_email": userEmail,
			})
			continue
		}
		
		subscriptions = append(subscriptions, subscription)
	}
	
	if err = rows.Err(); err != nil {
		logging.LogError("subscription_db", "rows_iteration_error", err, map[string]interface{}{
			"user_email": userEmail,
		})
		return nil, fmt.Errorf("error iterating personal subscription rows: %w", err)
	}
	
	logging.LogInfo("subscription_db", "Retrieved user personal subscriptions successfully", map[string]interface{}{
		"user_email":         userEmail,
		"subscription_count": len(subscriptions),
	})
	
	return subscriptions, nil
}

// GetPersonalSubscriptionByID retrieves a specific personal subscription by ID
func (sdb *SubscriptionDB) GetPersonalSubscriptionByID(userEmail string, subscriptionID int) (*models.PersonalSubscription, error) {
	query := `
		SELECT id, user_email, subscription_name, provider, monthly_cost, billing_cycle, next_billing_date, status, description, created_at, updated_at
		FROM personal_subscriptions
		WHERE id = ? AND user_email = ?
	`
	
	var subscription models.PersonalSubscription
	
	err := sdb.db.QueryRow(query, subscriptionID, userEmail).Scan(
		&subscription.ID,
		&subscription.UserEmail,
		&subscription.SubscriptionName,
		&subscription.Provider,
		&subscription.MonthlyCost,
		&subscription.BillingCycle,
		&subscription.NextBillingDate,
		&subscription.Status,
		&subscription.Description,
		&subscription.CreatedAt,
		&subscription.UpdatedAt,
	)
	
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("personal subscription not found")
		}
		logging.LogError("subscription_db", "get_personal_subscription_by_id", err, map[string]interface{}{
			"user_email":      userEmail,
			"subscription_id": subscriptionID,
		})
		return nil, fmt.Errorf("failed to get personal subscription: %w", err)
	}
	
	logging.LogInfo("subscription_db", "Retrieved personal subscription successfully", map[string]interface{}{
		"id":                subscription.ID,
		"user_email":        subscription.UserEmail,
		"subscription_name": subscription.SubscriptionName,
	})
	
	return &subscription, nil
}

// UpdatePersonalSubscription updates an existing personal subscription
func (sdb *SubscriptionDB) UpdatePersonalSubscription(subscription *models.PersonalSubscription) error {
	query := `
		UPDATE personal_subscriptions 
		SET subscription_name = ?, provider = ?, monthly_cost = ?, billing_cycle = ?, next_billing_date = ?, status = ?, description = ?, updated_at = ?
		WHERE id = ? AND user_email = ?
	`
	
	subscription.UpdatedAt = time.Now()
	
	result, err := sdb.db.Exec(query,
		subscription.SubscriptionName,
		subscription.Provider,
		subscription.MonthlyCost,
		subscription.BillingCycle,
		subscription.NextBillingDate,
		subscription.Status,
		subscription.Description,
		subscription.UpdatedAt,
		subscription.ID,
		subscription.UserEmail,
	)
	
	if err != nil {
		logging.LogError("subscription_db", "update_personal_subscription", err, map[string]interface{}{
			"id":                subscription.ID,
			"user_email":        subscription.UserEmail,
			"subscription_name": subscription.SubscriptionName,
		})
		return fmt.Errorf("failed to update personal subscription: %w", err)
	}
	
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		logging.LogError("subscription_db", "update_personal_subscription_rows_affected", err, map[string]interface{}{
			"id":         subscription.ID,
			"user_email": subscription.UserEmail,
		})
		return fmt.Errorf("failed to get rows affected: %w", err)
	}
	
	if rowsAffected == 0 {
		return fmt.Errorf("personal subscription not found or no changes made")
	}
	
	logging.LogInfo("subscription_db", "Personal subscription updated successfully", map[string]interface{}{
		"id":                subscription.ID,
		"user_email":        subscription.UserEmail,
		"subscription_name": subscription.SubscriptionName,
	})
	
	return nil
}

// DeletePersonalSubscription deletes a personal subscription
func (sdb *SubscriptionDB) DeletePersonalSubscription(userEmail string, subscriptionID int) error {
	query := `DELETE FROM personal_subscriptions WHERE id = ? AND user_email = ?`
	
	result, err := sdb.db.Exec(query, subscriptionID, userEmail)
	if err != nil {
		logging.LogError("subscription_db", "delete_personal_subscription", err, map[string]interface{}{
			"user_email":      userEmail,
			"subscription_id": subscriptionID,
		})
		return fmt.Errorf("failed to delete personal subscription: %w", err)
	}
	
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		logging.LogError("subscription_db", "delete_personal_subscription_rows_affected", err, map[string]interface{}{
			"user_email":      userEmail,
			"subscription_id": subscriptionID,
		})
		return fmt.Errorf("failed to get rows affected: %w", err)
	}
	
	if rowsAffected == 0 {
		return fmt.Errorf("personal subscription not found")
	}
	
	logging.LogInfo("subscription_db", "Personal subscription deleted successfully", map[string]interface{}{
		"user_email":      userEmail,
		"subscription_id": subscriptionID,
	})
	
	return nil
}

// GetPersonalSubscriptionStats calculates statistics for user's personal subscriptions
func (sdb *SubscriptionDB) GetPersonalSubscriptionStats(userEmail string) (*models.SubscriptionStats, error) {
	// Get all subscriptions for the user
	subscriptions, err := sdb.GetUserPersonalSubscriptions(userEmail)
	if err != nil {
		return nil, fmt.Errorf("failed to get subscriptions for stats: %w", err)
	}
	
	stats := &models.SubscriptionStats{
		TotalSubscriptions:  len(subscriptions),
		ActiveSubscriptions: 0,
		TotalMonthlyCost:    0,
		UpcomingBills:       []models.PersonalSubscription{},
	}
	
	// Calculate stats
	now := time.Now()
	nextWeek := now.AddDate(0, 0, 7)
	
	for _, sub := range subscriptions {
		if sub.Status == "active" {
			stats.ActiveSubscriptions++
			stats.TotalMonthlyCost += sub.MonthlyCost
		}
		
		// Check if billing date is in the next 7 days
		if sub.NextBillingDate != nil && sub.NextBillingDate.After(now) && sub.NextBillingDate.Before(nextWeek) {
			stats.UpcomingBills = append(stats.UpcomingBills, sub)
		}
	}
	
	logging.LogInfo("subscription_db", "Personal subscription stats calculated successfully", map[string]interface{}{
		"user_email":           userEmail,
		"total_subscriptions":  stats.TotalSubscriptions,
		"active_subscriptions": stats.ActiveSubscriptions,
		"total_monthly_cost":   stats.TotalMonthlyCost,
		"upcoming_bills_count": len(stats.UpcomingBills),
	})
	
	return stats, nil
}