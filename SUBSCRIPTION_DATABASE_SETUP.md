# Subscription Management Database Setup

This document describes the database schema and setup for the subscription management feature.

## Database Migration

To set up the subscription management feature, run the following SQL migration:

```bash
mysql -u [username] -p [database_name] < subscription_features_migration.sql
```

## Database Schema

### subscription_features Table

The `subscription_features` table stores individual feature toggles for each user's subscriptions.

```sql
CREATE TABLE subscription_features (
    id INT AUTO_INCREMENT PRIMARY KEY,
    user_id INT NOT NULL,
    subscription_name VARCHAR(255) NOT NULL,
    feature_name VARCHAR(255) NOT NULL,
    is_enabled BOOLEAN DEFAULT FALSE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    UNIQUE KEY unique_user_subscription_feature (user_id, subscription_name, feature_name)
);
```

### Indexes

The following indexes are created for optimal query performance:

- `idx_subscription_features_user_id`: For user-specific queries
- `idx_subscription_features_subscription`: For user + subscription queries
- `idx_subscription_features_enabled`: For enabled feature queries

## Go Models

### SubscriptionFeature

Represents a single feature toggle for a user's subscription:

```go
type SubscriptionFeature struct {
    ID               int       `json:"id" db:"id"`
    UserID           int       `json:"user_id" db:"user_id"`
    SubscriptionName string    `json:"subscription_name" db:"subscription_name"`
    FeatureName      string    `json:"feature_name" db:"feature_name"`
    IsEnabled        bool      `json:"is_enabled" db:"is_enabled"`
    CreatedAt        time.Time `json:"created_at" db:"created_at"`
    UpdatedAt        time.Time `json:"updated_at" db:"updated_at"`
}
```

### SubscriptionSummary

Represents a complete subscription with all its features:

```go
type SubscriptionSummary struct {
    Name          string                `json:"name"`
    Features      []SubscriptionFeature `json:"features"`
    EnabledCount  int                   `json:"enabled_count"`
    TotalFeatures int                   `json:"total_features"`
    LastUpdated   time.Time             `json:"last_updated"`
}
```

## Database Operations

### SubscriptionDB

The `SubscriptionDB` struct provides database operations for subscription features:

```go
// Create a new SubscriptionDB instance
sdb := db.NewSubscriptionDB(database)

// Create a subscription with default features
err := sdb.CreateSubscriptionWithFeatures(userID, "premium")

// Get all user subscriptions
subscriptions, err := sdb.GetUserSubscriptions(userID)

// Toggle a specific feature
err := sdb.ToggleFeature(userID, "premium", "email_notifications", true)

// Get a specific subscription
subscription, err := sdb.GetSubscriptionByName(userID, "premium")

// Delete a subscription
err := sdb.DeleteSubscription(userID, "premium")
```

## Default Feature Sets

The system supports three predefined subscription types:

### Basic
- email_notifications
- basic_support

### Premium
- email_notifications
- sms_notifications
- priority_support
- advanced_analytics

### Enterprise
- email_notifications
- sms_notifications
- priority_support
- advanced_analytics
- custom_integrations
- dedicated_manager

## Validation

The models include validation functions:

- `ValidateSubscriptionName(name string) bool`: Validates subscription names
- `ValidateFeatureName(subscriptionName, featureName string) bool`: Validates feature names
- `GetDefaultFeaturesForSubscription(subscriptionName string) []string`: Gets default features

## Testing

Run the model tests to verify functionality:

```bash
cd API
go test -v ./models/
```

## Next Steps

After setting up the database schema and models, you can proceed to:

1. Implement the backend API endpoints (Task 2)
2. Create the frontend dashboard components (Task 4)
3. Integrate with Gemini AI (Task 6)

## Requirements Satisfied

This implementation satisfies the following requirements:

- **4.1**: New subscription_management table with proper schema
- **4.2**: Efficient lookups by user_id and subscription_id
- **4.3**: Data integrity and consistency for feature toggles