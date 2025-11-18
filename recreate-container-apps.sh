#!/bin/bash

###############################################################################
# Recreate Container Apps in VNet-integrated Environment
# 
# INSTRUCTIONS:
# 1. Edit the secret values below (replace "YOUR_*" with actual values)
# 2. Make executable: chmod +x recreate-container-apps.sh
# 3. Run: ./recreate-container-apps.sh
###############################################################################

# Database Configuration
export DB_HOST="submandb.mysql.database.azure.com"
export DB_PORT="3306"
export DB_USER="YOUR_DB_USER"
export DB_PASSWORD="YOUR_DB_PASSWORD"
export DB_NAME="YOUR_DB_NAME"

# Redis Configuration
export REDIS_HOST="YOUR_REDIS_HOST"
export REDIS_PORT="YOUR_REDIS_PORT"
export REDIS_PASSWORD="YOUR_REDIS_PASSWORD"

# Application Secrets
export JWT_SECRET="YOUR_JWT_SECRET"
export GEMINI_API_KEY="YOUR_GEMINI_API_KEY"
export GEMINI_MODEL="YOUR_GEMINI_MODEL"

# Google OAuth
export GOOGLE_CLIENT_ID="YOUR_GOOGLE_CLIENT_ID"
export GOOGLE_CLIENT_SECRET="YOUR_GOOGLE_CLIENT_SECRET"

# Twilio
export TWILIO_ACCOUNT_SID="YOUR_TWILIO_ACCOUNT_SID"
export TWILIO_AUTH_TOKEN="YOUR_TWILIO_AUTH_TOKEN"
export TWILIO_PHONE_NUMBER="YOUR_TWILIO_PHONE_NUMBER"

# Stripe
export STRIPE_SECRET_KEY="YOUR_STRIPE_SECRET_KEY"
export STRIPE_PUBLISHABLE_KEY="YOUR_STRIPE_PUBLISHABLE_KEY"
export STRIPE_WEBHOOK_SECRET="YOUR_STRIPE_WEBHOOK_SECRET"
export STRIPE_PRO_PLAN_PRICE_ID="YOUR_STRIPE_PRO_PLAN_PRICE_ID"

# GitHub Container Registry
export GHCR_TOKEN="YOUR_GHCR_TOKEN"

###############################################################################
# Create API Container App
###############################################################################

echo "🚀 Creating API Container App..."

az containerapp create \
  --name contextalarm-api \
  --resource-group CLOD1-Subman \
  --environment contextalarm-env \
  --image ghcr.io/clod1-cloudweave/api:latest \
  --target-port 9090 \
  --ingress external \
  --registry-server ghcr.io \
  --registry-username nipunapamuditha \
  --registry-password "$GHCR_TOKEN" \
  --cpu 0.25 \
  --memory 0.5Gi \
  --min-replicas 0 \
  --max-replicas 3 \
  --env-vars \
    DB_HOST="$DB_HOST" \
    DB_PORT="$DB_PORT" \
    DB_USER="$DB_USER" \
    DB_PASSWORD="$DB_PASSWORD" \
    DB_NAME="$DB_NAME" \
    REDIS_HOST="$REDIS_HOST" \
    REDIS_PORT="$REDIS_PORT" \
    REDIS_PASSWORD="$REDIS_PASSWORD" \
    JWT_SECRET="$JWT_SECRET" \
    GEMINI_API_KEY="$GEMINI_API_KEY" \
    GEMINI_MODEL="$GEMINI_MODEL" \
    GOOGLE_CLIENT_ID="$GOOGLE_CLIENT_ID" \
    GOOGLE_CLIENT_SECRET="$GOOGLE_CLIENT_SECRET" \
    TWILIO_ACCOUNT_SID="$TWILIO_ACCOUNT_SID" \
    TWILIO_AUTH_TOKEN="$TWILIO_AUTH_TOKEN" \
    TWILIO_PHONE_NUMBER="$TWILIO_PHONE_NUMBER" \
    STRIPE_SECRET_KEY="$STRIPE_SECRET_KEY" \
    STRIPE_PUBLISHABLE_KEY="$STRIPE_PUBLISHABLE_KEY" \
    STRIPE_WEBHOOK_SECRET="$STRIPE_WEBHOOK_SECRET" \
    STRIPE_PRO_PLAN_PRICE_ID="$STRIPE_PRO_PLAN_PRICE_ID"

echo "✅ API Container App created!"

###############################################################################
# Create Frontend Container App
###############################################################################

echo "🚀 Creating Frontend Container App..."

az containerapp create \
  --name contextalarm-frontend \
  --resource-group CLOD1-Subman \
  --environment contextalarm-env \
  --image ghcr.io/clod1-cloudweave/frontend:latest \
  --target-port 80 \
  --ingress external \
  --registry-server ghcr.io \
  --registry-username nipunapamuditha \
  --registry-password "$GHCR_TOKEN" \
  --cpu 0.25 \
  --memory 0.5Gi \
  --min-replicas 0 \
  --max-replicas 3

echo "✅ Frontend Container App created!"

###############################################################################
# Summary
###############################################################################

echo ""
echo "========================================="
echo "✅ Container Apps Created Successfully!"
echo "========================================="
echo ""
echo "API FQDN:"
az containerapp show --name contextalarm-api --resource-group CLOD1-Subman --query "properties.configuration.ingress.fqdn" -o tsv

echo ""
echo "Frontend FQDN:"
az containerapp show --name contextalarm-frontend --resource-group CLOD1-Subman --query "properties.configuration.ingress.fqdn" -o tsv

echo ""
echo "Next steps:"
echo "1. Add custom domains (api.subman.online and subman.online)"
echo "2. Configure SSL certificates"
echo "3. Test connectivity"
