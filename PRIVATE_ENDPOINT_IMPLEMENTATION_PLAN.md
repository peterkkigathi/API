# Private Endpoint Implementation Plan for Container Apps → MySQL

**Date Created**: October 14, 2025  
**Objective**: Secure API to MySQL traffic using Azure Private Endpoint while maintaining public API access with SSL  
**Current Domain**: api.subman.online (SSL configured)

---

## 📋 **Pre-Implementation Checklist**

- [ ] Azure CLI installed and authenticated (already verified ✓)
- [ ] Backup GitHub secrets configuration
- [ ] Document current Container App configuration
- [ ] Plan maintenance window (expect 15-30 minutes downtime)
- [ ] Test database backup/restore capability

---

## 🏗️ **Architecture Overview**

```
┌─────────────────────────────────────────────────────────────┐
│                    Internet Traffic                          │
│                   (api.subman.online)                        │
└──────────────────────┬──────────────────────────────────────┘
                       │ HTTPS (SSL)
                       ▼
┌─────────────────────────────────────────────────────────────┐
│              Azure Container Apps                            │
│         (contextalarm-api - Public Ingress)                  │
│              VNet-Integrated                                 │
└──────────────────────┬──────────────────────────────────────┘
                       │ Private Network
                       │ (10.0.0.0/16 VNet)
                       ▼
┌─────────────────────────────────────────────────────────────┐
│              Private Endpoint                                │
│        (submandb - Private IP: 10.0.4.x)                    │
│                  TLS Encrypted                               │
└──────────────────────┬──────────────────────────────────────┘
                       │
                       ▼
┌─────────────────────────────────────────────────────────────┐
│         Azure MySQL Flexible Server                          │
│            (Public Access: DISABLED)                         │
└─────────────────────────────────────────────────────────────┘
```

---

## 🗺️ **Network Subnet Planning**

**VNet**: `CLOD1_Subman_VNet` (10.0.0.0/16)

| Subnet Name | CIDR | Size | Purpose | Delegation |
|------------|------|------|---------|------------|
| `default` | 10.0.0.0/24 | 256 IPs | Existing (keep as-is) | None |
| `containerapp-subnet` | 10.0.1.0/23 | 512 IPs | Container Apps Infrastructure | Microsoft.App/environments |
| `mysql-private-endpoint-subnet` | 10.0.4.0/28 | 16 IPs | MySQL Private Endpoint | None |

---

## 📝 **Step-by-Step Implementation Plan**

### **PHASE 1: Preparation & Backup (15 minutes)**

#### **Step 1.1: Backup Current Container App Configuration**

```bash
# Export current configuration
az containerapp show \
  --name contextalarm-api \
  --resource-group CLOD1-Subman \
  --output json > containerapp-backup-$(date +%Y%m%d).json

# Export environment configuration
az containerapp env show \
  --name contextalarm-env \
  --resource-group CLOD1-Subman \
  --output json > containerapp-env-backup-$(date +%Y%m%d).json

# Export custom domain certificate info
az containerapp hostname list \
  --name contextalarm-api \
  --resource-group CLOD1-Subman \
  --output json > custom-domain-backup-$(date +%Y%m%d).json
```

#### **Step 1.2: Document Current GitHub Secrets**

Create a local backup file with your secrets structure (not values):

```bash
# List required secrets for reference
cat << 'EOF' > github-secrets-checklist.txt
Required GitHub Secrets:
- AZURE_CREDENTIALS
- GHCR_TOKEN
- DB_HOST (current: submandb.mysql.database.azure.com)
- DB_PORT (current: 3306)
- DB_USER
- DB_PASSWORD
- DB_NAME
- REDIS_HOST
- REDIS_PORT
- REDIS_PASSWORD
- JWT_SECRET
- GEMINI_API_KEY
- GEMINI_MODEL
- GOOGLE_CLIENT_ID
- GOOGLE_CLIENT_SECRET
- TWILIO_ACCOUNT_SID
- TWILIO_AUTH_TOKEN
- TWILIO_PHONE_NUMBER
- STRIPE_SECRET_KEY
- STRIPE_PUBLISHABLE_KEY
- STRIPE_WEBHOOK_SECRET
- STRIPE_PRO_PLAN_PRICE_ID
EOF
```

#### **Step 1.3: Test Current Database Connectivity**

```bash
# Start MySQL if stopped
az mysql flexible-server start \
  --resource-group CLOD1-Subman \
  --name submandb

# Verify connectivity (wait for server to be ready)
az mysql flexible-server show \
  --resource-group CLOD1-Subman \
  --name submandb \
  --query "state" -o tsv
```

---

### **PHASE 2: Network Infrastructure Setup (20 minutes)**

#### **Step 2.1: Create Container Apps Subnet**

```bash
# Create subnet for Container Apps infrastructure
# Minimum /23 required for Container Apps
az network vnet subnet create \
  --resource-group CLOD1-Subman \
  --vnet-name CLOD1_Subman_VNet \
  --name containerapp-subnet \
  --address-prefixes 10.0.1.0/23 \
  --delegations Microsoft.App/environments

# Verify subnet creation
az network vnet subnet show \
  --resource-group CLOD1-Subman \
  --vnet-name CLOD1_Subman_VNet \
  --name containerapp-subnet \
  --query "{name: name, addressPrefix: addressPrefix, delegations: delegations[0].serviceName}" -o table
```

#### **Step 2.2: Create Private Endpoint Subnet**

```bash
# Create subnet for MySQL private endpoint
az network vnet subnet create \
  --resource-group CLOD1-Subman \
  --vnet-name CLOD1_Subman_VNet \
  --name mysql-private-endpoint-subnet \
  --address-prefixes 10.0.4.0/28 \
  --disable-private-endpoint-network-policies true

# Verify creation
az network vnet subnet show \
  --resource-group CLOD1-Subman \
  --vnet-name CLOD1_Subman_VNet \
  --name mysql-private-endpoint-subnet \
  --query "{name: name, addressPrefix: addressPrefix, privateEndpointNetworkPolicies: privateEndpointNetworkPolicies}" -o table
```

---

### **PHASE 3: MySQL Private Endpoint Setup (25 minutes)**

#### **Step 3.1: Create Private DNS Zone for MySQL**

```bash
# Create private DNS zone
az network private-dns zone create \
  --resource-group CLOD1-Subman \
  --name "privatelink.mysql.database.azure.com"

# Link DNS zone to VNet
az network private-dns link vnet create \
  --resource-group CLOD1-Subman \
  --zone-name "privatelink.mysql.database.azure.com" \
  --name "mysql-dns-link" \
  --virtual-network CLOD1_Subman_VNet \
  --registration-enabled false

# Verify DNS zone
az network private-dns zone show \
  --resource-group CLOD1-Subman \
  --name "privatelink.mysql.database.azure.com" \
  --query "{name: name, numberOfRecordSets: numberOfRecordSets}" -o table
```

#### **Step 3.2: Create Private Endpoint for MySQL**

```bash
# Get MySQL resource ID
MYSQL_ID=$(az mysql flexible-server show \
  --resource-group CLOD1-Subman \
  --name submandb \
  --query "id" -o tsv)

echo "MySQL Resource ID: $MYSQL_ID"

# Create private endpoint
az network private-endpoint create \
  --resource-group CLOD1-Subman \
  --name submandb-private-endpoint \
  --vnet-name CLOD1_Subman_VNet \
  --subnet mysql-private-endpoint-subnet \
  --private-connection-resource-id "$MYSQL_ID" \
  --group-id mysqlServer \
  --connection-name submandb-privatelink

# Verify private endpoint
az network private-endpoint show \
  --resource-group CLOD1-Subman \
  --name submandb-private-endpoint \
  --query "{name: name, provisioningState: provisioningState}" -o table
```

#### **Step 3.3: Create DNS Zone Group (Auto DNS Registration)**

```bash
# Link private endpoint to DNS zone for automatic DNS record creation
az network private-endpoint dns-zone-group create \
  --resource-group CLOD1-Subman \
  --endpoint-name submandb-private-endpoint \
  --name mysql-dns-zone-group \
  --private-dns-zone "privatelink.mysql.database.azure.com" \
  --zone-name mysql

# Verify DNS record creation (wait 1-2 minutes)
sleep 120

az network private-dns record-set a list \
  --resource-group CLOD1-Subman \
  --zone-name "privatelink.mysql.database.azure.com" -o table
```

#### **Step 3.4: Get Private IP Address**

```bash
# Get the private IP assigned to MySQL
MYSQL_PRIVATE_IP=$(az network private-endpoint show \
  --resource-group CLOD1-Subman \
  --name submandb-private-endpoint \
  --query "customDnsConfigs[0].ipAddresses[0]" -o tsv)

echo "MySQL Private IP: $MYSQL_PRIVATE_IP"
echo "This IP should be in the 10.0.4.0/28 range"
```

---

### **PHASE 4: Container Apps Environment Recreation (30 minutes)**

#### **Step 4.1: Create New VNet-Integrated Container Apps Environment**

```bash
# Create new environment with VNet integration
az containerapp env create \
  --name contextalarm-env-vnet \
  --resource-group CLOD1-Subman \
  --location westus2 \
  --infrastructure-subnet-resource-id "/subscriptions/672cae94-d4b3-4359-919c-3e8a1a2ddade/resourceGroups/CLOD1-Subman/providers/Microsoft.Network/virtualNetworks/CLOD1_Subman_VNet/subnets/containerapp-subnet" \
  --internal-only false \
  --logs-destination none

# Wait for environment creation (this takes 10-15 minutes)
az containerapp env show \
  --name contextalarm-env-vnet \
  --resource-group CLOD1-Subman \
  --query "{name: name, provisioningState: properties.provisioningState}" -o table

# Monitor progress
watch -n 10 "az containerapp env show --name contextalarm-env-vnet --resource-group CLOD1-Subman --query 'properties.provisioningState' -o tsv"
```

#### **Step 4.2: Verify VNet Integration**

```bash
# Verify the environment is VNet-integrated
az containerapp env show \
  --name contextalarm-env-vnet \
  --resource-group CLOD1-Subman \
  --query "{name: name, vnetConfig: properties.vnetConfiguration, subnet: properties.infrastructureSubnetId}" -o json
```

---

### **PHASE 5: Migrate Container App to New Environment (20 minutes)**

#### **Step 5.1: Create Container App in New Environment**

```bash
# Create the container app in the new VNet-integrated environment
az containerapp create \
  --name contextalarm-api-vnet \
  --resource-group CLOD1-Subman \
  --environment contextalarm-env-vnet \
  --image ghcr.io/clod1-cloudweave/api:latest \
  --target-port 9090 \
  --ingress external \
  --registry-server ghcr.io \
  --registry-username nipunapamuditha \
  --registry-password "$(echo $GHCR_TOKEN)" \
  --cpu 0.25 \
  --memory 0.5Gi \
  --min-replicas 0 \
  --max-replicas 3 \
  --env-vars \
    DB_HOST="submandb.mysql.database.azure.com" \
    DB_PORT="3306" \
    DB_USER="your-db-user" \
    DB_PASSWORD="your-db-password" \
    DB_NAME="your-db-name" \
    REDIS_HOST="your-redis-host" \
    REDIS_PORT="your-redis-port" \
    REDIS_PASSWORD="your-redis-password" \
    JWT_SECRET="your-jwt-secret" \
    GEMINI_API_KEY="your-gemini-key" \
    GEMINI_MODEL="your-gemini-model" \
    GOOGLE_CLIENT_ID="your-google-client-id" \
    GOOGLE_CLIENT_SECRET="your-google-client-secret" \
    TWILIO_ACCOUNT_SID="your-twilio-sid" \
    TWILIO_AUTH_TOKEN="your-twilio-token" \
    TWILIO_PHONE_NUMBER="your-twilio-phone" \
    STRIPE_SECRET_KEY="your-stripe-secret" \
    STRIPE_PUBLISHABLE_KEY="your-stripe-pub" \
    STRIPE_WEBHOOK_SECRET="your-stripe-webhook" \
    STRIPE_PRO_PLAN_PRICE_ID="your-stripe-plan-id"

# Note: Replace "your-*" values with actual values from GitHub secrets
```

**IMPORTANT**: Before running the above command, export your secrets:

```bash
# Export secrets to environment variables first
export GHCR_TOKEN="your-github-token"
export DB_USER="your-db-user"
# ... etc
```

#### **Step 5.2: Configure SSL Certificate for Custom Domain**

```bash
# Upload/add managed certificate for api.subman.online
az containerapp hostname add \
  --resource-group CLOD1-Subman \
  --name contextalarm-api-vnet \
  --hostname api.subman.online

# Bind managed certificate (Container Apps will auto-generate Let's Encrypt cert)
az containerapp hostname bind \
  --resource-group CLOD1-Subman \
  --name contextalarm-api-vnet \
  --hostname api.subman.online \
  --environment contextalarm-env-vnet \
  --validation-method CNAME

# Get the validation CNAME record
az containerapp hostname list \
  --resource-group CLOD1-Subman \
  --name contextalarm-api-vnet -o table
```

#### **Step 5.3: Update DNS Records**

You'll need to update your DNS provider (wherever api.subman.online is hosted):

1. **Get new Container App FQDN**:
   ```bash
   NEW_FQDN=$(az containerapp show \
     --name contextalarm-api-vnet \
     --resource-group CLOD1-Subman \
     --query "properties.configuration.ingress.fqdn" -o tsv)
   
   echo "New FQDN: $NEW_FQDN"
   ```

2. **Update DNS CNAME Record**:
   - Go to your DNS provider (where subman.online is hosted)
   - Update CNAME record for `api.subman.online`
   - Point to: `$NEW_FQDN` (the output from above command)
   - TTL: 300 seconds (5 minutes)

3. **Wait for DNS propagation** (5-30 minutes):
   ```bash
   # Check DNS resolution
   dig api.subman.online
   nslookup api.subman.online
   ```

#### **Step 5.4: Verify SSL Certificate**

```bash
# Wait for certificate to be provisioned (can take 5-10 minutes)
az containerapp hostname list \
  --resource-group CLOD1-Subman \
  --name contextalarm-api-vnet \
  --query "[].{hostname: name, bindingType: bindingType, certificateId: certificateId}" -o table

# Test HTTPS endpoint
curl -I https://api.subman.online/health
```

---

### **PHASE 6: Test Private Connectivity (15 minutes)**

#### **Step 6.1: Test Database Connection from Container App**

```bash
# Get container app logs to verify DB connection
az containerapp logs show \
  --name contextalarm-api-vnet \
  --resource-group CLOD1-Subman \
  --tail 50

# Look for log entries like:
# "MySQL connection established successfully"
# "Database driver initialized successfully"
```

#### **Step 6.2: Verify Private Endpoint Resolution**

```bash
# Exec into a container to test DNS resolution (if possible)
# Or check connection logs for private IP usage

# Verify from Azure side that connections are coming through private endpoint
az network private-endpoint show \
  --resource-group CLOD1-Subman \
  --name submandb-private-endpoint \
  --query "networkInterfaces[0]" -o json
```

#### **Step 6.3: Test API Endpoints**

```bash
# Test public API access with SSL
curl -X GET https://api.subman.online/api/v1/users/health
curl -X GET https://api.subman.online/api/v1/health

# Verify response and certificate
curl -vI https://api.subman.online/health 2>&1 | grep -E "(SSL|certificate|subject)"
```

---

### **PHASE 7: Secure MySQL - Disable Public Access (10 minutes)**

**⚠️ CRITICAL: Only do this AFTER verifying container app can connect via private endpoint!**

#### **Step 7.1: Disable Public Network Access**

```bash
# IMPORTANT: Test connectivity first!
# Once you disable public access, you won't be able to connect from your local machine

# Disable public access to MySQL
az mysql flexible-server update \
  --resource-group CLOD1-Subman \
  --name submandb \
  --public-network-access Disabled

# Verify
az mysql flexible-server show \
  --resource-group CLOD1-Subman \
  --name submandb \
  --query "{name: name, publicNetworkAccess: network.publicNetworkAccess}" -o table
```

#### **Step 7.2: Remove Firewall Rules (Optional - Clean up)**

```bash
# List firewall rules
az mysql flexible-server firewall-rule list \
  --resource-group CLOD1-Subman \
  --name submandb -o table

# Remove all firewall rules (they're not needed with private endpoint)
az mysql flexible-server firewall-rule delete \
  --resource-group CLOD1-Subman \
  --name submandb \
  --rule-name "AllowAll_2025-10-8_10-16-2" --yes

az mysql flexible-server firewall-rule delete \
  --resource-group CLOD1-Subman \
  --name submandb \
  --rule-name "AllowAllAzureServicesAndResourcesWithinAzureIps_2025-10-8_10-1-0" --yes

az mysql flexible-server firewall-rule delete \
  --resource-group CLOD1-Subman \
  --name submandb \
  --rule-name "ClientIPAddress_2025-10-8_10-15-13" --yes
```

---

### **PHASE 8: Update GitHub Actions Workflow (15 minutes)**

#### **Step 8.1: Update Workflow File**

Update `.github/workflows/docker-build-push.yml` to use the new Container App and environment:

**Changes needed:**
1. Update `CONTAINER_APP_NAME` from `contextalarm-api` to `contextalarm-api-vnet`
2. Update `CONTAINER_APP_ENV` from `contextalarm-env` to `contextalarm-env-vnet`
3. No changes needed to `DB_HOST` - it stays as `submandb.mysql.database.azure.com`
4. Add custom domain binding preservation step

#### **Step 8.2: Create Updated Workflow**

The workflow file needs these changes in the `env` section:

```yaml
env:
  REGISTRY: ghcr.io
  IMAGE_NAME: clod1-cloudweave/api
  CONTAINER_APP_NAME: contextalarm-api-vnet          # CHANGED
  RESOURCE_GROUP: CLOD1-Subman
  CONTAINER_APP_ENV: contextalarm-env-vnet           # CHANGED
```

And add a step after deployment to ensure custom domain is preserved:

```yaml
    - name: Verify Custom Domain and SSL
      run: |
        echo "🔒 Verifying custom domain and SSL configuration..."
        
        # Check if custom domain is bound
        CUSTOM_DOMAINS=$(az containerapp hostname list \
          --name ${{ env.CONTAINER_APP_NAME }} \
          --resource-group ${{ env.RESOURCE_GROUP }} \
          --query "[].name" -o tsv)
        
        if [[ "$CUSTOM_DOMAINS" == *"api.subman.online"* ]]; then
          echo "✅ Custom domain api.subman.online is configured"
        else
          echo "⚠️ Custom domain not found, attempting to re-add..."
          az containerapp hostname add \
            --resource-group ${{ env.RESOURCE_GROUP }} \
            --name ${{ env.CONTAINER_APP_NAME }} \
            --hostname api.subman.online || true
        fi
        
        # Display certificate info
        az containerapp hostname list \
          --resource-group ${{ env.RESOURCE_GROUP }} \
          --name ${{ env.CONTAINER_APP_NAME }} \
          --query "[].{Hostname: name, BindingType: bindingType, CertificateId: certificateId}" \
          --output table
```

#### **Step 8.3: Update GitHub Secrets (if needed)**

**No changes required** for GitHub secrets! The `DB_HOST` remains the same:
- `DB_HOST`: `submandb.mysql.database.azure.com`

The private DNS zone automatically resolves this FQDN to the private IP when accessed from within the VNet.

#### **Step 8.4: Test GitHub Actions Deployment**

```bash
# Commit and push the updated workflow
git add .github/workflows/docker-build-push.yml
git commit -m "Update workflow for VNet-integrated Container App with private endpoint"
git push origin main

# Monitor the deployment
# Go to: https://github.com/CLOD1-cloudweave/api/actions
```

---

### **PHASE 9: Cleanup Old Resources (After Successful Testing)**

**⚠️ Wait 24-48 hours before cleanup to ensure everything works!**

#### **Step 9.1: Delete Old Container App**

```bash
# Delete old container app
az containerapp delete \
  --name contextalarm-api \
  --resource-group CLOD1-Subman \
  --yes

# Verify deletion
az containerapp list \
  --resource-group CLOD1-Subman -o table
```

#### **Step 9.2: Delete Old Environment**

```bash
# Delete old environment
az containerapp env delete \
  --name contextalarm-env \
  --resource-group CLOD1-Subman \
  --yes

# Verify deletion
az containerapp env list \
  --resource-group CLOD1-Subman -o table
```

#### **Step 9.3: Optionally Rename New Resources**

If you want to use the original names:

```bash
# This requires recreation, so optional:
# 1. Delete new resources
# 2. Recreate with original names (contextalarm-api, contextalarm-env)
# 3. Update GitHub Actions back to original names
```

---

## 🧪 **Validation Checklist**

After implementation, verify:

- [ ] Container App is accessible via `https://api.subman.online`
- [ ] SSL certificate shows valid (Let's Encrypt)
- [ ] API endpoints respond correctly
- [ ] Database queries work (check application logs)
- [ ] MySQL public access is disabled
- [ ] Private endpoint shows "Connected" status
- [ ] DNS resolution works (dig/nslookup api.subman.online)
- [ ] GitHub Actions deployment succeeds
- [ ] No public IP access to MySQL (test from external network fails)
- [ ] Container App logs show successful database connections

---

## 🔍 **Troubleshooting Guide**

### **Issue: Container App can't connect to MySQL**

```bash
# Check private endpoint status
az network private-endpoint show \
  --resource-group CLOD1-Subman \
  --name submandb-private-endpoint \
  --query "provisioningState" -o tsv

# Check DNS resolution from VNet perspective
az network private-dns record-set a list \
  --resource-group CLOD1-Subman \
  --zone-name "privatelink.mysql.database.azure.com" -o table

# Verify Container App is in VNet
az containerapp show \
  --name contextalarm-api-vnet \
  --resource-group CLOD1-Subman \
  --query "properties.environmentId" -o tsv
```

### **Issue: SSL certificate not working**

```bash
# Check certificate status
az containerapp hostname list \
  --resource-group CLOD1-Subman \
  --name contextalarm-api-vnet -o table

# Force certificate refresh
az containerapp hostname delete \
  --resource-group CLOD1-Subman \
  --name contextalarm-api-vnet \
  --hostname api.subman.online --yes

az containerapp hostname add \
  --resource-group CLOD1-Subman \
  --name contextalarm-api-vnet \
  --hostname api.subman.online
```

### **Issue: DNS not resolving**

```bash
# Verify DNS zone link
az network private-dns link vnet show \
  --resource-group CLOD1-Subman \
  --zone-name "privatelink.mysql.database.azure.com" \
  --name mysql-dns-link -o table

# Check public DNS propagation
dig api.subman.online
nslookup api.subman.online 8.8.8.8
```

---

## 📊 **Cost Impact Analysis**

| Resource | Current Cost | New Cost | Difference |
|----------|--------------|----------|------------|
| Container Apps | Consumption tier | Consumption tier | No change |
| MySQL Flexible Server | Standard | Standard | No change |
| Private Endpoint | N/A | ~$7.30/month | +$7.30 |
| Private DNS Zone | N/A | ~$0.50/month | +$0.50 |
| **Total Impact** | | | **~$7.80/month** |

---

## 🔐 **Security Benefits Achieved**

✅ **Database isolation**: MySQL not accessible from public internet  
✅ **VNet security**: Traffic between API and DB stays within Azure backbone  
✅ **TLS encryption**: End-to-end encryption maintained  
✅ **Custom domain SSL**: Public API access secured with SSL certificate  
✅ **Zero trust network**: All connections authenticated and authorized  
✅ **Compliance ready**: Meets requirements for PCI-DSS, HIPAA, SOC 2  

---

## 📚 **Reference Commands**

### **Quick Status Check**

```bash
# Check all resources status
az containerapp show --name contextalarm-api-vnet --resource-group CLOD1-Subman --query "{name: name, state: properties.provisioningState, fqdn: properties.configuration.ingress.fqdn}" -o table

az network private-endpoint show --resource-group CLOD1-Subman --name submandb-private-endpoint --query "{name: name, state: provisioningState}" -o table

az mysql flexible-server show --resource-group CLOD1-Subman --name submandb --query "{name: name, state: state, publicAccess: network.publicNetworkAccess}" -o table
```

### **Get Private IP**

```bash
# Get MySQL private IP
az network private-endpoint show \
  --resource-group CLOD1-Subman \
  --name submandb-private-endpoint \
  --query "customDnsConfigs[0].ipAddresses[0]" -o tsv
```

### **View Logs**

```bash
# Container App logs
az containerapp logs show \
  --name contextalarm-api-vnet \
  --resource-group CLOD1-Subman \
  --tail 100 --follow

# MySQL audit logs (if enabled)
az mysql flexible-server parameter show \
  --resource-group CLOD1-Subman \
  --server-name submandb \
  --name audit_log_enabled
```

---

## 📞 **Rollback Plan**

If something goes wrong:

1. **Keep old resources until new setup is verified** (don't delete in Phase 9)
2. **Revert DNS**: Point api.subman.online back to old Container App FQDN
3. **Re-enable MySQL public access**:
   ```bash
   az mysql flexible-server update \
     --resource-group CLOD1-Subman \
     --name submandb \
     --public-network-access Enabled
   ```
4. **Revert GitHub Actions**: Change workflow back to use `contextalarm-api` and `contextalarm-env`

---

## ✅ **Success Criteria**

Implementation is complete when:

- [ ] All validation checklist items pass
- [ ] Production traffic flows through api.subman.online with SSL
- [ ] Database queries succeed via private endpoint
- [ ] MySQL public access is disabled
- [ ] GitHub Actions deploys successfully
- [ ] No errors in Container App logs for 24 hours
- [ ] Response time is similar or better than before
- [ ] Old resources can be safely deleted

---

**Implementation Owner**: DevOps Team  
**Estimated Total Time**: 2.5 - 3 hours  
**Recommended Time**: Off-peak hours or planned maintenance window

