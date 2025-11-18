#!/bin/bash

###############################################################################
# Azure Container Apps Private Endpoint Setup - Quick Reference Script
# 
# This script provides the commands for implementing private endpoint
# connectivity between Container Apps and Azure MySQL.
#
# ⚠️  DO NOT RUN THIS SCRIPT DIRECTLY! ⚠️
# Copy and execute commands one by one, verifying each step.
#
# Read the full plan in: PRIVATE_ENDPOINT_IMPLEMENTATION_PLAN.md
###############################################################################

set -e  # Exit on error

# Color codes for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Configuration Variables
RESOURCE_GROUP="CLOD1-Subman"
LOCATION="westus2"
VNET_NAME="CLOD1_Subman_VNet"
MYSQL_SERVER_NAME="submandb"
OLD_CONTAINER_APP="contextalarm-api"
NEW_CONTAINER_APP="contextalarm-api-vnet"
OLD_ENVIRONMENT="contextalarm-env"
NEW_ENVIRONMENT="contextalarm-env-vnet"
CUSTOM_DOMAIN="api.subman.online"

# Subnet Configuration
CONTAINERAPP_SUBNET_NAME="containerapp-subnet"
CONTAINERAPP_SUBNET_PREFIX="10.0.1.0/23"
PRIVATE_ENDPOINT_SUBNET_NAME="mysql-private-endpoint-subnet"
PRIVATE_ENDPOINT_SUBNET_PREFIX="10.0.4.0/28"

# Private Endpoint Configuration
PRIVATE_ENDPOINT_NAME="submandb-private-endpoint"
PRIVATE_DNS_ZONE="privatelink.mysql.database.azure.com"

echo -e "${BLUE}========================================${NC}"
echo -e "${BLUE}Azure Private Endpoint Setup Script${NC}"
echo -e "${BLUE}========================================${NC}"
echo ""
echo -e "${YELLOW}⚠️  This is a reference script - do not run directly!${NC}"
echo -e "${YELLOW}⚠️  Copy commands and execute them step-by-step.${NC}"
echo ""

# Prevent accidental execution
if [ "${RUN_SCRIPT_DIRECTLY}" != "yes" ]; then
    echo -e "${RED}To execute this script, set: export RUN_SCRIPT_DIRECTLY=yes${NC}"
    echo -e "${RED}But it's recommended to run commands manually!${NC}"
    exit 1
fi

###############################################################################
# PHASE 1: Preparation
###############################################################################

echo -e "${GREEN}=== PHASE 1: Preparation ===${NC}"

# Backup current configuration
echo "Backing up current configuration..."
az containerapp show \
  --name $OLD_CONTAINER_APP \
  --resource-group $RESOURCE_GROUP \
  --output json > "containerapp-backup-$(date +%Y%m%d).json"

az containerapp env show \
  --name $OLD_ENVIRONMENT \
  --resource-group $RESOURCE_GROUP \
  --output json > "containerapp-env-backup-$(date +%Y%m%d).json"

# Start MySQL if stopped
echo "Starting MySQL server..."
az mysql flexible-server start \
  --resource-group $RESOURCE_GROUP \
  --name $MYSQL_SERVER_NAME

###############################################################################
# PHASE 2: Network Infrastructure
###############################################################################

echo -e "${GREEN}=== PHASE 2: Network Infrastructure ===${NC}"

# Create Container Apps subnet
echo "Creating Container Apps subnet..."
az network vnet subnet create \
  --resource-group $RESOURCE_GROUP \
  --vnet-name $VNET_NAME \
  --name $CONTAINERAPP_SUBNET_NAME \
  --address-prefixes $CONTAINERAPP_SUBNET_PREFIX \
  --delegations Microsoft.App/environments

# Create Private Endpoint subnet
echo "Creating Private Endpoint subnet..."
az network vnet subnet create \
  --resource-group $RESOURCE_GROUP \
  --vnet-name $VNET_NAME \
  --name $PRIVATE_ENDPOINT_SUBNET_NAME \
  --address-prefixes $PRIVATE_ENDPOINT_SUBNET_PREFIX \
  --disable-private-endpoint-network-policies true

###############################################################################
# PHASE 3: MySQL Private Endpoint
###############################################################################

echo -e "${GREEN}=== PHASE 3: MySQL Private Endpoint ===${NC}"

# Create Private DNS Zone
echo "Creating Private DNS Zone..."
az network private-dns zone create \
  --resource-group $RESOURCE_GROUP \
  --name $PRIVATE_DNS_ZONE

# Link DNS Zone to VNet
echo "Linking DNS Zone to VNet..."
az network private-dns link vnet create \
  --resource-group $RESOURCE_GROUP \
  --zone-name $PRIVATE_DNS_ZONE \
  --name "mysql-dns-link" \
  --virtual-network $VNET_NAME \
  --registration-enabled false

# Get MySQL resource ID
MYSQL_ID=$(az mysql flexible-server show \
  --resource-group $RESOURCE_GROUP \
  --name $MYSQL_SERVER_NAME \
  --query "id" -o tsv)

echo "MySQL Resource ID: $MYSQL_ID"

# Create Private Endpoint
echo "Creating Private Endpoint for MySQL..."
az network private-endpoint create \
  --resource-group $RESOURCE_GROUP \
  --name $PRIVATE_ENDPOINT_NAME \
  --vnet-name $VNET_NAME \
  --subnet $PRIVATE_ENDPOINT_SUBNET_NAME \
  --private-connection-resource-id "$MYSQL_ID" \
  --group-id mysqlServer \
  --connection-name submandb-privatelink

# Create DNS Zone Group
echo "Creating DNS Zone Group..."
az network private-endpoint dns-zone-group create \
  --resource-group $RESOURCE_GROUP \
  --endpoint-name $PRIVATE_ENDPOINT_NAME \
  --name mysql-dns-zone-group \
  --private-dns-zone $PRIVATE_DNS_ZONE \
  --zone-name mysql

# Wait for DNS propagation
echo "Waiting for DNS propagation..."
sleep 120

# Get Private IP
MYSQL_PRIVATE_IP=$(az network private-endpoint show \
  --resource-group $RESOURCE_GROUP \
  --name $PRIVATE_ENDPOINT_NAME \
  --query "customDnsConfigs[0].ipAddresses[0]" -o tsv)

echo -e "${GREEN}MySQL Private IP: $MYSQL_PRIVATE_IP${NC}"

###############################################################################
# PHASE 4: Container Apps Environment
###############################################################################

echo -e "${GREEN}=== PHASE 4: Container Apps Environment ===${NC}"

# Get subnet resource ID
SUBNET_ID="/subscriptions/$(az account show --query id -o tsv)/resourceGroups/$RESOURCE_GROUP/providers/Microsoft.Network/virtualNetworks/$VNET_NAME/subnets/$CONTAINERAPP_SUBNET_NAME"

echo "Creating VNet-integrated Container Apps Environment..."
az containerapp env create \
  --name $NEW_ENVIRONMENT \
  --resource-group $RESOURCE_GROUP \
  --location $LOCATION \
  --infrastructure-subnet-resource-id "$SUBNET_ID" \
  --internal-only false \
  --logs-destination none

echo "Waiting for environment creation (this takes 10-15 minutes)..."
echo "Monitor with: watch -n 10 \"az containerapp env show --name $NEW_ENVIRONMENT --resource-group $RESOURCE_GROUP --query 'properties.provisioningState' -o tsv\""

###############################################################################
# PHASE 5: Container App Migration
###############################################################################

echo -e "${GREEN}=== PHASE 5: Container App Migration ===${NC}"

echo -e "${YELLOW}⚠️  MANUAL STEP REQUIRED!${NC}"
echo -e "${YELLOW}You need to export your secrets before creating the container app:${NC}"
echo ""
echo "export GHCR_TOKEN=\"your-github-token\""
echo "export DB_USER=\"your-db-user\""
echo "export DB_PASSWORD=\"your-db-password\""
echo "export DB_NAME=\"your-db-name\""
echo "# ... and all other secrets"
echo ""
echo -e "${YELLOW}Then run the az containerapp create command from the plan document.${NC}"
echo ""

###############################################################################
# PHASE 6: SSL and Custom Domain
###############################################################################

echo -e "${GREEN}=== PHASE 6: SSL and Custom Domain ===${NC}"

echo "Adding custom domain..."
az containerapp hostname add \
  --resource-group $RESOURCE_GROUP \
  --name $NEW_CONTAINER_APP \
  --hostname $CUSTOM_DOMAIN

echo "Binding SSL certificate..."
az containerapp hostname bind \
  --resource-group $RESOURCE_GROUP \
  --name $NEW_CONTAINER_APP \
  --hostname $CUSTOM_DOMAIN \
  --environment $NEW_ENVIRONMENT \
  --validation-method CNAME

# Get new FQDN
NEW_FQDN=$(az containerapp show \
  --name $NEW_CONTAINER_APP \
  --resource-group $RESOURCE_GROUP \
  --query "properties.configuration.ingress.fqdn" -o tsv)

echo -e "${YELLOW}=== DNS UPDATE REQUIRED ===${NC}"
echo -e "${YELLOW}Update your DNS CNAME record for $CUSTOM_DOMAIN to point to:${NC}"
echo -e "${GREEN}$NEW_FQDN${NC}"
echo ""

###############################################################################
# PHASE 7: Verification
###############################################################################

echo -e "${GREEN}=== PHASE 7: Verification ===${NC}"

echo "Checking container app logs..."
az containerapp logs show \
  --name $NEW_CONTAINER_APP \
  --resource-group $RESOURCE_GROUP \
  --tail 50

echo "Testing connectivity..."
curl -I https://$CUSTOM_DOMAIN/health || echo "Custom domain not ready yet"

###############################################################################
# PHASE 8: Secure MySQL
###############################################################################

echo -e "${GREEN}=== PHASE 8: Secure MySQL ===${NC}"

echo -e "${RED}⚠️  CRITICAL: Only proceed if container app can connect to MySQL!${NC}"
read -p "Have you verified database connectivity? (yes/no): " confirm

if [ "$confirm" != "yes" ]; then
    echo "Skipping MySQL security lockdown. Complete manually when ready."
    exit 0
fi

echo "Disabling public access to MySQL..."
az mysql flexible-server update \
  --resource-group $RESOURCE_GROUP \
  --name $MYSQL_SERVER_NAME \
  --public-network-access Disabled

echo "Removing firewall rules..."
az mysql flexible-server firewall-rule delete \
  --resource-group $RESOURCE_GROUP \
  --name $MYSQL_SERVER_NAME \
  --rule-name "AllowAll_2025-10-8_10-16-2" --yes

az mysql flexible-server firewall-rule delete \
  --resource-group $RESOURCE_GROUP \
  --name $MYSQL_SERVER_NAME \
  --rule-name "AllowAllAzureServicesAndResourcesWithinAzureIps_2025-10-8_10-1-0" --yes

az mysql flexible-server firewall-rule delete \
  --resource-group $RESOURCE_GROUP \
  --name $MYSQL_SERVER_NAME \
  --rule-name "ClientIPAddress_2025-10-8_10-15-13" --yes

###############################################################################
# Summary
###############################################################################

echo -e "${GREEN}========================================${NC}"
echo -e "${GREEN}Setup Complete!${NC}"
echo -e "${GREEN}========================================${NC}"
echo ""
echo -e "New Container App: ${GREEN}$NEW_CONTAINER_APP${NC}"
echo -e "Custom Domain: ${GREEN}https://$CUSTOM_DOMAIN${NC}"
echo -e "MySQL Private IP: ${GREEN}$MYSQL_PRIVATE_IP${NC}"
echo -e "MySQL Public Access: ${RED}Disabled${NC}"
echo ""
echo -e "${YELLOW}Next Steps:${NC}"
echo "1. Update GitHub Actions workflow (see .github/workflows/docker-build-push-vnet.yml.example)"
echo "2. Test API endpoints thoroughly"
echo "3. Monitor for 24-48 hours"
echo "4. Delete old resources (contextalarm-api, contextalarm-env)"
echo ""
echo -e "${BLUE}For troubleshooting, see: PRIVATE_ENDPOINT_IMPLEMENTATION_PLAN.md${NC}"
