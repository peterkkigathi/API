# 🗄️ Context Alarm API - Database Structure Documentation

## 📋 Table of Contents
1. [Overview](#overview)
2. [Database Configuration](#database-configuration)
3. [Table Structures](#table-structures)
4. [Relationships](#relationships)
5. [Data Examples](#data-examples)
6. [Indexes & Performance](#indexes--performance)
7. [Backup & Maintenance](#backup--maintenance)

---

## 🔍 Overview

The Context Alarm API uses a **MySQL database** hosted on Azure Cloud with **Redis caching** for enhanced performance. The database follows a relational design with proper foreign key constraints and cascading deletes for data integrity.

### Technology Stack
- **Primary Database**: MySQL 8.0+ (Azure MySQL)
- **Cache Layer**: Redis (Azure Redis Cache)
- **Driver**: Go `database/sql` with MySQL driver
- **Connection Pooling**: Built-in Go SQL connection pooling

---

## ⚙️ Database Configuration

### Environment Variables
```bash
DB_HOST=your-azure-mysql-host.mysql.database.azure.com
DB_PORT=3306
DB_USER=your_username
DB_PASSWORD=your_password
DB_NAME=contextalarm_db

REDIS_HOST=your-redis-cache.redis.cache.windows.net
REDIS_PORT=6380
REDIS_PASSWORD=your_redis_password
```

### Connection String Format
```go
dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true&tls=skip-verify",
    dbUser, dbPassword, dbHost, dbPort, dbName)
```

---

## 📊 Table Structures

### 1. Users Table
**Primary table for user authentication and profile information**

```sql
CREATE TABLE users (
    first_name VARCHAR(255),
    last_name VARCHAR(255),
    email VARCHAR(255) UNIQUE NOT NULL PRIMARY KEY,
    unique_id VARCHAR(255),
    phone_number VARCHAR(20),
    phone_verified BOOLEAN DEFAULT FALSE,
    verification_attempts INT DEFAULT 0,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
);
```

**Field Descriptions:**
- `email`: Primary key, must be unique (Google OAuth email)
- `unique_id`: Google OAuth unique identifier (JTI claim)
- `phone_number`: International format with country code (+1234567890)
- `phone_verified`: Whether phone number has been verified via OTP
- `verification_attempts`: Counter for failed OTP verification attempts

### 2. OTP Codes Table
**Stores One-Time Password codes for phone verification**

```sql
CREATE TABLE otp_codes (
    id INT AUTO_INCREMENT PRIMARY KEY,
    user_email VARCHAR(255) NOT NULL,
    phone_number VARCHAR(20) NOT NULL,
    otp_code VARCHAR(6) NOT NULL,
    verified BOOLEAN DEFAULT FALSE,
    expires_at TIMESTAMP NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (user_email) REFERENCES users(email) ON DELETE CASCADE
);
```

**Field Descriptions:**
- `otp_code`: 6-digit numeric code sent via SMS
- `verified`: Marks if OTP has been successfully used
- `expires_at`: OTP expiration time (10 minutes from creation)
- Rate limiting: Max 3 OTP requests per hour per phone number

### 3. Conversations Table
**Stores chat conversation metadata**

```sql
CREATE TABLE conversations (
    id VARCHAR(36) PRIMARY KEY,
    user_id VARCHAR(255) NOT NULL,
    title VARCHAR(255) NOT NULL DEFAULT 'New Chat',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    FOREIGN KEY (user_id) REFERENCES users(email) ON DELETE CASCADE
);
```

**Field Descriptions:**
- `id`: UUID format (36 character string)
- `user_id`: References users.email
- `title`: User-defined conversation title

### 4. Messages Table
**Stores individual chat messages**

```sql
CREATE TABLE messages (
    id VARCHAR(36) PRIMARY KEY,
    conversation_id VARCHAR(36) NOT NULL,
    role ENUM('user', 'assistant') NOT NULL,
    content TEXT NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (conversation_id) REFERENCES conversations(id) ON DELETE CASCADE
);
```

**Field Descriptions:**
- `id`: UUID format
- `role`: Either 'user' (human message) or 'assistant' (AI response)
- `content`: Message text content

### 5. Context Alarms Table
**Main table for alarm configurations**

```sql
CREATE TABLE context_alarms (
    id VARCHAR(50) PRIMARY KEY,
    user_id VARCHAR(255) NOT NULL,
    title VARCHAR(255) NOT NULL,
    description TEXT NOT NULL,
    context_data TEXT NOT NULL,
    condition_data TEXT NOT NULL,
    time_window VARCHAR(255),
    active BOOLEAN DEFAULT TRUE,
    last_checked TIMESTAMP NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    FOREIGN KEY (user_id) REFERENCES users(email) ON DELETE CASCADE
);
```

**Field Descriptions:**
- `context_data`: JSON string containing alarm context information
- `condition_data`: JSON string with trigger conditions
- `time_window`: When alarm should be active (e.g., "9AM-5PM", "weekdays")
- `active`: Whether alarm is currently enabled
- `last_checked`: Timestamp of last condition check

### 6. Alarm Check Logs Table
**Audit trail for alarm executions**

```sql
CREATE TABLE alarm_check_logs (
    id VARCHAR(50) PRIMARY KEY,
    alarm_id VARCHAR(50) NOT NULL,
    check_time TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    status ENUM('pending', 'checking', 'met', 'not_met', 'error') NOT NULL,
    result_data TEXT,
    error_message TEXT,
    FOREIGN KEY (alarm_id) REFERENCES context_alarms(id) ON DELETE CASCADE
);
```

**Field Descriptions:**
- `status`: Current state of alarm check
- `result_data`: JSON with check results
- `error_message`: Error details if status is 'error'

### 7. Notification Settings Table
**User notification preferences**

```sql
CREATE TABLE notification_settings (
    user_id VARCHAR(255) PRIMARY KEY,
    email_notifications BOOLEAN DEFAULT TRUE,
    push_notifications BOOLEAN DEFAULT FALSE,
    sms_notifications BOOLEAN DEFAULT FALSE,
    weekly_digest BOOLEAN DEFAULT TRUE,
    language VARCHAR(10) DEFAULT 'en',
    timezone VARCHAR(50) DEFAULT 'UTC',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    FOREIGN KEY (user_id) REFERENCES users(email) ON DELETE CASCADE
);
```

---

## 🔗 Relationships

### Entity Relationship Diagram
```
users (1) -----> (M) conversations -----> (M) messages
  |                                          
  +-----> (M) context_alarms -----> (M) alarm_check_logs
  |
  +-----> (M) otp_codes
  |
  +-----> (1) notification_settings
```

### Foreign Key Constraints
1. **conversations.user_id** → users.email (CASCADE DELETE)
2. **messages.conversation_id** → conversations.id (CASCADE DELETE)
3. **context_alarms.user_id** → users.email (CASCADE DELETE)
4. **alarm_check_logs.alarm_id** → context_alarms.id (CASCADE DELETE)
5. **otp_codes.user_email** → users.email (CASCADE DELETE)
6. **notification_settings.user_id** → users.email (CASCADE DELETE)

---

## 📝 Data Examples

### Sample User Record
```sql
INSERT INTO users VALUES (
    'John',
    'Doe', 
    'john.doe@example.com',
    'google_unique_id_123456',
    '+1234567890',
    TRUE,
    0,
    '2025-01-15 10:30:00',
    '2025-01-15 10:30:00'
);
```

### Sample OTP Record
```sql
INSERT INTO otp_codes VALUES (
    1,
    'john.doe@example.com',
    '+1234567890',
    '123456',
    FALSE,
    '2025-01-15 11:00:00',
    '2025-01-15 10:50:00'
);
```

### Sample Conversation & Messages
```sql
-- Conversation
INSERT INTO conversations VALUES (
    'conv-uuid-12345',
    'john.doe@example.com',
    'Weather Alarm Setup',
    '2025-01-15 11:00:00',
    '2025-01-15 11:00:00'
);

-- Messages
INSERT INTO messages VALUES (
    'msg-uuid-001',
    'conv-uuid-12345',
    'user',
    'Create an alarm for when it rains',
    '2025-01-15 11:01:00'
);

INSERT INTO messages VALUES (
    'msg-uuid-002',
    'conv-uuid-12345',
    'assistant',
    'I can help you create a weather alarm. What location should I monitor?',
    '2025-01-15 11:01:30'
);
```

### Sample Context Alarm
```sql
INSERT INTO context_alarms VALUES (
    'alarm-12345',
    'john.doe@example.com',
    'Rain Alert for NYC',
    'Notify when it starts raining in New York City',
    '{"location": "New York City", "weather_condition": "rain"}',
    '{"precipitation_probability": ">70%", "trigger_on": "start"}',
    '6AM-10PM',
    TRUE,
    NULL,
    '2025-01-15 11:05:00',
    '2025-01-15 11:05:00'
);
```

### Sample Alarm Check Log
```sql
INSERT INTO alarm_check_logs VALUES (
    'log-67890',
    'alarm-12345',
    '2025-01-15 12:00:00',
    'not_met',
    '{"precipitation_probability": "15%", "weather": "clear"}',
    NULL
);
```

### Sample Notification Settings
```sql
INSERT INTO notification_settings VALUES (
    'john.doe@example.com',
    TRUE,
    FALSE,
    TRUE,
    TRUE,
    'en',
    'America/New_York',
    '2025-01-15 10:30:00',
    '2025-01-15 10:30:00'
);
```

---

## 🚀 Performance & Optimization

### Recommended Indexes
```sql
-- Users table
CREATE INDEX idx_users_unique_id ON users(unique_id);
CREATE INDEX idx_users_phone_number ON users(phone_number);

-- OTP codes table
CREATE INDEX idx_otp_user_phone ON otp_codes(user_email, phone_number);
CREATE INDEX idx_otp_expires_at ON otp_codes(expires_at);

-- Conversations table
CREATE INDEX idx_conversations_user_id ON conversations(user_id);
CREATE INDEX idx_conversations_created_at ON conversations(created_at);

-- Messages table
CREATE INDEX idx_messages_conversation_id ON messages(conversation_id);
CREATE INDEX idx_messages_created_at ON messages(created_at);

-- Context alarms table
CREATE INDEX idx_alarms_user_id ON context_alarms(user_id);
CREATE INDEX idx_alarms_active ON context_alarms(active);
CREATE INDEX idx_alarms_last_checked ON context_alarms(last_checked);

-- Alarm check logs table
CREATE INDEX idx_logs_alarm_id ON alarm_check_logs(alarm_id);
CREATE INDEX idx_logs_check_time ON alarm_check_logs(check_time);
CREATE INDEX idx_logs_status ON alarm_check_logs(status);
```

### Redis Caching Strategy
- **Conversation History**: Cached for 1 hour
- **User Profiles**: Cached for 30 minutes  
- **Active Alarms**: Cached for 15 minutes
- **Dashboard Stats**: Cached for 5 minutes

---

## 🔒 Security Considerations

### Data Protection
1. **Email as Primary Key**: Uses verified Google OAuth emails
2. **Phone Number Encryption**: Consider encrypting phone numbers at rest
3. **OTP Security**: 
   - 6-digit codes with 10-minute expiration
   - Rate limiting (3 attempts per hour)
   - Single-use verification
4. **Cascade Deletes**: Ensures complete data removal

### Access Control
- All database queries use parameterized statements
- JWT token validation for all operations
- User isolation via email-based foreign keys

---

## 🛠️ Maintenance Operations

### Regular Cleanup Queries
```sql
-- Clean expired OTP codes (run hourly)
DELETE FROM otp_codes WHERE expires_at < NOW();

-- Clean old conversation messages (optional, run monthly)
DELETE FROM messages 
WHERE created_at < DATE_SUB(NOW(), INTERVAL 6 MONTH);

-- Clean old alarm check logs (run weekly)
DELETE FROM alarm_check_logs 
WHERE check_time < DATE_SUB(NOW(), INTERVAL 30 DAY);
```

### Backup Strategy
- **Full Backup**: Daily at 2 AM UTC
- **Incremental Backup**: Every 6 hours
- **Point-in-time Recovery**: Available via Azure MySQL
- **Redis Persistence**: RDB snapshots every 15 minutes

### Monitoring Queries
```sql
-- Check active users count
SELECT COUNT(*) as active_users FROM users;

-- Check OTP verification success rate
SELECT 
    COUNT(CASE WHEN verified = TRUE THEN 1 END) * 100.0 / COUNT(*) as success_rate
FROM otp_codes;

-- Check alarm execution frequency
SELECT status, COUNT(*) as count 
FROM alarm_check_logs 
WHERE check_time > DATE_SUB(NOW(), INTERVAL 24 HOUR)
GROUP BY status;

-- Check database size
SELECT 
    table_name,
    ROUND(((data_length + index_length) / 1024 / 1024), 2) AS "Size (MB)"
FROM information_schema.tables 
WHERE table_schema = 'contextalarm_db'
ORDER BY (data_length + index_length) DESC;
```

---

## 📊 Usage Statistics

### Current Schema Metrics
- **Total Tables**: 7
- **Primary Keys**: 7 (mixed types: email, UUID, auto-increment)
- **Foreign Keys**: 6 relationships
- **Indexes**: 15+ recommended
- **Data Types**: VARCHAR, TEXT, BOOLEAN, TIMESTAMP, ENUM, INT

### Expected Data Growth
- **Users**: 1,000+ users (10MB)
- **Conversations**: 50/user average (50MB)
- **Messages**: 200/conversation average (500MB)
- **Alarms**: 10/user average (10MB)
- **Logs**: 1000/alarm/month (100MB/month)

---

## 🔧 Development Commands

### Database Initialization
```bash
# Connect to MySQL
mysql -h your-host -u your-user -p your-database

# Run schema creation
source /path/to/schema.sql

# Verify tables
SHOW TABLES;
DESCRIBE users;
```

### Application Connection Test
```go
// Test database connection
if err := db.Ping(); err != nil {
    log.Fatal("Database connection failed:", err)
} else {
    log.Println("Database connected successfully")
}
```

---

**Last Updated**: August 6, 2025  
**Version**: 1.0  
**Database Version**: MySQL 8.0+  
**Environment**: Azure Cloud (Production)
