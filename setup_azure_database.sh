#!/bin/bash

# ============================================================================
# Azure MySQL Database Setup Script
# ============================================================================

set -e  # Exit on error

# Database connection details
DB_HOST="submandb.mysql.database.azure.com"
DB_PORT="3306"
DB_USER="nipuna"
DB_PASSWORD="#Karunarathna2044"
DB_NAME="contextalarm_db"

echo "============================================================================"
echo "Azure MySQL Database Setup for Context Alarm API"
echo "============================================================================"
echo ""

# Colors for output
GREEN='\033[0;32m'
BLUE='\033[0;34m'
RED='\033[0;31m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Check if mysql client is installed
if ! command -v mysql &> /dev/null; then
    echo -e "${RED}Error: mysql client is not installed${NC}"
    echo "Please install it with: sudo apt-get install mysql-client"
    exit 1
fi

echo -e "${BLUE}Step 1: Testing connection to Azure MySQL...${NC}"
# Test connection
if mysql -h "$DB_HOST" -P "$DB_PORT" -u "$DB_USER" -p"$DB_PASSWORD" --ssl-mode=REQUIRED -e "SELECT 1;" 2>/dev/null; then
    echo -e "${GREEN}✓ Connection successful!${NC}"
else
    echo -e "${RED}✗ Connection failed. Please check your credentials.${NC}"
    exit 1
fi

echo ""
echo -e "${BLUE}Step 2: Creating database if not exists...${NC}"
mysql -h "$DB_HOST" -P "$DB_PORT" -u "$DB_USER" -p"$DB_PASSWORD" --ssl-mode=REQUIRED -e "CREATE DATABASE IF NOT EXISTS contextalarm_db CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;" 2>/dev/null
echo -e "${GREEN}✓ Database created/verified${NC}"

echo ""
echo -e "${BLUE}Step 3: Executing database schema...${NC}"
mysql -h "$DB_HOST" -P "$DB_PORT" -u "$DB_USER" -p"$DB_PASSWORD" --ssl-mode=REQUIRED "$DB_NAME" < database_setup.sql

echo ""
echo -e "${BLUE}Step 4: Verifying tables...${NC}"
echo ""
mysql -h "$DB_HOST" -P "$DB_PORT" -u "$DB_USER" -p"$DB_PASSWORD" --ssl-mode=REQUIRED "$DB_NAME" -e "SHOW TABLES;"

echo ""
echo -e "${BLUE}Step 5: Getting table counts...${NC}"
echo ""
mysql -h "$DB_HOST" -P "$DB_PORT" -u "$DB_USER" -p"$DB_PASSWORD" --ssl-mode=REQUIRED "$DB_NAME" << EOF
SELECT 
    'users' AS table_name, COUNT(*) AS row_count FROM users
UNION ALL
SELECT 'conversations', COUNT(*) FROM conversations
UNION ALL
SELECT 'messages', COUNT(*) FROM messages
UNION ALL
SELECT 'context_alarms', COUNT(*) FROM context_alarms
UNION ALL
SELECT 'alarm_check_logs', COUNT(*) FROM alarm_check_logs
UNION ALL
SELECT 'notification_settings', COUNT(*) FROM notification_settings
UNION ALL
SELECT 'subscription_features', COUNT(*) FROM subscription_features
UNION ALL
SELECT 'personal_subscriptions', COUNT(*) FROM personal_subscriptions
UNION ALL
SELECT 'otp_codes', COUNT(*) FROM otp_codes;
EOF

echo ""
echo -e "${GREEN}============================================================================${NC}"
echo -e "${GREEN}✓ Database setup completed successfully!${NC}"
echo -e "${GREEN}============================================================================${NC}"
echo ""
echo -e "${YELLOW}Next steps:${NC}"
echo "1. Update your .env file with the database credentials"
echo "2. Test the application connection"
echo "3. Run the application"
echo ""
echo -e "${BLUE}Environment variables needed:${NC}"
echo "DB_HOST=submandb.mysql.database.azure.com"
echo "DB_PORT=3306"
echo "DB_USER=nipuna"
echo "DB_PASSWORD=#Karunarathna2044"
echo "DB_NAME=contextalarm_db"
echo ""








