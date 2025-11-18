# Database Schema Analysis for Azure MySQL

## Summary
Based on code analysis, this application requires **9 tables** for full functionality:

### Core Tables (Required)
1. **users** - User authentication and profile
2. **otp_codes** - Phone verification codes
3. **conversations** - Chat conversation metadata
4. **messages** - Chat messages
5. **context_alarms** - Context-based alarms
6. **alarm_check_logs** - Alarm execution audit trail
7. **notification_settings** - User notification preferences
8. **personal_subscriptions** - User's subscription tracking (Netflix, Spotify, etc.)
9. **subscription_features** - Legacy feature toggles (may be deprecated)

## Detailed Schema Requirements

### 1. users
**Purpose**: Primary authentication and user profile  
**Primary Key**: email (VARCHAR 255)  
**Fields**:
- first_name VARCHAR(255)
- last_name VARCHAR(255)
- email VARCHAR(255) UNIQUE NOT NULL PRIMARY KEY
- unique_id VARCHAR(255) - Google OAuth sub claim
- phone_number VARCHAR(20)
- phone_verified BOOLEAN DEFAULT FALSE
- verification_attempts INT DEFAULT 0
- last_verification_attempt TIMESTAMP NULL
- pro_plan BOOLEAN DEFAULT FALSE
- stripe_customer_id VARCHAR(255)
- created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
- updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP

### 2. otp_codes
**Purpose**: Phone verification OTP storage  
**Primary Key**: id (INT AUTO_INCREMENT)  
**Foreign Keys**: user_email -> users(email)  
**Fields**:
- id INT AUTO_INCREMENT PRIMARY KEY
- user_email VARCHAR(255) NOT NULL
- phone_number VARCHAR(20) NOT NULL
- otp_code VARCHAR(6) NOT NULL
- verified BOOLEAN DEFAULT FALSE
- expires_at TIMESTAMP NOT NULL
- created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP

### 3. conversations
**Purpose**: Chat conversation metadata  
**Primary Key**: id (VARCHAR 36 - UUID)  
**Foreign Keys**: user_id -> users(email)  
**Fields**:
- id VARCHAR(36) PRIMARY KEY
- user_id VARCHAR(255) NOT NULL
- title VARCHAR(255) NOT NULL DEFAULT 'New Chat'
- created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
- updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP

### 4. messages
**Purpose**: Individual chat messages  
**Primary Key**: id (VARCHAR 36 - UUID)  
**Foreign Keys**: conversation_id -> conversations(id)  
**Fields**:
- id VARCHAR(36) PRIMARY KEY
- conversation_id VARCHAR(36) NOT NULL
- role ENUM('user', 'assistant') NOT NULL
- content TEXT NOT NULL
- created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP

### 5. context_alarms
**Purpose**: Context-based alarm configurations  
**Primary Key**: id (VARCHAR 50)  
**Foreign Keys**: user_id -> users(email)  
**Fields**:
- id VARCHAR(50) PRIMARY KEY
- user_id VARCHAR(255) NOT NULL
- title VARCHAR(255) NOT NULL
- description TEXT NOT NULL
- context_data TEXT NOT NULL
- condition_data TEXT NOT NULL
- time_window VARCHAR(255)
- start_time DATETIME NULL
- end_time DATETIME NULL
- active BOOLEAN DEFAULT TRUE
- last_checked TIMESTAMP NULL
- created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
- updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP

### 6. alarm_check_logs
**Purpose**: Audit trail for alarm executions  
**Primary Key**: id (VARCHAR 50)  
**Foreign Keys**: alarm_id -> context_alarms(id)  
**Fields**:
- id VARCHAR(50) PRIMARY KEY
- alarm_id VARCHAR(50) NOT NULL
- check_time TIMESTAMP DEFAULT CURRENT_TIMESTAMP
- status ENUM('pending', 'checking', 'met', 'not_met', 'error') NOT NULL
- result_data TEXT
- error_message TEXT

### 7. notification_settings
**Purpose**: User notification preferences  
**Primary Key**: user_id (VARCHAR 255)  
**Foreign Keys**: user_id -> users(email)  
**Fields**:
- user_id VARCHAR(255) PRIMARY KEY
- email_notifications BOOLEAN DEFAULT TRUE
- push_notifications BOOLEAN DEFAULT FALSE
- sms_notifications BOOLEAN DEFAULT FALSE
- weekly_digest BOOLEAN DEFAULT TRUE
- language VARCHAR(10) DEFAULT 'en'
- timezone VARCHAR(50) DEFAULT 'UTC'
- created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
- updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP

### 8. personal_subscriptions
**Purpose**: User's personal subscription tracking  
**Primary Key**: id (INT AUTO_INCREMENT)  
**Foreign Keys**: user_email -> users(email)  
**Fields**:
- id INT AUTO_INCREMENT PRIMARY KEY
- user_email VARCHAR(255) NOT NULL
- subscription_name VARCHAR(255) NOT NULL
- provider VARCHAR(255) NOT NULL
- monthly_cost DECIMAL(10, 2) NOT NULL DEFAULT 0.00
- billing_cycle VARCHAR(50) DEFAULT 'monthly'
- next_billing_date TIMESTAMP NULL
- status VARCHAR(50) DEFAULT 'active'
- description TEXT
- created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
- updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP

### 9. subscription_features (Legacy - may be deprecated)
**Purpose**: Feature toggles for subscriptions  
**Primary Key**: id (INT AUTO_INCREMENT)  
**Fields**:
- id INT AUTO_INCREMENT PRIMARY KEY
- user_id INT NOT NULL
- subscription_name VARCHAR(255) NOT NULL
- feature_name VARCHAR(255) NOT NULL
- is_enabled BOOLEAN DEFAULT FALSE
- created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
- updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
- UNIQUE KEY unique_user_subscription_feature (user_id, subscription_name, feature_name)

## Indexes
Each table has appropriate indexes on:
- Foreign keys
- Frequently queried fields
- Timestamp fields for sorting

## Character Set
All tables use: `CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci`

## Engine
All tables use: `ENGINE=InnoDB` for ACID compliance
