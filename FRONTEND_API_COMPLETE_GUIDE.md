# Context Alarm API - Complete Frontend Developer Guide

**Base URL:** `https://api.contextalarm.com`  
**API Version:** v1  
**Authentication:** Cookie-based (JWT in `Authorization` cookie)

## 🎨 Design Philosophy & UX Flow

### Core Design Principles
- **Chat-First Experience**: The chat interface is the primary focus and landing page after authentication
- **Minimal & Clean**: Simple, distraction-free interface with clear navigation
- **Mobile-First**: Responsive design optimized for mobile usage
- **Progressive Disclosure**: Advanced features accessible but not overwhelming

### User Journey Flow
1. **Landing Page** → Google OAuth → **Phone Verification** (if not verified) → **Chat Interface**
2. **Chat Interface** serves as the main hub with sidebar navigation to other features
3. **Pro Badge/Upgrade Button** prominently displayed based on subscription status

---

## 🔐 Landing Page / Login

### 🎨 Design Layout

**Desktop (1200px+):**
```
┌─────────────────────────────────────────────────────────────┐
│                    Context Alarm                            │
│                                                             │
│           Smart notifications for what matters              │
│                                                             │
│         ┌─────────────────────────────────────┐            │
│         │     🔵 Sign in with Google          │            │
│         └─────────────────────────────────────┘            │
│                                                             │
│    • AI-powered context alarms                             │
│    • Never miss important notifications                    │
│    • Smart conversation interface                          │
│                                                             │
└─────────────────────────────────────────────────────────────┘
```

**Mobile (< 768px):**
```
┌─────────────────────┐
│   Context Alarm     │
│                     │
│ Smart notifications │
│   for what matters  │
│                     │
│ ┌─────────────────┐ │
│ │ 🔵 Sign in with │ │
│ │     Google      │ │
│ └─────────────────┘ │
│                     │
│ • AI-powered alarms │
│ • Never miss msgs   │
│ • Smart interface   │
└─────────────────────┘
```

### 🔄 Authentication Flow Logic

```javascript
// After Google OAuth success
const handleGoogleAuth = async (googleToken) => {
  const response = await signupOrLogin(googleToken);
  
  if (response.success) {
    const userProfile = await getUserProfile();
    
    if (!userProfile.phone_verified) {
      // Redirect to phone verification
      router.push('/verify-phone');
    } else {
      // Redirect to chat interface (main app)
      router.push('/chat');
    }
  }
};
```

### POST `/v1/signuporlogin`
**Purpose:** Authenticate user with Google OAuth and receive session cookie. Creates new user if first time, otherwise logs in existing user.

**Authentication Required:** No

**Request Body:**
```json
{
  "token": "string" // Required: Google ID token from OAuth flow
}
```

**Success Response (200 OK):**

Example 1 - New User:
```json
{
  "message": "User signed up successfully",
  "existing_user": 0
}
```
Headers:
```
Set-Cookie: Authorization=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...; Path=/; HttpOnly; Secure; SameSite=None
```

Example 2 - Existing User:
```json
{
  "message": "User signed up successfully", 
  "existing_user": 1
}
```

**Error Responses:**

| Status | Error Code | Message | When |
|--------|------------|---------|------|
| 400 | - | "Invalid request" | Malformed JSON body |
| 401 | - | "Invalid token - expected Google ID token, not access token" | Wrong token type (e.g., access token instead of ID token) |
| 401 | - | "Invalid token" | Token validation failed |
| 400 | - | "Email not present in ID token" | Token missing email claim |
| 500 | - | "Internal server error" | Database or server error |

**Frontend Implementation Notes:**
- Call after Google OAuth completes
- Store cookie automatically handled by browser
- Check `existing_user` to show welcome vs welcome back message
- **CRITICAL**: Always check `phone_verified` status after login
- Redirect to phone verification if not verified, otherwise to chat interface

---

## 📱 Phone Verification Page

### 🎨 Design Layout

**Desktop & Mobile (Centered):**
```
┌─────────────────────────────────────┐
│        📱 Verify Your Phone         │
│                                     │
│  To ensure secure notifications,    │
│  please verify your phone number    │
│                                     │
│ ┌─────────────────────────────────┐ │
│ │ +1 (555) 123-4567              │ │
│ └─────────────────────────────────┘ │
│                                     │
│ ┌─────────────────────────────────┐ │
│ │        Send OTP Code            │ │
│ └─────────────────────────────────┘ │
│                                     │
│        Skip for now (Pro only)     │
└─────────────────────────────────────┘
```

**After OTP Sent:**
```
┌─────────────────────────────────────┐
│     📱 Enter Verification Code      │
│                                     │
│   We sent a 6-digit code to        │
│        +1 (555) ***-4567           │
│                                     │
│ ┌───┬───┬───┬───┬───┬───┐          │
│ │ 1 │ 2 │ 3 │ 4 │ 5 │ 6 │          │
│ └───┴───┴───┴───┴───┴───┘          │
│                                     │
│ ┌─────────────────────────────────┐ │
│ │         Verify Code             │ │
│ └─────────────────────────────────┘ │
│                                     │
│     Didn't receive? Resend (30s)   │
└─────────────────────────────────────┘
```

### 🔒 Access Control Logic

```javascript
// Protect all routes except login and phone verification
const useAuthGuard = () => {
  const { user, loading } = useAuth();
  
  useEffect(() => {
    if (!loading && user) {
      if (!user.phone_verified) {
        // Block access to all features
        router.push('/verify-phone');
        return;
      }
    }
  }, [user, loading]);
};

// Show blocking modal on protected pages
const PhoneVerificationModal = () => (
  <Modal blocking={true}>
    <h2>Phone Verification Required</h2>
    <p>Please verify your phone number to continue using Context Alarm.</p>
    <Button onClick={() => router.push('/verify-phone')}>
      Verify Now
    </Button>
  </Modal>
);
```

**Phone Verification API Endpoints:**
- `GET /v1/users/check-phone` - Check verification status
- `POST /v1/users/send-otp` - Send verification code  
- `POST /v1/users/verify-otp` - Verify code and unlock app

**UX Requirements:**
- ⚠️ **BLOCKING**: Users cannot access any feature without phone verification
- 📱 **Mobile-optimized**: Large input fields, clear error messages
- ⏱️ **Rate limiting**: Show countdown timer for resend
- 🎯 **Pro users**: Can skip verification (show "Skip for now" option)

---

## 📊 Dashboard Page

### 🎨 Design Layout

**Desktop (1200px+):**
```
┌─────────────────────────────────────────────────────────────┐
│ ☰ Context Alarm    [💎 PRO] or [⬆️ Upgrade]    👤 Profile │
├─────────────────────────────────────────────────────────────┤
│                                                             │
│  📊 Dashboard Overview                                      │
│                                                             │
│  ┌─────────────┬─────────────┬─────────────┬─────────────┐ │
│  │   5 Total   │   3 Active  │  25 Chats   │ 150 Messages│ │
│  │   Alarms    │   Alarms    │             │             │ │
│  └─────────────┴─────────────┴─────────────┴─────────────┘ │
│                                                             │
│  Recent Activity                    Recent Alarms          │
│  ┌─────────────────────────────┐   ┌─────────────────────┐ │
│  │ 🔔 Team standup alarm       │   │ Daily Standup ✅    │ │
│  │ 💬 Started: Project chat    │   │ Code Review 🔴      │ │
│  │ ⏰ Alarm triggered: Meeting │   │ Support Tickets ✅  │ │
│  └─────────────────────────────┘   └─────────────────────┘ │
│                                                             │
│  ┌─────────────────────────────────────────────────────┐   │
│  │              Go to Chat Interface                   │   │
│  └─────────────────────────────────────────────────────┘   │
└─────────────────────────────────────────────────────────────┘
```

**Mobile (< 768px):**
```
┌─────────────────────┐
│ ☰  Context Alarm 💎 │
├─────────────────────┤
│   📊 Dashboard      │
│                     │
│ ┌─────┬─────┬─────┐ │
│ │  5  │  3  │ 25  │ │
│ │Total│Act. │Chat │ │
│ └─────┴─────┴─────┘ │
│                     │
│ Recent Activity     │
│ ┌─────────────────┐ │
│ │ 🔔 Team standup │ │
│ │ 💬 New project  │ │
│ │ ⏰ Meeting alert│ │
│ └─────────────────┘ │
│                     │
│ ┌─────────────────┐ │
│ │   Go to Chat    │ │
│ └─────────────────┘ │
└─────────────────────┘
```

### 💎 Pro Status Display Logic

```javascript
const ProStatusBadge = ({ user }) => {
  if (user.pro_plan) {
    return (
      <div className="flex items-center gap-2 bg-gradient-to-r from-purple-500 to-pink-500 text-white px-3 py-1 rounded-full">
        <span>💎</span>
        <span className="font-medium">PRO</span>
      </div>
    );
  }
  
  return (
    <button 
      onClick={() => router.push('/pro-plan')}
      className="flex items-center gap-2 bg-blue-500 hover:bg-blue-600 text-white px-3 py-1 rounded-full transition-colors"
    >
      <span>⬆️</span>
      <span className="font-medium">Upgrade</span>
    </button>
  );
};
```

### GET `/v1/dashboard/stats`
**Purpose:** Get comprehensive dashboard statistics including alarms, conversations, and activity metrics.

**Authentication Required:** Yes (Cookie)

**Query Parameters:** None

**Success Response (200 OK):**

Example 1 - Active User:
```json
{
  "totalAlarms": 5,
  "activeAlarms": 3,
  "inactiveAlarms": 2,
  "totalConversations": 25,
  "activeConversations": 8,
  "totalMessages": 150,
  "recentActivity": [
    {
      "id": "alarm-123",
      "type": "alarm_created",
      "title": "Created alarm: Team standup",
      "timestamp": "2025-01-13 14:30:00"
    },
    {
      "id": "conv-456",
      "type": "conversation_started",
      "title": "Started chat: Project planning",
      "timestamp": "2025-01-13 10:15:00"
    }
  ],
  "conversationStats": {
    "todayConversations": 2,
    "weeklyConversations": 12,
    "monthlyConversations": 45,
    "averageMessagesPerDay": 5.3
  }
}
```

Example 2 - New User:
```json
{
  "totalAlarms": 0,
  "activeAlarms": 0,
  "inactiveAlarms": 0,
  "totalConversations": 0,
  "activeConversations": 0,
  "totalMessages": 0,
  "recentActivity": [],
  "conversationStats": {
    "todayConversations": 0,
    "weeklyConversations": 0,
    "monthlyConversations": 0,
    "averageMessagesPerDay": 0.0
  }
}
```

**Error Responses:**

| Status | Error Code | Message | When |
|--------|------------|---------|------|
| 401 | AUTH_REQUIRED | "User not authenticated" | Missing/invalid cookie |
| 500 | SERVER_ERROR | "Failed to fetch statistics" | Database error |

### GET `/v1/dashboard/recent-alarms`
**Purpose:** Get most recent context alarms for quick access on dashboard.

**Authentication Required:** Yes (Cookie)

**Query Parameters:**
- `limit` (optional, default: 5): Number of alarms to return (1-20)

**Success Response (200 OK):**

Example 1:
```json
{
  "alarms": [
    {
      "id": "550e8400-e29b-41d4-a716-446655440000",
      "user_id": "user@example.com",
      "title": "Daily standup reminder",
      "description": "Alert when standup meeting is mentioned",
      "context": "slack",
      "condition": "contains:standup OR contains:daily",
      "time_window": "9-10am",
      "active": true,
      "last_checked": "2025-01-13 09:45:00",
      "created_at": "2025-01-10 08:00:00",
      "updated_at": "2025-01-13 09:45:00"
    }
  ]
}
```

Example 2 - No alarms:
```json
{
  "alarms": []
}
```

### GET `/v1/dashboard/conversation-analytics`
**Purpose:** Get detailed analytics about conversation patterns and usage.

**Authentication Required:** Yes (Cookie)

**Success Response (200 OK):**

Example:
```json
{
  "mostActiveHour": 14,
  "averageSessionLength": 15.5,
  "totalWordsExchanged": 2500,
  "mostUsedKeywords": ["alarm", "create", "notification", "event"],
  "conversationTrends": [
    {"date": "2025-01-13", "count": 5},
    {"date": "2025-01-12", "count": 3},
    {"date": "2025-01-11", "count": 7}
  ]
}
```

### GET `/v1/dashboard/chat-history`
**Purpose:** Get paginated conversation history with search and filtering.

**Authentication Required:** Yes (Cookie)

**Query Parameters:**
- `limit` (optional, default: 20): Results per page
- `offset` (optional, default: 0): Pagination offset
- `search` (optional): Search term for title/content
- `conversation_id` (optional): Filter by specific conversation

**Success Response (200 OK):**

Example:
```json
{
  "conversations": [
    {
      "id": "conv-789",
      "title": "Project Planning Discussion",
      "created_at": "2025-01-10 14:00:00",
      "updated_at": "2025-01-13 16:30:00",
      "message_count": 15,
      "last_message_time": "2025-01-13 16:30:00",
      "recent_user_messages": "What about the deadline? | Should we include..."
    }
  ],
  "total": 25,
  "limit": 20,
  "offset": 0,
  "hasMore": true
}
```

---

## 💬 Chat Interface Page (Primary Landing Page)

### 🎨 Design Layout - The Heart of the App

**Desktop (1200px+):**
```
┌─────────────────────────────────────────────────────────────────────────────┐
│ ☰ Context Alarm         💎 PRO         📊 Dashboard  ⚙️ Settings  👤 Profile │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                             │
│ Sidebar (300px)           │              Chat Area (900px)                 │
│ ┌─────────────────────┐   │   ┌─────────────────────────────────────────┐   │
│ │ 💬 New Chat         │   │   │  🤖 Context Alarm Assistant            │   │
│ ├─────────────────────┤   │   ├─────────────────────────────────────────┤   │
│ │ Recent Conversations│   │   │                                         │   │
│ │                     │   │   │ 👤 How can I create an alarm for my    │   │
│ │ 📄 Project Planning │   │   │    daily standup meetings?             │   │
│ │ ⏰ Alarm Setup      │   │   │                                         │   │
│ │ 🔔 Notifications    │   │   │ 🤖 I can help you set up a context     │   │
│ │ 💼 Work Updates     │   │   │    alarm for standup meetings. Let me  │   │
│ │ 🎯 Marketing Tasks  │   │   │    create one that monitors Slack for  │   │
│ │                     │   │   │    mentions of "standup" or "daily"... │   │
│ │ ─────────────────── │   │   │                                         │   │
│ │ 📊 Dashboard        │   │   │ 👤 Perfect! Can you make it active     │   │
│ │ ⚙️ Alarms          │   │   │    only during work hours?             │   │
│ │ 💎 Pro Plan        │   │   │                                         │   │
│ │ 👤 Profile         │   │   │ 🤖 Absolutely! I'll set it to monitor  │   │
│ └─────────────────────┘   │   │    from 9 AM to 5 PM, Monday-Friday.   │   │
│                           │   │    ✅ Alarm created: "Daily Standup"   │   │
│                           │   │                                         │   │
│                           │   ├─────────────────────────────────────────┤   │
│                           │   │ Type your message...            [Send]  │   │
│                           │   └─────────────────────────────────────────┘   │
└─────────────────────────────────────────────────────────────────────────────┘
```

**Mobile (< 768px) - Chat-First:**
```
┌─────────────────────────────┐
│ ☰ Context Alarm        💎   │
├─────────────────────────────┤
│                             │
│ 🤖 Context Alarm Assistant  │
│                             │
│ ┌─────────────────────────┐ │
│ │ 👤 How do I create an   │ │
│ │    alarm for meetings?  │ │
│ └─────────────────────────┘ │
│                             │
│ ┌─────────────────────────┐ │
│ │ 🤖 I can help you set   │ │
│ │    up a context alarm   │ │
│ │    for meetings. What   │ │
│ │    platform do you use? │ │
│ └─────────────────────────┘ │
│                             │
│ ┌─────────────────────────┐ │
│ │ 👤 Slack for work       │ │
│ └─────────────────────────┘ │
│                             │
│ ┌─────────────────────────┐ │
│ │ 🤖 Perfect! I'll create │ │
│ │    a Slack alarm for... │ │
│ │ ✅ Alarm: "Meetings"    │ │
│ └─────────────────────────┘ │
│                             │
│ ┌─────────────────────────┐ │
│ │ Type message...   [📤] │ │
│ └─────────────────────────┘ │
│                             │
│ [💬] [⚙️] [📊] [👤]         │
└─────────────────────────────┘
```

**Mobile Sidebar (Slide-out):**
```
┌─────────────────────┐
│ 💬 Conversations    │
├─────────────────────┤
│ ➕ New Chat        │
│                     │
│ 📄 Project Planning │
│ ⏰ Alarm Setup      │
│ 🔔 Notifications    │
│ 💼 Work Updates     │
│                     │
│ ─────────────────── │
│ 📊 Dashboard        │
│ ⚙️ Alarms          │
│ 💎 Pro Plan        │
│ 👤 Profile         │
│                     │
│ ─────────────────── │
│ 🚪 Logout          │
└─────────────────────┘
```

### 🎯 Chat-First Navigation Logic

```javascript
// Main app router - default to chat
const AppRouter = () => {
  const { user, loading } = useAuth();
  
  if (loading) return <LoadingSpinner />;
  
  if (!user) {
    return <Redirect to="/login" />;
  }
  
  if (!user.phone_verified) {
    return <Redirect to="/verify-phone" />;
  }
  
  // Default route is chat interface
  return (
    <Routes>
      <Route path="/" element={<Redirect to="/chat" />} />
      <Route path="/chat" element={<ChatInterface />} />
      <Route path="/chat/:conversationId" element={<ChatInterface />} />
      <Route path="/dashboard" element={<Dashboard />} />
      <Route path="/alarms" element={<Alarms />} />
      <Route path="/profile" element={<Profile />} />
      <Route path="/pro-plan" element={<ProPlan />} />
    </Routes>
  );
};

// Chat interface with conversation management
const ChatInterface = () => {
  const [conversations, setConversations] = useState([]);
  const [activeConversation, setActiveConversation] = useState(null);
  const [sidebarOpen, setSidebarOpen] = useState(false);
  
  return (
    <div className="flex h-screen">
      {/* Sidebar - Desktop visible, Mobile slide-out */}
      <Sidebar 
        conversations={conversations}
        isOpen={sidebarOpen}
        onClose={() => setSidebarOpen(false)}
      />
      
      {/* Main chat area */}
      <ChatArea 
        conversation={activeConversation}
        onMenuClick={() => setSidebarOpen(true)}
      />
    </div>
  );
};
```

### 🔄 Conversation Flow UX

```javascript
// Smart conversation creation
const createNewConversation = async (message) => {
  // Create conversation with AI-generated title
  const conversation = await api.post('/conversations', {
    title: generateTitleFromMessage(message)
  });
  
  // Send first message immediately
  const response = await api.post('/chat', {
    conversation_id: conversation.id,
    message: message
  });
  
  // Update UI optimistically
  setConversations(prev => [conversation, ...prev]);
  setActiveConversation(conversation);
};

// Auto-save and real-time updates
const useAutoSave = (conversationId, messages) => {
  useEffect(() => {
    // Auto-update conversation title based on content
    if (messages.length >= 2) {
      updateConversationTitle(conversationId, messages);
    }
  }, [messages]);
};
```

### 📱 Mobile-Optimized Features

- **Bottom Navigation**: Quick access to main features
- **Swipe Gestures**: Swipe right to open sidebar, left to close
- **Voice Input**: Microphone button for voice messages
- **Haptic Feedback**: Subtle vibrations for interactions
- **Auto-scroll**: Always show latest message
- **Typing Indicators**: Show AI is "thinking"

### POST `/v1/conversations`
**Purpose:** Create a new conversation/chat session.

**Authentication Required:** Yes (Cookie)

**Request Body:**
```json
{
  "title": "string" // Optional, defaults to "New Chat"
}
```

**Success Response (201 Created):**

Example:
```json
{
  "conversation": {
    "id": "550e8400-e29b-41d4-a716-446655440001",
    "user_id": "user@example.com",
    "title": "New Chat",
    "created_at": "2025-01-13 17:00:00",
    "updated_at": "2025-01-13 17:00:00"
  }
}
```

### POST `/v1/chat`
**Purpose:** Send a message in a conversation and receive AI response.

**Authentication Required:** Yes (Cookie)

**Request Body:**
```json
{
  "conversation_id": "string", // Required: UUID of conversation
  "message": "string"          // Required: User's message
}
```

**Success Response (200 OK):**

Example 1:
```json
{
  "response": "I can help you set up a context alarm. What specific event or notification would you like to track?",
  "message_id": "msg-123",
  "conversation_id": "550e8400-e29b-41d4-a716-446655440001"
}
```

Example 2:
```json
{
  "response": "I've created an alarm for your daily standup. It will monitor Slack for mentions of 'standup' between 9-10 AM.",
  "message_id": "msg-124",
  "conversation_id": "550e8400-e29b-41d4-a716-446655440001",
  "alarm_created": {
    "id": "alarm-456",
    "title": "Daily standup reminder"
  }
}
```

**Error Responses:**

| Status | Error Code | Message | When |
|--------|------------|---------|------|
| 400 | BAD_REQUEST | "Invalid request format" | Missing required fields |
| 403 | FORBIDDEN | "Conversation not found or unauthorized" | User doesn't own conversation |
| 500 | SERVER_ERROR | "Failed to process chat" | AI service error |

### GET `/v1/conversations`
**Purpose:** Get all conversations for the authenticated user.

**Authentication Required:** Yes (Cookie)

**Success Response (200 OK):**

Example:
```json
{
  "conversations": [
    {
      "id": "conv-001",
      "user_id": "user@example.com",
      "title": "Alarm Setup Help",
      "created_at": "2025-01-12 10:00:00",
      "updated_at": "2025-01-12 10:30:00"
    },
    {
      "id": "conv-002",
      "user_id": "user@example.com",
      "title": "Project Planning",
      "created_at": "2025-01-13 14:00:00",
      "updated_at": "2025-01-13 15:45:00"
    }
  ]
}
```

### GET `/v1/conversations/:id`
**Purpose:** Get full message history for a specific conversation.

**Authentication Required:** Yes (Cookie)

**URL Parameters:**
- `id`: Conversation UUID

**Success Response (200 OK):**

Example:
```json
{
  "history": {
    "conversation_id": "conv-001",
    "title": "Alarm Setup Help",
    "messages": [
      {
        "id": "msg-001",
        "role": "user",
        "content": "How do I create an alarm?",
        "created_at": "2025-01-12 10:00:00"
      },
      {
        "id": "msg-002",
        "role": "assistant",
        "content": "I can help you create a context alarm. What would you like to monitor?",
        "created_at": "2025-01-12 10:00:05"
      }
    ],
    "created_at": "2025-01-12 10:00:00",
    "updated_at": "2025-01-12 10:30:00"
  }
}
```

### PUT `/v1/conversations/:id/title`
**Purpose:** Update conversation title.

**Authentication Required:** Yes (Cookie)

**Request Body:**
```json
{
  "title": "string" // Required: New title
}
```

**Success Response (200 OK):**
```json
{
  "message": "Title updated successfully"
}
```

### DELETE `/v1/conversations/:id`
**Purpose:** Delete a conversation and all its messages.

**Authentication Required:** Yes (Cookie)

**Success Response (200 OK):**
```json
{
  "message": "Conversation deleted successfully"
}
```

### GET `/v1/conversations/search`
**Purpose:** Search conversations by content or title.

**Query Parameters:**
- `q` (required): Search query
- `limit` (optional, default: 10): Max results

**Success Response (200 OK):**

Example:
```json
{
  "results": [
    {
      "id": "conv-001",
      "title": "Alarm Setup Help",
      "created_at": "2025-01-12 10:00:00",
      "updated_at": "2025-01-12 10:30:00",
      "message_count": 8,
      "last_message_time": "2025-01-12 10:30:00"
    }
  ],
  "query": "alarm",
  "total": 1
}
```

---

## 👤 Profile/Settings Page

### 🎨 Design Layout

**Desktop (1200px+):**
```
┌─────────────────────────────────────────────────────────────┐
│ ☰ Context Alarm    [💎 PRO] or [⬆️ Upgrade]    👤 Profile │
├─────────────────────────────────────────────────────────────┤
│                                                             │
│  👤 Profile & Settings                                      │
│                                                             │
│  ┌─────────────────────────────────────────────────────┐   │
│  │ Profile Information                                 │   │
│  │ ┌─────────────────┬─────────────────────────────┐   │   │
│  │ │ First Name      │ John                        │   │   │
│  │ │ Last Name       │ Doe                         │   │   │
│  │ │ Email           │ john@example.com            │   │   │
│  │ │ Phone Number    │ +1 (555) 123-4567 ✅       │   │   │
│  │ └─────────────────┴─────────────────────────────┘   │   │
│  │ ┌─────────────────────────────────────────────────┐   │   │
│  │ │                Update Profile                   │   │   │
│  │ └─────────────────────────────────────────────────┘   │   │
│  └─────────────────────────────────────────────────────┘   │
│                                                             │
│  ┌─────────────────────────────────────────────────────┐   │
│  │ Phone Verification                                  │   │
│  │ Status: ✅ Verified | 🔴 Not Verified              │   │
│  │ ┌─────────────────────────────────────────────────┐   │   │
│  │ │          Verify Phone Number                    │   │   │
│  │ └─────────────────────────────────────────────────┘   │   │
│  └─────────────────────────────────────────────────────┘   │
│                                                             │
│  ┌─────────────────────────────────────────────────────┐   │
│  │ Notification Settings                               │   │
│  │ ✅ Email Notifications                             │   │
│  │ ❌ Push Notifications                              │   │
│  │ ❌ SMS Notifications                               │   │
│  │ ✅ Weekly Digest                                   │   │
│  └─────────────────────────────────────────────────────┘   │
│                                                             │
│  ┌─────────────────────────────────────────────────────┐   │
│  │ Danger Zone                                         │   │
│  │ ┌─────────────────────────────────────────────────┐   │   │
│  │ │ 🗑️ Delete Account (Permanent)                   │   │   │
│  │ └─────────────────────────────────────────────────┘   │   │
│  └─────────────────────────────────────────────────────┘   │
└─────────────────────────────────────────────────────────────┘
```

**Mobile (< 768px):**
```
┌─────────────────────┐
│ ☰ Profile      💎   │
├─────────────────────┤
│                     │
│ 👤 John Doe         │
│ john@example.com    │
│                     │
│ ┌─────────────────┐ │
│ │ Edit Profile    │ │
│ └─────────────────┘ │
│                     │
│ Phone Verification  │
│ ✅ +1 (555) ***-4567│
│ ┌─────────────────┐ │
│ │ Update Phone    │ │
│ └─────────────────┘ │
│                     │
│ Notifications       │
│ ✅ Email           │
│ ❌ Push            │
│ ❌ SMS             │
│ ✅ Weekly Digest   │
│                     │
│ ┌─────────────────┐ │
│ │ Save Settings   │ │
│ └─────────────────┘ │
│                     │
│ ─────────────────── │
│ 🗑️ Delete Account   │
└─────────────────────┘
```

### GET `/v1/users/profile`
**Purpose:** Get current user's profile information.

**Authentication Required:** Yes (Cookie)

**Success Response (200 OK):**

Example 1 - Complete Profile:
```json
{
  "id": "117797873568148975855",
  "first_name": "John",
  "last_name": "Doe",
  "email": "john.doe@example.com",
  "phone_number": "+15551234567",
  "phone_verified": true,
  "avatar": "",
  "created_at": "2025-01-01 00:00:00",
  "last_login": "",
  "pro_plan": true
}
```

Example 2 - Basic Profile:
```json
{
  "id": "117797873568148975855",
  "first_name": "Jane",
  "last_name": "Smith",
  "email": "jane.smith@example.com",
  "phone_number": "",
  "phone_verified": false,
  "avatar": "",
  "created_at": "2025-01-01 00:00:00",
  "last_login": "",
  "pro_plan": false
}
```

### PUT `/v1/users/profile`
**Purpose:** Update user profile information.

**Authentication Required:** Yes (Cookie)

**Request Body:**
```json
{
  "first_name": "string",    // Optional
  "last_name": "string",     // Optional
  "phone_number": "string"   // Optional
}
```

**Success Response (200 OK):**

Returns updated profile (same format as GET /users/profile)

**Error Responses:**

| Status | Error Code | Message | When |
|--------|------------|---------|------|
| 400 | - | "No fields to update" | Empty request body |
| 404 | NOT_FOUND | "User not found" | User doesn't exist |

### DELETE `/v1/users/account`
**Purpose:** Permanently delete user account and all associated data.

**Authentication Required:** Yes (Cookie)

**Success Response (200 OK):**
```json
{
  "message": "Account deleted successfully"
}
```

**Warning:** This action is irreversible and deletes:
- User profile
- All conversations and messages
- All context alarms
- Subscription data

### GET `/v1/users/notification-settings`
**Purpose:** Get user's notification preferences.

**Authentication Required:** Yes (Cookie)

**Success Response (200 OK):**

Example:
```json
{
  "emailNotifications": true,
  "pushNotifications": false,
  "smsNotifications": false,
  "weeklyDigest": true,
  "language": "en",
  "timezone": "UTC"
}
```

### PUT `/v1/users/notification-settings`
**Purpose:** Update notification preferences.

**Request Body:**
```json
{
  "emailNotifications": boolean,
  "pushNotifications": boolean,
  "smsNotifications": boolean,
  "weeklyDigest": boolean,
  "language": "string",
  "timezone": "string"
}
```

### Phone Verification Flow

#### GET `/v1/users/check-phone`
**Purpose:** Check if user has a phone number registered.

**Success Response (200 OK):**

Example - No phone:
```json
{
  "available": true,
  "message": "User does not have a phone number"
}
```

Example - Has phone:
```json
{
  "available": false,
  "message": "User has a phone number registered"
}
```

#### POST `/v1/users/send-otp`
**Purpose:** Send OTP code to phone number for verification.

**Request Body:**
```json
{
  "phone_number": "+15551234567" // Required: E.164 format
}
```

**Success Response (200 OK):**
```json
{
  "success": true,
  "message": "OTP sent successfully",
  "phone_number": "+15551234567"
}
```

**Error Responses:**

| Status | Error Code | Message | When |
|--------|------------|---------|------|
| 400 | VALIDATION | "Invalid phone number format" | Wrong format |
| 429 | RATE_LIMITED | "Too many OTP requests. Please try again later." | >3 attempts/hour |

#### POST `/v1/users/verify-otp`
**Purpose:** Verify OTP code and confirm phone number.

**Request Body:**
```json
{
  "phone_number": "+15551234567",
  "otp_code": "123456"
}
```

**Success Response (200 OK):**
```json
{
  "success": true,
  "message": "Phone number verified successfully",
  "phone_verified": true
}
```

**Error Responses:**

| Status | Error Code | Message | When |
|--------|------------|---------|------|
| 400 | BAD_REQUEST | "No OTP found for this phone number" | No OTP sent |
| 400 | BAD_REQUEST | "OTP has expired" | >10 minutes old |
| 400 | VALIDATION | "Invalid OTP code" | Wrong code |
| 400 | BAD_REQUEST | "OTP has already been used" | Already verified |

---

## 💎 Pro Plan Page

### 🎨 Design Layout

**Desktop (1200px+):**
```
┌─────────────────────────────────────────────────────────────┐
│ ☰ Context Alarm    [💎 PRO] or [⬆️ Upgrade]    👤 Profile │
├─────────────────────────────────────────────────────────────┤
│                                                             │
│                   💎 Context Alarm Pro                      │
│                                                             │
│         Unlock the full potential of smart notifications   │
│                                                             │
│  ┌─────────────────┬─────────────────────────────────────┐ │
│  │      FREE       │              PRO                    │ │
│  │                 │                                     │ │
│  │ ✅ 2 Alarms     │ ✅ 5 Concurrent Alarms            │ │
│  │ ✅ 48hr Duration│ ✅ 30-day Duration                 │ │
│  │ ✅ Basic Support│ ✅ Priority Support                │ │
│  │ ✅ Chat AI      │ ✅ Advanced Analytics              │ │
│  │                 │ ✅ Custom Integrations             │ │
│  │                 │ ✅ Phone Verification Skip         │ │
│  │                 │                                     │ │
│  │     $0/month    │        $9.99/month                 │ │
│  │                 │                                     │ │
│  │   Current Plan  │ ┌─────────────────────────────────┐ │ │
│  │                 │ │        Upgrade to Pro           │ │ │
│  │                 │ └─────────────────────────────────┘ │ │
│  └─────────────────┴─────────────────────────────────────┘ │
│                                                             │
│  ┌─────────────────────────────────────────────────────┐   │
│  │ 💳 Billing Information                              │   │
│  │ Next billing: February 13, 2025                    │   │
│  │ Status: Active                                      │   │
│  │ ┌─────────────────┬─────────────────────────────┐   │   │
│  │ │ Cancel Plan     │ Manage Billing              │   │   │
│  │ └─────────────────┴─────────────────────────────┘   │   │
│  └─────────────────────────────────────────────────────┘   │
└─────────────────────────────────────────────────────────────┘
```

**Mobile (< 768px):**
```
┌─────────────────────┐
│ ☰ Pro Plan    💎   │
├─────────────────────┤
│                     │
│ 💎 Context Alarm    │
│        Pro          │
│                     │
│ Unlock full         │
│ potential           │
│                     │
│ ┌─────────────────┐ │
│ │      FREE       │ │
│ │ ✅ 2 Alarms     │ │
│ │ ✅ 48hr Duration│ │
│ │ ✅ Basic Support│ │
│ │                 │ │
│ │   Current Plan  │ │
│ └─────────────────┘ │
│                     │
│ ┌─────────────────┐ │
│ │      PRO        │ │
│ │ ✅ 5 Alarms     │ │
│ │ ✅ 30d Duration │ │
│ │ ✅ Priority     │ │
│ │ ✅ Analytics    │ │
│ │                 │ │
│ │ $9.99/month     │ │
│ │ ┌─────────────┐ │ │
│ │ │ Upgrade Now │ │ │
│ │ └─────────────┘ │ │
│ └─────────────────┘ │
│                     │
│ Billing: Feb 13     │
│ Status: Active      │
│ ┌─────────────────┐ │
│ │ Manage Billing  │ │
│ └─────────────────┘ │
└─────────────────────┘
```

### 💎 Pro Plan Logic & Features

```javascript
const ProPlanPage = () => {
  const { user } = useAuth();
  const [subscriptionStatus, setSubscriptionStatus] = useState(null);
  
  useEffect(() => {
    // Fetch current subscription status
    fetchSubscriptionStatus();
  }, []);
  
  const handleUpgrade = async () => {
    const session = await api.post('/stripe/create-checkout-session', {
      success_url: `${window.location.origin}/pro-plan?success=true`,
      cancel_url: `${window.location.origin}/pro-plan?cancelled=true`
    });
    
    // Redirect to Stripe Checkout
    window.location.href = session.data.checkout_url;
  };
  
  const handleCancel = async () => {
    if (confirm('Are you sure you want to cancel your Pro subscription?')) {
      await api.post('/stripe/cancel-subscription');
      // Refresh status
      fetchSubscriptionStatus();
    }
  };
  
  return (
    <div className="pro-plan-page">
      {user.pro_plan ? (
        <ProUserView 
          subscription={subscriptionStatus}
          onCancel={handleCancel}
        />
      ) : (
        <FreeUserView 
          onUpgrade={handleUpgrade}
        />
      )}
    </div>
  );
};

// Feature comparison component
const FeatureComparison = () => (
  <div className="feature-grid">
    <div className="feature-column free">
      <h3>Free</h3>
      <ul>
        <li>✅ 2 concurrent alarms</li>
        <li>✅ 48-hour duration</li>
        <li>✅ Basic chat support</li>
        <li>✅ Core integrations</li>
        <li>❌ Advanced analytics</li>
        <li>❌ Priority support</li>
        <li>❌ Skip phone verification</li>
      </ul>
    </div>
    
    <div className="feature-column pro">
      <h3>Pro - $9.99/month</h3>
      <ul>
        <li>✅ 5 concurrent alarms</li>
        <li>✅ 30-day duration</li>
        <li>✅ Priority chat support</li>
        <li>✅ All integrations</li>
        <li>✅ Advanced analytics</li>
        <li>✅ Priority support</li>
        <li>✅ Skip phone verification</li>
      </ul>
      <button onClick={handleUpgrade}>
        Upgrade to Pro
      </button>
    </div>
  </div>
);
```

### 🔄 Subscription Status States

- **Free User**: Show upgrade button and feature comparison
- **Pro User (Active)**: Show current plan details and cancel option
- **Pro User (Cancelled)**: Show reactivation option with end date
- **Pro User (Past Due)**: Show payment update prompt

### GET `/v1/stripe/pricing`
**Purpose:** Get current pricing information for pro plan.

**Authentication Required:** No

**Success Response (200 OK):**

Example:
```json
{
  "success": true,
  "data": {
    "pro_plan": {
      "price": 9.99,
      "currency": "USD",
      "interval": "month",
      "features": [
        "5 concurrent alarms (vs 2 for free)",
        "30-day alarm duration (vs 48 hours)",
        "Priority support",
        "Advanced analytics"
      ]
    }
  }
}
```

### POST `/v1/stripe/create-checkout-session`
**Purpose:** Create Stripe checkout session for pro plan subscription.

**Authentication Required:** Yes (Cookie)

**Request Body:**
```json
{
  "success_url": "https://app.contextalarm.com/success",  // Required
  "cancel_url": "https://app.contextalarm.com/cancel"     // Required
}
```

**Success Response (200 OK):**

Example:
```json
{
  "success": true,
  "data": {
    "session_id": "cs_test_abc123",
    "checkout_url": "https://checkout.stripe.com/pay/cs_test_abc123"
  }
}
```

**Frontend Implementation:**
```javascript
// Redirect to Stripe Checkout
window.location.href = response.data.checkout_url;
```

### GET `/v1/stripe/subscription-status`
**Purpose:** Get current subscription status for user.

**Authentication Required:** Yes (Cookie)

**Success Response (200 OK):**

Example - Active Subscription:
```json
{
  "success": true,
  "data": {
    "has_subscription": true,
    "status": "active",
    "current_period_end": "2025-02-13T17:00:00Z",
    "cancel_at_period_end": false,
    "plan": {
      "name": "Pro Plan",
      "amount": 999,
      "currency": "usd",
      "interval": "month"
    }
  }
}
```

Example - No Subscription:
```json
{
  "success": true,
  "data": {
    "has_subscription": false,
    "status": "none"
  }
}
```

### POST `/v1/stripe/cancel-subscription`
**Purpose:** Cancel pro plan subscription at end of billing period.

**Authentication Required:** Yes (Cookie)

**Success Response (200 OK):**
```json
{
  "success": true,
  "message": "Subscription cancelled successfully. You will continue to have access until the end of your billing period.",
  "data": {
    "cancel_at": "2025-02-13T17:00:00Z",
    "status": "active"
  }
}
```

### POST `/v1/stripe/resume-subscription`
**Purpose:** Resume a cancelled subscription before it expires.

**Authentication Required:** Yes (Cookie)

**Success Response (200 OK):**
```json
{
  "success": true,
  "message": "Subscription resumed successfully. Billing will resume at the next period.",
  "data": {
    "status": "active",
    "cancel_at_period_end": false
  }
}
```

---

## ⏰ Alarms Page

### 🎨 Design Layout

**Desktop (1200px+):**
```
┌─────────────────────────────────────────────────────────────┐
│ ☰ Context Alarm    [💎 PRO] or [⬆️ Upgrade]    👤 Profile │
├─────────────────────────────────────────────────────────────┤
│                                                             │
│  ⏰ Context Alarms                    ┌─────────────────┐   │
│                                       │ ➕ New Alarm   │   │
│  ┌─────────────────────────────────┐   └─────────────────┘   │
│  │ 🔍 Search alarms...             │                         │
│  └─────────────────────────────────┘                         │
│                                                             │
│  Filters: [All] [Active] [Inactive]  Sort: [Newest First]  │
│                                                             │
│  ┌─────────────────────────────────────────────────────┐   │
│  │ ✅ Daily Standup                            [•••]   │   │
│  │ Alert for daily standup meetings                    │   │
│  │ Context: Slack | Condition: contains:standup       │   │
│  │ Created: Jan 10, 2025 | Last checked: 2 min ago    │   │
│  └─────────────────────────────────────────────────────┘   │
│                                                             │
│  ┌─────────────────────────────────────────────────────┐   │
│  │ 🔴 Code Review Requests                     [•••]   │   │
│  │ Notify when PR needs review                         │   │
│  │ Context: GitHub | Condition: requested-reviewer:@me│   │
│  │ Created: Jan 8, 2025 | Inactive                     │   │
│  └─────────────────────────────────────────────────────┘   │
│                                                             │
│  ┌─────────────────────────────────────────────────────┐   │
│  │ ✅ Customer Support                         [•••]   │   │
│  │ High priority support tickets                       │   │
│  │ Context: Zendesk | Condition: priority:urgent      │   │
│  │ Created: Jan 5, 2025 | Last checked: 1 hr ago      │   │
│  └─────────────────────────────────────────────────────┘   │
│                                                             │
│  ┌─────────────────────────────────────────────────────┐   │
│  │ Bulk Actions: [✓] Select All [Activate] [Delete]   │   │
│  └─────────────────────────────────────────────────────┘   │
└─────────────────────────────────────────────────────────────┘
```

**Mobile (< 768px):**
```
┌─────────────────────┐
│ ☰ Alarms       💎  │
├─────────────────────┤
│ ┌─────────────────┐ │
│ │ 🔍 Search...    │ │
│ └─────────────────┘ │
│                     │
│ [All][Active][Off]  │
│                     │
│ ┌─────────────────┐ │
│ │ ➕ New Alarm    │ │
│ └─────────────────┘ │
│                     │
│ ┌─────────────────┐ │
│ │ ✅ Daily Standup│ │
│ │ Slack meetings  │ │
│ │ 2 min ago       │ │
│ │           [•••] │ │
│ └─────────────────┘ │
│                     │
│ ┌─────────────────┐ │
│ │ 🔴 Code Review  │ │
│ │ GitHub PRs      │ │
│ │ Inactive        │ │
│ │           [•••] │ │
│ └─────────────────┘ │
│                     │
│ ┌─────────────────┐ │
│ │ ✅ Support      │ │
│ │ Zendesk urgent  │ │
│ │ 1 hr ago        │ │
│ │           [•••] │ │
│ └─────────────────┘ │
└─────────────────────┘
```

**Alarm Creation Modal (Desktop & Mobile):**
```
┌─────────────────────────────────────┐
│           ➕ Create New Alarm       │
├─────────────────────────────────────┤
│                                     │
│ Title *                             │
│ ┌─────────────────────────────────┐ │
│ │ Daily Standup Reminder         │ │
│ └─────────────────────────────────┘ │
│                                     │
│ Description *                       │
│ ┌─────────────────────────────────┐ │
│ │ Alert when standup meeting is   │ │
│ │ mentioned in Slack              │ │
│ └─────────────────────────────────┘ │
│                                     │
│ Context *                           │
│ ┌─────────────────────────────────┐ │
│ │ Slack ▼                         │ │
│ └─────────────────────────────────┘ │
│                                     │
│ Condition *                         │
│ ┌─────────────────────────────────┐ │
│ │ contains:standup OR daily       │ │
│ └─────────────────────────────────┘ │
│                                     │
│ Duration (Optional)                 │
│ ┌───────────────┬─────────────────┐ │
│ │ Start Time    │ End Time        │ │
│ │ 2025-01-15    │ 2025-01-16      │ │
│ │ 09:00         │ 17:00           │ │
│ └───────────────┴─────────────────┘ │
│                                     │
│ ☑️ Activate immediately             │
│                                     │
│ ┌─────────────┬─────────────────┐   │
│ │   Cancel    │   Create Alarm  │   │
│ └─────────────┴─────────────────┘   │
└─────────────────────────────────────┘
```

### 🔧 Alarms Management Features

```javascript
const AlarmsPage = () => {
  const [alarms, setAlarms] = useState([]);
  const [selectedAlarms, setSelectedAlarms] = useState([]);
  const [filters, setFilters] = useState({
    search: '',
    status: 'all', // all, active, inactive
    sort: 'created_at',
    order: 'desc'
  });
  
  // Pro plan limits
  const { user } = useAuth();
  const maxAlarms = user.pro_plan ? 5 : 2;
  const activeCount = alarms.filter(a => a.active).length;
  
  const canCreateAlarm = activeCount < maxAlarms;
  
  return (
    <div className="alarms-page">
      <AlarmHeader 
        onCreateAlarm={() => setShowCreateModal(true)}
        canCreate={canCreateAlarm}
        activeCount={activeCount}
        maxAlarms={maxAlarms}
      />
      
      <AlarmFilters 
        filters={filters}
        onChange={setFilters}
      />
      
      <AlarmList 
        alarms={filteredAlarms}
        selectedAlarms={selectedAlarms}
        onSelect={setSelectedAlarms}
        onToggleStatus={handleToggleStatus}
        onEdit={handleEditAlarm}
        onDelete={handleDeleteAlarm}
      />
      
      <BulkActions 
        selectedAlarms={selectedAlarms}
        onBulkAction={handleBulkAction}
      />
    </div>
  );
};

// Pro plan limit warnings
const AlarmLimitWarning = ({ user, activeCount, maxAlarms }) => {
  if (activeCount >= maxAlarms) {
    return (
      <div className="warning-banner">
        ⚠️ {user.pro_plan ? 'Pro' : 'Free'} plan limit reached: {activeCount}/{maxAlarms} active alarms.
        {!user.pro_plan && (
          <button onClick={() => router.push('/pro-plan')}>
            Upgrade for more alarms
          </button>
        )}
      </div>
    );
  }
  
  return null;
};

// Alarm card component
const AlarmCard = ({ alarm, onToggle, onEdit, onDelete, isSelected, onSelect }) => (
  <div className={`alarm-card ${alarm.active ? 'active' : 'inactive'}`}>
    <div className="alarm-header">
      <input 
        type="checkbox" 
        checked={isSelected}
        onChange={onSelect}
      />
      <span className={`status-indicator ${alarm.active ? 'green' : 'red'}`}>
        {alarm.active ? '✅' : '🔴'}
      </span>
      <h3>{alarm.title}</h3>
      <button className="menu-button" onClick={() => showAlarmMenu(alarm.id)}>
        •••
      </button>
    </div>
    
    <p className="alarm-description">{alarm.description}</p>
    
    <div className="alarm-meta">
      <span>Context: {alarm.context}</span>
      <span>Condition: {alarm.condition}</span>
    </div>
    
    <div className="alarm-footer">
      <span>Created: {formatDate(alarm.created_at)}</span>
      {alarm.last_checked && (
        <span>Last checked: {formatRelativeTime(alarm.last_checked)}</span>
      )}
    </div>
    
    <div className="alarm-actions">
      <button onClick={() => onToggle(alarm.id, !alarm.active)}>
        {alarm.active ? 'Deactivate' : 'Activate'}
      </button>
      <button onClick={() => onEdit(alarm)}>Edit</button>
      <button onClick={() => onDelete(alarm.id)} className="danger">
        Delete
      </button>
    </div>
  </div>
);
```

### 📱 Mobile-Specific Features

- **Swipe Actions**: Swipe left on alarm cards for quick actions
- **Pull to Refresh**: Update alarm status and last checked times
- **Floating Action Button**: Quick access to create new alarm
- **Collapsible Filters**: Save screen space on mobile
- **Haptic Feedback**: For toggle actions and confirmations

### GET `/v1/context-alarms`
**Purpose:** List and search user's context alarms with filtering options.

**Authentication Required:** Yes (Cookie)

**Query Parameters:**
- `search` (optional): Search in title, description, context
- `status` (optional): "active" or "inactive"
- `sort` (optional, default: "created_at"): "title", "created_at", "updated_at"
- `order` (optional, default: "desc"): "asc" or "desc"
- `limit` (optional, default: 100): Max results

**Success Response (200 OK):**

Example 1 - Multiple Alarms:
```json
{
  "alarms": [
    {
      "id": "alarm-001",
      "user_id": "user@example.com",
      "title": "Daily Standup",
      "description": "Alert for daily standup meetings",
      "context": "slack",
      "condition": "channel:#general AND (standup OR daily)",
      "time_window": "weekdays 9-10am",
      "start_time": "2025-01-13 09:00:00",
      "end_time": "2025-01-13 10:00:00",
      "active": true,
      "last_checked": "2025-01-13 09:45:00",
      "created_at": "2025-01-10 08:00:00",
      "updated_at": "2025-01-13 09:45:00"
    },
    {
      "id": "alarm-002",
      "user_id": "user@example.com",
      "title": "Code Review Requests",
      "description": "Notify when PR needs review",
      "context": "github",
      "condition": "requested-reviewer:@me",
      "time_window": "",
      "start_time": null,
      "end_time": null,
      "active": false,
      "last_checked": null,
      "created_at": "2025-01-08 14:00:00",
      "updated_at": "2025-01-08 14:00:00"
    }
  ],
  "total": 2
}
```

Example 2 - Empty:
```json
{
  "alarms": [],
  "total": 0
}
```

### POST `/v1/context-alarms`
**Purpose:** Create a new context alarm.

**Authentication Required:** Yes (Cookie)

**Request Body:**
```json
{
  "title": "string",         // Required: Alarm name
  "description": "string",   // Required: Detailed description
  "context": "string",       // Required: Context/source (e.g., "slack", "email")
  "condition": "string",     // Required: Trigger condition
  "time_window": "string",   // Optional: Legacy time window
  "start_time": "string",    // Optional: "YYYY-MM-DD HH:MM:SS"
  "end_time": "string",      // Optional: "YYYY-MM-DD HH:MM:SS"
  "active": boolean          // Required: Enable immediately?
}
```

**Success Response (201 Created):**

Example:
```json
{
  "id": "alarm-003",
  "user_id": "user@example.com",
  "title": "Customer Support Escalation",
  "description": "Alert on high-priority support tickets",
  "context": "zendesk",
  "condition": "priority:urgent OR priority:high",
  "time_window": "",
  "start_time": "2025-01-13 08:00:00",
  "end_time": "2025-01-14 18:00:00",
  "active": true,
  "created_at": "2025-01-13 17:30:00",
  "updated_at": "2025-01-13 17:30:00"
}
```

**Error Responses:**

| Status | Error Code | Message | When |
|--------|------------|---------|------|
| 400 | BAD_REQUEST | "Invalid request" | Missing required fields |
| 400 | VALIDATION | "Invalid start_time format. Use: YYYY-MM-DD HH:MM:SS" | Wrong datetime format |
| 403 | PRO_PLAN_REQUIRED | "Free users can have maximum 2 concurrent active alarms. Upgrade to pro for more alarms" | Limit exceeded |
| 403 | PRO_PLAN_REQUIRED | "Free users can set alarms for maximum 48 hours duration. Upgrade to pro for longer durations" | Duration >48h for free user |

### GET `/v1/context-alarms/:id`
**Purpose:** Get details of a specific alarm.

**Authentication Required:** Yes (Cookie)

**Success Response (200 OK):**

Returns single alarm object (same format as list)

**Error Responses:**

| Status | Error Code | Message | When |
|--------|------------|---------|------|
| 404 | NOT_FOUND | "Context alarm not found" | Alarm doesn't exist or not owned by user |

### PUT `/v1/context-alarms/:id`
**Purpose:** Update alarm properties.

**Authentication Required:** Yes (Cookie)

**Request Body:** (all fields optional)
```json
{
  "title": "string",
  "description": "string",
  "context": "string",
  "condition": "string",
  "time_window": "string",
  "start_time": "string",
  "end_time": "string"
}
```

**Success Response (200 OK):**

Returns updated alarm object

### PUT `/v1/context-alarms/:id/status`
**Purpose:** Toggle alarm active/inactive status.

**Authentication Required:** Yes (Cookie)

**Request Body:**
```json
{
  "active": boolean
}
```

**Success Response (200 OK):**
```json
{
  "message": "Alarm status updated successfully"
}
```

### DELETE `/v1/context-alarms/:id`
**Purpose:** Permanently delete an alarm.

**Authentication Required:** Yes (Cookie)

**Success Response (200 OK):**
```json
{
  "message": "Context alarm deleted successfully"
}
```

### POST `/v1/context-alarms/bulk-update`
**Purpose:** Perform bulk operations on multiple alarms.

**Authentication Required:** Yes (Cookie)

**Request Body:**
```json
{
  "alarm_ids": ["alarm-001", "alarm-002"],  // Required: Array of alarm IDs
  "action": "string"  // Required: "activate", "deactivate", or "delete"
}
```

**Success Response (200 OK):**

Example:
```json
{
  "message": "Bulk deactivate completed successfully",
  "affected_count": 2
}
```

**Error Responses:**

| Status | Error Code | Message | When |
|--------|------------|---------|------|
| 400 | BAD_REQUEST | "No alarm IDs provided" | Empty array |
| 400 | BAD_REQUEST | "Invalid action. Must be 'activate', 'deactivate', or 'delete'" | Wrong action |

---

## 🔑 Common Error Codes

All endpoints may return these common errors:

| Status | Error Code | Message | When |
|--------|------------|---------|------|
| 401 | AUTH_REQUIRED | "Authentication cookie missing" | No cookie sent |
| 401 | AUTH_REQUIRED | "Authentication token expired" | JWT expired |
| 401 | AUTH_REQUIRED | "Invalid authentication token" | Malformed/invalid JWT |
| 500 | SERVER_ERROR | "Internal server error" | Unexpected server error |
| 500 | SERVER_ERROR | "Database connection failed" | Database unavailable |

## 🍪 Authentication Flow

1. **Initial Login:**
   - User clicks "Sign in with Google"
   - Frontend receives Google ID token
   - POST to `/v1/signuporlogin` with token
   - Server validates and returns JWT cookie
   - Cookie automatically included in subsequent requests

2. **Session Management:**
   - Cookies expire after 24 hours
   - Frontend should handle 401 responses by redirecting to login
   - No refresh token mechanism - user must re-authenticate

3. **Logout:**
   - Clear cookie client-side
   - Optionally call account endpoints to clean up

## 🎯 Complete User Experience Flow

### 🚀 New User Journey
```
Landing Page
     ↓ (Google OAuth)
Phone Verification Page
     ↓ (OTP Success)
Chat Interface (Main App)
     ↓ (Navigation)
Dashboard/Profile/Alarms/Pro Plan
```

### 🔄 Returning User Journey
```
Landing Page
     ↓ (Auto-login if cookie valid)
Chat Interface (Main App)
     ↓ (Continue conversations)
All Features Available
```

### 📱 Mobile-First Design Principles

1. **Touch-Friendly**: 44px minimum touch targets
2. **Thumb-Friendly**: Important actions within thumb reach
3. **Swipe Navigation**: Intuitive gesture controls
4. **Bottom Navigation**: Primary actions at bottom
5. **Minimal Typing**: Voice input and smart suggestions
6. **Offline Indicators**: Show connection status
7. **Loading States**: Skeleton screens and progress indicators

### 💎 Pro Plan Integration

```javascript
// Pro status component used across all pages
const ProStatus = ({ user }) => {
  if (user.pro_plan) {
    return (
      <div className="pro-badge">
        <span className="diamond">💎</span>
        <span>PRO</span>
      </div>
    );
  }
  
  return (
    <button 
      onClick={() => router.push('/pro-plan')}
      className="upgrade-button"
    >
      <span>⬆️</span>
      <span>Upgrade</span>
    </button>
  );
};

// Feature gates throughout the app
const useFeatureGate = (feature) => {
  const { user } = useAuth();
  
  const features = {
    'unlimited_alarms': user.pro_plan,
    'extended_duration': user.pro_plan,
    'skip_phone_verification': user.pro_plan,
    'advanced_analytics': user.pro_plan,
    'priority_support': user.pro_plan
  };
  
  return {
    hasAccess: features[feature] || false,
    showUpgrade: !features[feature]
  };
};
```

### 🔒 Phone Verification Enforcement

```javascript
// Route guard component
const PhoneVerificationGuard = ({ children }) => {
  const { user } = useAuth();
  
  if (!user.phone_verified && !user.pro_plan) {
    return (
      <div className="verification-required">
        <h2>📱 Phone Verification Required</h2>
        <p>Please verify your phone number to continue using Context Alarm.</p>
        <button onClick={() => router.push('/verify-phone')}>
          Verify Phone Number
        </button>
        {user.pro_plan && (
          <button onClick={skipVerification}>
            Skip (Pro Feature)
          </button>
        )}
      </div>
    );
  }
  
  return children;
};

// Apply to all protected routes
const ProtectedRoute = ({ component: Component, ...props }) => (
  <PhoneVerificationGuard>
    <Component {...props} />
  </PhoneVerificationGuard>
);
```

### 🎨 Design System Guidelines

#### Colors
- **Primary**: Blue (#3B82F6) for actions and links
- **Success**: Green (#10B981) for active alarms and success states
- **Warning**: Yellow (#F59E0B) for warnings and pending states  
- **Danger**: Red (#EF4444) for inactive alarms and destructive actions
- **Pro**: Purple gradient (#8B5CF6 to #EC4899) for pro features

#### Typography
- **Headings**: System font stack (SF Pro, Segoe UI, Roboto)
- **Body**: Same system fonts for consistency
- **Code**: Monospace for conditions and technical content

#### Spacing
- **Base unit**: 4px (0.25rem)
- **Component spacing**: 16px (1rem)
- **Section spacing**: 32px (2rem)
- **Page margins**: 24px (1.5rem) mobile, 48px (3rem) desktop

#### Components
- **Buttons**: Rounded corners (8px), clear focus states
- **Cards**: Subtle shadows, 12px border radius
- **Inputs**: Consistent styling, validation states
- **Modals**: Centered, backdrop blur, escape to close

## 📝 Frontend Best Practices

1. **Error Handling:**
```javascript
try {
  const response = await fetch(`${API_BASE}/v1/endpoint`, {
    credentials: 'include', // Important for cookies
    headers: {
      'Content-Type': 'application/json'
    }
  });
  
  if (!response.ok) {
    const error = await response.json();
    if (response.status === 401) {
      // Redirect to login
      window.location.href = '/login';
    }
    throw new Error(error.error || 'Request failed');
  }
  
  return await response.json();
} catch (error) {
  console.error('API Error:', error);
  // Show user-friendly error message
}
```

2. **Loading States:**
   - Show skeletons/spinners during API calls
   - Disable buttons during submission
   - Optimistic updates for better UX

3. **Caching:**
   - Cache user profile and settings
   - Invalidate cache on updates
   - Use React Query or SWR for automatic cache management

4. **Rate Limiting:**
   - Implement debouncing for search endpoints
   - Throttle rapid API calls
   - Show appropriate messages for 429 errors

5. **Pro Plan Features:**
   - Check `pro_plan` flag in profile
   - Conditionally show/hide features
   - Show upgrade prompts for limited features

## 🚀 Quick Start Examples

### React Hook for API Calls:
```javascript
const useAPI = () => {
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState(null);

  const apiCall = async (endpoint, options = {}) => {
    setLoading(true);
    setError(null);
    
    try {
      const response = await fetch(`https://api.contextalarm.com/v1${endpoint}`, {
        credentials: 'include',
        headers: {
          'Content-Type': 'application/json',
          ...options.headers
        },
        ...options
      });

      if (!response.ok) {
        const errorData = await response.json();
        throw new Error(errorData.error || `HTTP ${response.status}`);
      }

      return await response.json();
    } catch (err) {
      setError(err.message);
      throw err;
    } finally {
      setLoading(false);
    }
  };

  return { apiCall, loading, error };
};
```

### TypeScript Types:
```typescript
interface User {
  id: string;
  first_name: string;
  last_name: string;
  email: string;
  phone_number?: string;
  phone_verified: boolean;
  pro_plan: boolean;
}

interface Conversation {
  id: string;
  user_id: string;
  title: string;
  created_at: string;
  updated_at: string;
}

interface ContextAlarm {
  id: string;
  user_id: string;
  title: string;
  description: string;
  context: string;
  condition: string;
  time_window?: string;
  start_time?: string;
  end_time?: string;
  active: boolean;
  last_checked?: string;
  created_at: string;
  updated_at: string;
}

interface ChatMessage {
  id: string;
  role: 'user' | 'assistant';
  content: string;
  created_at: string;
}
```

---

## 📞 Support

For API issues or questions:
- Email: support@contextalarm.com
- Documentation: https://docs.contextalarm.com
- Status Page: https://status.contextalarm.com
