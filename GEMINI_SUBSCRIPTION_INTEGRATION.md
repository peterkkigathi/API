# Gemini AI Subscription Management Integration

This document describes the Gemini AI integration for personal subscription management in the Context Alarm API.

## Overview

The Gemini AI integration provides natural language processing capabilities for managing personal subscriptions (Netflix, Spotify, ChatGPT Pro, etc.). Users can interact with an AI chatbot to add, update, delete, and query their subscriptions using conversational language.

## Features

### Core Functionality
- **Add Subscriptions**: Create new personal subscriptions through natural language
- **Update Subscriptions**: Modify existing subscription details
- **Delete Subscriptions**: Remove subscriptions with confirmation
- **Query Subscriptions**: Get information about subscriptions and statistics
- **Context Awareness**: AI has access to user's current subscription portfolio
- **Security Validation**: All operations are validated and scoped to the authenticated user

### Supported Operations
1. **Add Subscription**: "Add Netflix Premium for $15.99 per month"
2. **Update Subscription**: "Change my Spotify subscription to $12.99"
3. **Delete Subscription**: "Cancel my Disney+ subscription"
4. **Query All**: "Show me all my subscriptions"
5. **Query Stats**: "What's my total monthly cost?"
6. **Query Active**: "Show me only active subscriptions"
7. **Query by Provider**: "Group my subscriptions by provider"

## API Endpoint

### POST /api/chat/gemini

Processes natural language requests for subscription management.

**Authentication**: Required (JWT token)

**Request Body**:
```json
{
  "message": "Add Netflix Premium for $15.99 per month",
  "user_id": "user@example.com",
  "conversation_id": "conv-123-456-789"
}
```

**Response**:
```json
{
  "response": "Great! I've added your Netflix Premium subscription for $15.99/month. The subscription is now active and being tracked.",
  "subscription_created": {
    "id": 1,
    "user_email": "user@example.com",
    "subscription_name": "Netflix Premium",
    "provider": "Netflix",
    "monthly_cost": 15.99,
    "billing_cycle": "monthly",
    "status": "active",
    "created_at": "2024-01-15T10:30:00Z",
    "updated_at": "2024-01-15T10:30:00Z"
  },
  "success": true,
  "actions": ["add_subscription"]
}
```

## Function Calls

The Gemini AI can execute the following function calls:

### 1. add_subscription
Creates a new personal subscription.

**Parameters**:
- `subscription_name` (required): Name of the subscription
- `provider` (required): Service provider
- `monthly_cost` (required): Monthly cost in USD
- `billing_cycle` (optional): "monthly", "quarterly", "semi-annually", "annually"
- `next_billing_date` (optional): Next billing date (YYYY-MM-DD)
- `status` (optional): "active", "paused", "cancelled", "expired"
- `description` (optional): Additional notes

### 2. update_subscription
Updates an existing subscription.

**Parameters**:
- `subscription_id` (required): ID of subscription to update
- All other parameters from add_subscription (optional)

### 3. delete_subscription
Deletes a subscription.

**Parameters**:
- `subscription_id` (required): ID of subscription to delete

### 4. query_subscriptions
Queries subscription information.

**Parameters**:
- `query_type` (required): "all", "stats", "active", "by_provider"
- `provider_filter` (optional): Filter by specific provider

## Response Types

### Successful Operations
- `subscription_created`: Contains the newly created subscription
- `subscription_updated`: Contains the updated subscription
- `subscription_deleted`: Contains the ID of deleted subscription
- `subscriptions_queried`: Contains array of queried subscriptions
- `stats_queried`: Contains subscription statistics

### Error Handling
- Validation errors for missing or invalid data
- Authentication errors for unauthorized access
- Not found errors for non-existent subscriptions
- Service errors for Gemini API issues

## Security Features

### Authentication & Authorization
- All requests require valid JWT authentication
- Users can only access their own subscription data
- User ID is extracted from authenticated session

### Data Validation
- All subscription data is validated before processing
- Required fields are enforced
- Numeric values are validated for reasonable ranges
- Date formats are validated

### Function Call Security
- All function calls are scoped to the authenticated user
- Subscription IDs are validated against user ownership
- Destructive operations (delete) require confirmation

## Configuration

### Environment Variables
- `GEMINI_API_KEY`: Required API key for Google Gemini AI service

### System Prompt
The AI is configured with a comprehensive system prompt that includes:
- Role definition as Subscription Manager AI
- Available functions and their parameters
- Common providers and billing cycles
- Security guidelines and validation rules
- Response style guidelines

## Common Providers

The system recognizes these common subscription providers:
- Streaming: Netflix, Disney+, Hulu, HBO Max, Amazon Prime, YouTube Premium, Apple TV+, Paramount+, Peacock, Discovery+
- Music: Spotify, Apple Music
- Productivity: Microsoft 365, Google Workspace, Adobe Creative Cloud, Notion, Figma, Canva Pro
- Development: GitHub Pro, ChatGPT Pro
- Storage: Dropbox
- Communication: Zoom Pro, Slack
- Security: LastPass, 1Password, Grammarly Premium

## Billing Cycles

Supported billing cycles:
- `monthly`: Billed every month
- `quarterly`: Billed every 3 months
- `semi-annually`: Billed every 6 months
- `annually`: Billed every 12 months

## Subscription Statuses

Available subscription statuses:
- `active`: Currently active and being billed
- `paused`: Temporarily paused, not being billed
- `cancelled`: Cancelled but may still have access until end of billing period
- `expired`: No longer active or accessible

## Usage Examples

### Adding a Subscription
```
User: "I want to add my Netflix Premium subscription for $15.99 per month"
AI: "Great! I've added your Netflix Premium subscription for $15.99/month. The subscription is now active and being tracked."
```

### Updating a Subscription
```
User: "Change my Spotify subscription cost to $12.99"
AI: "Perfect! I've updated your Spotify subscription. The monthly cost is now $12.99."
```

### Querying Subscriptions
```
User: "What's my total monthly spending on subscriptions?"
AI: "Here's your subscription overview:
• Total subscriptions: 5
• Active subscriptions: 4
• Total monthly cost: $67.95
• Upcoming bills: 2"
```

### Deleting a Subscription
```
User: "Cancel my Disney+ subscription"
AI: "Done! I've removed your Disney+ subscription. It's no longer being tracked."
```

## Error Handling

### Common Error Scenarios
1. **Missing Required Fields**: "I need the subscription name, provider, and monthly cost to add a subscription."
2. **Invalid Subscription ID**: "I couldn't find that subscription. Please check the subscription ID."
3. **Authentication Error**: "You need to be logged in to manage subscriptions."
4. **Service Error**: "I encountered an error processing your request. Please try again."

### Validation Errors
- Negative monthly costs
- Invalid billing cycles
- Invalid subscription statuses
- Malformed dates

## Testing

### Unit Tests
- Function call handlers are thoroughly tested
- Mock services are used to isolate functionality
- Error scenarios are covered

### Integration Tests
- API endpoint testing with authentication
- Invalid request handling
- Response format validation

### Test Coverage
- Add subscription functionality
- Update subscription functionality
- Delete subscription functionality
- Query subscription functionality
- Validation error handling
- Authentication error handling

## Performance Considerations

### Response Times
- Gemini API calls typically take 1-3 seconds
- Database operations are optimized with proper indexing
- Context injection is limited to essential subscription data

### Rate Limiting
- Consider implementing rate limiting for chat endpoints
- Gemini API has its own rate limits that should be respected

### Caching
- User subscription data is fetched fresh for each request to ensure accuracy
- Consider caching for frequently accessed data if performance becomes an issue

## Monitoring and Logging

### Logging
- All function calls are logged with parameters
- Errors are logged with context
- User actions are tracked for audit purposes

### Metrics
- Track successful vs failed operations
- Monitor response times
- Track most common user requests

## Future Enhancements

### Potential Features
1. **Subscription Recommendations**: AI suggests subscription optimizations
2. **Budget Alerts**: Notify when spending exceeds thresholds
3. **Renewal Reminders**: Proactive notifications for upcoming renewals
4. **Cost Comparison**: Compare subscription costs across providers
5. **Usage Analytics**: Track subscription usage patterns
6. **Bulk Operations**: Handle multiple subscriptions in one request
7. **Export Functionality**: Export subscription data to CSV/PDF
8. **Integration with Calendar**: Add billing dates to calendar
9. **Price Change Alerts**: Notify when subscription prices change
10. **Subscription Sharing**: Manage shared family subscriptions

### Technical Improvements
1. **Conversation Memory**: Maintain context across multiple messages
2. **Voice Integration**: Support for voice commands
3. **Multi-language Support**: Support for non-English languages
4. **Advanced Analytics**: More detailed spending insights
5. **API Webhooks**: Real-time notifications for subscription changes