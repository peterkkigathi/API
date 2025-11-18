# Context Alarm API Documentation for Postman

**Base URL:** `https://your-api-domain.com/v1` or `http://localhost:9090/v1`

This document provides comprehensive API documentation with curl commands that can be used in Postman for testing all endpoints.

## Authentication

Most endpoints require authentication using JWT tokens. The token is typically set as a cookie named `Authorization` after successful login.

For Postman testing, you can either:
1. Use the `/v1/signuporlogin` endpoint to get authentication cookies
2. Set the `Authorization` cookie manually in Postman

---

## 1. Authentication & User Management

### 1.1 Sign Up or Login
**Endpoint:** `POST /v1/signuporlogin`  
**Description:** Creates a new user account or logs in an existing user. Returns a JWT token as a cookie.

```bash
curl -X POST "http://localhost:9090/v1/signuporlogin" \
  -H "Content-Type: application/json" \
  -d '{
    "email": "user@example.com",
    "first_name": "John",
    "last_name": "Doe"
  }'
```

**Response:**
```json
{
  "message": "User signed up successfully",
  "existing_user": false
}
```

### 1.2 Get User Profile
**Endpoint:** `GET /v1/users/profile`  
**Description:** Retrieves the authenticated user's profile information.

```bash
curl -X GET "http://localhost:9090/v1/users/profile" \
  -H "Cookie: Authorization=your-jwt-token"
```

**Response:**
```json
{
  "id": "user-uuid",
  "first_name": "John",
  "last_name": "Doe",
  "email": "user@example.com",
  "phone_number": "+1234567890",
  "phone_verified": true,
  "pro_plan": false,
  "created_at": "2025-01-01 00:00:00",
  "last_login": ""
}
```

### 1.3 Update User Profile
**Endpoint:** `PUT /v1/users/profile`  
**Description:** Updates the authenticated user's profile information.

```bash
curl -X PUT "http://localhost:9090/v1/users/profile" \
  -H "Content-Type: application/json" \
  -H "Cookie: Authorization=your-jwt-token" \
  -d '{
    "first_name": "Jane",
    "last_name": "Smith",
    "phone_number": "+1987654321"
  }'
```

### 1.4 Delete User Account
**Endpoint:** `DELETE /v1/users/account`  
**Description:** Permanently deletes the user account and all associated data.

```bash
curl -X DELETE "http://localhost:9090/v1/users/account" \
  -H "Cookie: Authorization=your-jwt-token"
```

### 1.5 Check Phone Number
**Endpoint:** `GET /v1/users/check-phone`  
**Description:** Checks if the user has a phone number registered.

```bash
curl -X GET "http://localhost:9090/v1/users/check-phone" \
  -H "Cookie: Authorization=your-jwt-token"
```

### 1.6 Send OTP
**Endpoint:** `POST /v1/users/send-otp`  
**Description:** Sends an OTP to the provided phone number for verification.

```bash
curl -X POST "http://localhost:9090/v1/users/send-otp" \
  -H "Content-Type: application/json" \
  -H "Cookie: Authorization=your-jwt-token" \
  -d '{
    "phone_number": "+1234567890"
  }'
```

### 1.7 Verify OTP
**Endpoint:** `POST /v1/users/verify-otp`  
**Description:** Verifies the OTP code and marks the phone number as verified.

```bash
curl -X POST "http://localhost:9090/v1/users/verify-otp" \
  -H "Content-Type: application/json" \
  -H "Cookie: Authorization=your-jwt-token" \
  -d '{
    "phone_number": "+1234567890",
    "otp_code": "123456"
  }'
```

### 1.8 Get Notification Settings
**Endpoint:** `GET /v1/users/notification-settings`  
**Description:** Retrieves user's notification preferences.

```bash
curl -X GET "http://localhost:9090/v1/users/notification-settings" \
  -H "Cookie: Authorization=your-jwt-token"
```

### 1.9 Update Notification Settings
**Endpoint:** `PUT /v1/users/notification-settings`  
**Description:** Updates user's notification preferences.

```bash
curl -X PUT "http://localhost:9090/v1/users/notification-settings" \
  -H "Content-Type: application/json" \
  -H "Cookie: Authorization=your-jwt-token" \
  -d '{
    "emailNotifications": true,
    "pushNotifications": false,
    "smsNotifications": true,
    "weeklyDigest": true,
    "language": "en",
    "timezone": "UTC"
  }'
```

---

## 2. Context Alarms Management

### 2.1 Get All Context Alarms
**Endpoint:** `GET /v1/context-alarms`  
**Description:** Retrieves all context alarms for the authenticated user with search and filter capabilities.

```bash
curl -X GET "http://localhost:9090/v1/context-alarms?search=meeting&status=active&limit=10&sort=created_at&order=desc" \
  -H "Cookie: Authorization=your-jwt-token"
```

**Query Parameters:**
- `search`: Search in title, description, or context
- `status`: Filter by `active` or `inactive`
- `limit`: Number of results (default: 100)
- `sort`: Sort field (`title`, `created_at`, `updated_at`)
- `order`: Sort order (`asc` or `desc`)

### 2.2 Get Single Context Alarm
**Endpoint:** `GET /v1/context-alarms/:id`  
**Description:** Retrieves details of a specific context alarm.

```bash
curl -X GET "http://localhost:9090/v1/context-alarms/alarm-uuid" \
  -H "Cookie: Authorization=your-jwt-token"
```

### 2.3 Create Context Alarm
**Endpoint:** `POST /v1/context-alarms`  
**Description:** Creates a new context alarm. Pro plan limits apply for duration and concurrent alarms.

```bash
curl -X POST "http://localhost:9090/v1/context-alarms" \
  -H "Content-Type: application/json" \
  -H "Cookie: Authorization=your-jwt-token" \
  -d '{
    "title": "Important Meeting Alert",
    "description": "Remind me about the board meeting",
    "context": "When there are news about quarterly earnings or board meetings",
    "condition": "Any mention of Q4 results or board meeting",
    "start_time": "2025-01-15 09:00:00",
    "end_time": "2025-01-15 18:00:00",
    "active": true
  }'
```

**Plan Limits:**
- **Free users:** Max 2 concurrent active alarms, 48-hour duration
- **Pro users:** Max 5 concurrent active alarms, 30-day duration

### 2.4 Update Context Alarm
**Endpoint:** `PUT /v1/context-alarms/:id`  
**Description:** Updates an existing context alarm.

```bash
curl -X PUT "http://localhost:9090/v1/context-alarms/alarm-uuid" \
  -H "Content-Type: application/json" \
  -H "Cookie: Authorization=your-jwt-token" \
  -d '{
    "title": "Updated Meeting Alert",
    "description": "Updated description",
    "start_time": "2025-01-16 10:00:00",
    "end_time": "2025-01-16 17:00:00"
  }'
```

### 2.5 Update Alarm Status
**Endpoint:** `PUT /v1/context-alarms/:id/status`  
**Description:** Activates or deactivates a specific alarm.

```bash
curl -X PUT "http://localhost:9090/v1/context-alarms/alarm-uuid/status" \
  -H "Content-Type: application/json" \
  -H "Cookie: Authorization=your-jwt-token" \
  -d '{
    "active": false
  }'
```

### 2.6 Delete Context Alarm
**Endpoint:** `DELETE /v1/context-alarms/:id`  
**Description:** Permanently deletes a context alarm.

```bash
curl -X DELETE "http://localhost:9090/v1/context-alarms/alarm-uuid" \
  -H "Cookie: Authorization=your-jwt-token"
```

### 2.7 Bulk Update Alarms
**Endpoint:** `POST /v1/context-alarms/bulk-update`  
**Description:** Performs bulk operations on multiple alarms (activate, deactivate, or delete).

```bash
curl -X POST "http://localhost:9090/v1/context-alarms/bulk-update" \
  -H "Content-Type: application/json" \
  -H "Cookie: Authorization=your-jwt-token" \
  -d '{
    "alarm_ids": ["alarm-uuid-1", "alarm-uuid-2", "alarm-uuid-3"],
    "action": "deactivate"
  }'
```

**Actions:** `activate`, `deactivate`, `delete`

---

## 3. Conversations & Chat

### 3.1 Get All Conversations
**Endpoint:** `GET /v1/conversations`  
**Description:** Retrieves all conversations for the authenticated user.

```bash
curl -X GET "http://localhost:9090/v1/conversations" \
  -H "Cookie: Authorization=your-jwt-token"
```

### 3.2 Get Recent Conversations
**Endpoint:** `GET /v1/conversations/recent`  
**Description:** Retrieves recent conversations with a limit.

```bash
curl -X GET "http://localhost:9090/v1/conversations/recent?limit=10" \
  -H "Cookie: Authorization=your-jwt-token"
```

### 3.3 Create New Conversation
**Endpoint:** `POST /v1/conversations`  
**Description:** Creates a new conversation.

```bash
curl -X POST "http://localhost:9090/v1/conversations" \
  -H "Content-Type: application/json" \
  -H "Cookie: Authorization=your-jwt-token" \
  -d '{
    "title": "My New Chat"
  }'
```

### 3.4 Get Conversation History
**Endpoint:** `GET /v1/conversations/:id`  
**Description:** Retrieves the complete message history for a conversation.

```bash
curl -X GET "http://localhost:9090/v1/conversations/conversation-uuid" \
  -H "Cookie: Authorization=your-jwt-token"
```

### 3.5 Update Conversation Title
**Endpoint:** `PUT /v1/conversations/:id/title`  
**Description:** Updates the title of a conversation.

```bash
curl -X PUT "http://localhost:9090/v1/conversations/conversation-uuid/title" \
  -H "Content-Type: application/json" \
  -H "Cookie: Authorization=your-jwt-token" \
  -d '{
    "title": "Updated Chat Title"
  }'
```

### 3.6 Delete Conversation
**Endpoint:** `DELETE /v1/conversations/:id`  
**Description:** Permanently deletes a conversation and all its messages.

```bash
curl -X DELETE "http://localhost:9090/v1/conversations/conversation-uuid" \
  -H "Cookie: Authorization=your-jwt-token"
```

### 3.7 Get Conversation Summary
**Endpoint:** `GET /v1/conversations/:id/summary`  
**Description:** Gets statistical summary of a conversation.

```bash
curl -X GET "http://localhost:9090/v1/conversations/conversation-uuid/summary" \
  -H "Cookie: Authorization=your-jwt-token"
```

### 3.8 Get Conversation Metadata
**Endpoint:** `GET /v1/conversations/:id/metadata`  
**Description:** Gets metadata information about a conversation.

```bash
curl -X GET "http://localhost:9090/v1/conversations/conversation-uuid/metadata" \
  -H "Cookie: Authorization=your-jwt-token"
```

### 3.9 Search Conversations
**Endpoint:** `GET /v1/conversations/search`  
**Description:** Searches conversations by title or message content.

```bash
curl -X GET "http://localhost:9090/v1/conversations/search?q=alarm&limit=10" \
  -H "Cookie: Authorization=your-jwt-token"
```

### 3.10 Send Chat Message
**Endpoint:** `POST /v1/chat`  
**Description:** Sends a message to the AI and gets a response.

```bash
curl -X POST "http://localhost:9090/v1/chat" \
  -H "Content-Type: application/json" \
  -H "Cookie: Authorization=your-jwt-token" \
  -d '{
    "message": "Hello, how can I create an alarm?",
    "conversation_id": "conversation-uuid"
  }'
```

---

## 4. Stripe Payment & Subscription

### 4.1 Get Pricing Information
**Endpoint:** `GET /v1/stripe/pricing`  
**Description:** Retrieves current pricing plans (no authentication required).

```bash
curl -X GET "http://localhost:9090/v1/stripe/pricing"
```

### 4.2 Create Checkout Session
**Endpoint:** `POST /v1/stripe/create-checkout-session`  
**Description:** Creates a Stripe checkout session for pro plan subscription.

```bash
curl -X POST "http://localhost:9090/v1/stripe/create-checkout-session" \
  -H "Content-Type: application/json" \
  -H "Cookie: Authorization=your-jwt-token" \
  -d '{
    "success_url": "https://yourapp.com/success",
    "cancel_url": "https://yourapp.com/cancel"
  }'
```

### 4.3 Create Payment Intent
**Endpoint:** `POST /v1/stripe/create-payment-intent`  
**Description:** Creates a payment intent for one-time payments.

```bash
curl -X POST "http://localhost:9090/v1/stripe/create-payment-intent" \
  -H "Content-Type: application/json" \
  -H "Cookie: Authorization=your-jwt-token" \
  -d '{
    "amount": 2999
  }'
```

### 4.4 Get Subscription Status
**Endpoint:** `GET /v1/stripe/subscription-status`  
**Description:** Retrieves the current subscription status for the user.

```bash
curl -X GET "http://localhost:9090/v1/stripe/subscription-status" \
  -H "Cookie: Authorization=your-jwt-token"
```

### 4.5 Cancel Subscription
**Endpoint:** `POST /v1/stripe/cancel-subscription`  
**Description:** Cancels the user's subscription (access continues until period end).

```bash
curl -X POST "http://localhost:9090/v1/stripe/cancel-subscription" \
  -H "Cookie: Authorization=your-jwt-token"
```

### 4.6 Resume Subscription
**Endpoint:** `POST /v1/stripe/resume-subscription`  
**Description:** Resumes a cancelled subscription.

```bash
curl -X POST "http://localhost:9090/v1/stripe/resume-subscription" \
  -H "Cookie: Authorization=your-jwt-token"
```

### 4.7 Stripe Webhook
**Endpoint:** `POST /api/v1/stripe/webhook`  
**Description:** Handles Stripe webhook events (used by Stripe, not for manual testing).

```bash
curl -X POST "http://localhost:9090/api/v1/stripe/webhook" \
  -H "Content-Type: application/json" \
  -H "Stripe-Signature: webhook-signature" \
  -d '{"type": "invoice.payment_succeeded", "data": {...}}'
```

---

## 5. Dashboard & Analytics

### 5.1 Get Dashboard Statistics
**Endpoint:** `GET /v1/dashboard/stats`  
**Description:** Retrieves comprehensive dashboard statistics including alarms, conversations, and activity.

```bash
curl -X GET "http://localhost:9090/v1/dashboard/stats" \
  -H "Cookie: Authorization=your-jwt-token"
```

**Response includes:**
- Total/active/inactive alarms count
- Conversation statistics
- Message counts and averages
- Recent activity feed

### 5.2 Get Recent Alarms
**Endpoint:** `GET /v1/dashboard/recent-alarms`  
**Description:** Retrieves recently created alarms for dashboard display.

```bash
curl -X GET "http://localhost:9090/v1/dashboard/recent-alarms?limit=5" \
  -H "Cookie: Authorization=your-jwt-token"
```

### 5.3 Get Conversation Analytics
**Endpoint:** `GET /v1/dashboard/conversation-analytics`  
**Description:** Retrieves detailed conversation analytics and trends.

```bash
curl -X GET "http://localhost:9090/v1/dashboard/conversation-analytics" \
  -H "Cookie: Authorization=your-jwt-token"
```

### 5.4 Get Chat History
**Endpoint:** `GET /v1/dashboard/chat-history`  
**Description:** Retrieves enhanced chat history with search and pagination.

```bash
curl -X GET "http://localhost:9090/v1/dashboard/chat-history?limit=20&offset=0&search=meeting&conversation_id=uuid" \
  -H "Cookie: Authorization=your-jwt-token"
```

---

## 6. Test Endpoints

### 6.1 Test Chat (No Auth)
**Endpoint:** `POST /v1/test-chat`  
**Description:** Test endpoint for debugging Gemini AI without authentication.

```bash
curl -X POST "http://localhost:9090/v1/test-chat" \
  -H "Content-Type: application/json" \
  -d '{
    "message": "Hello, this is a test message",
    "conversation_id": "test-conversation"
  }'
```

---

## Error Responses

All endpoints return standardized error responses:

```json
{
  "error": {
    "code": "AUTHENTICATION_NEEDED",
    "message": "User not authenticated",
    "details": "Additional error details",
    "validation_errors": {
      "field_name": "Field-specific error message"
    }
  }
}
```

**Common Error Codes:**
- `AUTHENTICATION_NEEDED`: User not authenticated
- `BAD_REQUEST`: Invalid request format or parameters
- `NOT_FOUND`: Resource not found
- `FORBIDDEN`: Access denied
- `SERVER_ERROR`: Internal server error
- `RATE_LIMITED`: Too many requests
- `PRO_PLAN_REQUIRED`: Feature requires pro plan subscription
- `VALIDATION`: Request validation failed

---

## Setting up Postman

1. **Import as Collection**: Copy the curl commands above into Postman
2. **Set Base URL**: Create an environment variable `{{baseUrl}}` = `http://localhost:9090/v1`
3. **Authentication**: After login, the `Authorization` cookie will be set automatically
4. **Environment Variables**: 
   - `{{baseUrl}}`: Your API base URL
   - `{{authToken}}`: JWT token (if manually setting)

## Rate Limiting

- OTP requests: Maximum 3 attempts per hour per phone number
- General API: Standard rate limiting applies (varies by endpoint)

## Pro Plan Features

**Free Plan Limits:**
- 2 concurrent active context alarms
- 48-hour maximum alarm duration
- Basic dashboard features

**Pro Plan Benefits:**
- 5 concurrent active context alarms
- 30-day maximum alarm duration
- Advanced analytics and insights
- Priority support

---

This documentation covers all available API endpoints in your Context Alarm API. Each curl command can be directly imported into Postman for testing and development purposes.
