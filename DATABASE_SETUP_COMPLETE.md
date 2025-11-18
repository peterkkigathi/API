# ✅ Database Setup Complete - Azure MySQL

## Database Information
- **Host**: submandb.mysql.database.azure.com
- **Port**: 3306
- **Database**: contextalarm_db
- **Username**: nipuna
- **SSL Mode**: REQUIRED
- **Charset**: utf8mb4
- **Collation**: utf8mb4_unicode_ci
- **Engine**: InnoDB

## Setup Summary
**Date**: October 8, 2025  
**Status**: ✅ All tables created successfully  
**Total Tables**: 9

---

## Created Tables

### 1. ✅ users
**Purpose**: Primary authentication and user profile  
**Primary Key**: email  
**Rows**: 0  
**Indexes**: 3 (PRI, unique_id, phone_number)  
**Foreign Keys**: None (parent table)

### 2. ✅ otp_codes
**Purpose**: Phone verification OTP storage  
**Primary Key**: id (AUTO_INCREMENT)  
**Rows**: 0  
**Indexes**: 3 (PRI, user_email+phone_number, expires_at)  
**Foreign Keys**: user_email → users(email) ON DELETE CASCADE

### 3. ✅ conversations
**Purpose**: Chat conversation metadata  
**Primary Key**: id (UUID VARCHAR 36)  
**Rows**: 0  
**Indexes**: 3 (PRI, user_id, created_at)  
**Foreign Keys**: user_id → users(email) ON DELETE CASCADE

### 4. ✅ messages
**Purpose**: Individual chat messages  
**Primary Key**: id (UUID VARCHAR 36)  
**Rows**: 0  
**Indexes**: 3 (PRI, conversation_id, created_at)  
**Foreign Keys**: conversation_id → conversations(id) ON DELETE CASCADE

### 5. ✅ context_alarms
**Purpose**: Context-based alarm configurations  
**Primary Key**: id (VARCHAR 50)  
**Rows**: 0  
**Indexes**: 4 (PRI, user_id, active, last_checked)  
**Foreign Keys**: user_id → users(email) ON DELETE CASCADE  
**Special Fields**: start_time (DATETIME), end_time (DATETIME)

### 6. ✅ alarm_check_logs
**Purpose**: Audit trail for alarm executions  
**Primary Key**: id (VARCHAR 50)  
**Rows**: 0  
**Indexes**: 4 (PRI, alarm_id, check_time, status)  
**Foreign Keys**: alarm_id → context_alarms(id) ON DELETE CASCADE

### 7. ✅ notification_settings
**Purpose**: User notification preferences  
**Primary Key**: user_id  
**Rows**: 0  
**Indexes**: 1 (PRI)  
**Foreign Keys**: user_id → users(email) ON DELETE CASCADE

### 8. ✅ personal_subscriptions
**Purpose**: User's personal subscription tracking (Netflix, Spotify, etc.)  
**Primary Key**: id (AUTO_INCREMENT)  
**Rows**: 0  
**Indexes**: 4 (PRI, user_email, status, next_billing_date)  
**Foreign Keys**: user_email → users(email) ON DELETE CASCADE

### 9. ✅ subscription_features
**Purpose**: Legacy feature toggles for subscriptions  
**Primary Key**: id (AUTO_INCREMENT)  
**Rows**: 0  
**Indexes**: 4 (PRI, user_id, user_id+subscription_name, is_enabled)  
**Foreign Keys**: None (legacy table, user_id is INT, not linked to users table)  
**Unique Constraint**: (user_id, subscription_name, feature_name)

---

## Foreign Key Relationships Verified

```
alarm_check_logs → context_alarms(id)
context_alarms → users(email)
conversations → users(email)
messages → conversations(id)
notification_settings → users(email)
otp_codes → users(email)
personal_subscriptions → users(email)
```

**Cascade Behavior**: All foreign keys use `ON DELETE CASCADE` for automatic cleanup when parent records are deleted.

---

## Next Steps

### 1. Update Your .env File
```bash
DB_HOST=submandb.mysql.database.azure.com
DB_PORT=3306
DB_USER=nipuna
DB_PASSWORD=Karunarathna2044
DB_NAME=contextalarm_db
```

### 2. Test Connection in Your Application
```bash
cd /home/nipuna/Personal_Projects/AIP/API
go run main.go
```

### 3. Verify Application Can Connect
The Go application will:
- Connect to MySQL using the credentials in .env
- Connect to Redis (if configured)
- Start the API server

Look for these log messages:
- ✅ "MySQL connection established successfully"
- ✅ "Database initialization completed - tables exist in Azure MySQL"

### 4. Optional: Create Test Data
If you want to test with sample data, you can run:
```bash
go run seed_test_data.go
```

---

## Maintenance Queries

### Clean Expired OTP Codes (Run Hourly)
```sql
DELETE FROM otp_codes WHERE expires_at < NOW();
```

### Clean Old Alarm Check Logs (Run Weekly)
```sql
DELETE FROM alarm_check_logs WHERE check_time < DATE_SUB(NOW(), INTERVAL 30 DAY);
```

### Get Table Sizes
```sql
SELECT 
    TABLE_NAME,
    TABLE_ROWS,
    ROUND(DATA_LENGTH/1024/1024, 2) AS 'Size_MB'
FROM information_schema.TABLES 
WHERE TABLE_SCHEMA = 'contextalarm_db' 
ORDER BY TABLE_NAME;
```

---

## Troubleshooting

### If Connection Fails
1. Verify Azure MySQL firewall rules allow your IP
2. Check SSL/TLS is enabled (required for Azure MySQL)
3. Verify credentials are correct
4. Check if the database `contextalarm_db` exists

### Test Connection Manually
```bash
mysql -h submandb.mysql.database.azure.com -P 3306 -u nipuna -p'Karunarathna2044' --ssl-mode=REQUIRED contextalarm_db -e "SHOW TABLES;"
```

### Check Foreign Keys
```sql
SELECT 
    TABLE_NAME,
    CONSTRAINT_NAME,
    REFERENCED_TABLE_NAME,
    REFERENCED_COLUMN_NAME
FROM information_schema.KEY_COLUMN_USAGE 
WHERE TABLE_SCHEMA = 'contextalarm_db' 
    AND REFERENCED_TABLE_NAME IS NOT NULL;
```

---

## Important Notes

1. **Password Security**: The password is currently in commands. Consider using:
   - MySQL configuration file (~/.my.cnf)
   - Environment variables only
   - Azure Key Vault for production

2. **subscription_features Table**: This table uses `user_id INT` instead of linking to `users(email)`. This appears to be a legacy design that may need migration.

3. **Backup Strategy**: Set up automated backups in Azure MySQL for disaster recovery.

4. **Performance**: All tables have appropriate indexes for query optimization.

5. **Character Set**: UTF8MB4 supports full Unicode including emojis and special characters.

---

## Schema Compatibility

All tables match the Go struct definitions in:
- `/home/nipuna/Personal_Projects/AIP/API/models/subscription.go`
- `/home/nipuna/Personal_Projects/AIP/API/users/users.go`
- `/home/nipuna/Personal_Projects/AIP/API/conversations/conversations.go`
- `/home/nipuna/Personal_Projects/AIP/API/gemini/gemini.go`

The database is now ready for your Context Alarm API application! 🚀
