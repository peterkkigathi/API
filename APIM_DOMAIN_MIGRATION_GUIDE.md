# API Management Domain Migration Guide
## Migrating api.subman.online from Container Apps to API Management

---

## 📋 Current Configuration

| Component | Current Value |
|-----------|--------------|
| **Domain** | api.subman.online |
| **Current Target** | contextalarm-api.lemonisland-cacf6fae.westus2.azurecontainerapps.io |
| **New Target** | subman-apim.azure-api.net |
| **API Management** | subman-apim (Consumption tier) |
| **Resource Group** | CLOD1-Subman |
| **Location** | West US 2 |

---

## 🚀 Migration Steps

### Step 1: Update GoDaddy DNS Records (CRITICAL - Do this FIRST!)

⚠️ **IMPORTANT**: Azure requires the CNAME to exist BEFORE you can add the custom domain in the portal.

**Log in to GoDaddy DNS Management:**
1. Go to https://dnsmanagement.godaddy.com/
2. Select domain: `subman.online`
3. Click on "DNS" or "Manage DNS"

**Update the CNAME record for `api` subdomain:**

| Action | Type | Name/Host | Value/Points to | TTL |
|--------|------|-----------|-----------------|-----|
| **DELETE** | CNAME | api | contextalarm-api.lemonisland-cacf6fae.westus2.azurecontainerapps.io | - |
| **ADD** | CNAME | api | 




 | 600 |

**Click Save and wait 5-10 minutes for DNS propagation.**

**Verification command:**
```bash
nslookup api.subman.online
# Should show: api.subman.online canonical name = subman-apim.azure-api.net
```

---

### Step 2: Add Custom Domain in Azure Portal

**You're already on the right page! Here's what to do:**

1. **Type**: Gateway (already selected) ✅

2. **Hostname**: Enter `api.subman.online`

3. **Certificate**: Choose **"Managed certificate"** instead of Key Vault
   - This is FREE and automatically managed by Azure
   - Azure will provision a Let's Encrypt certificate

4. **IMPORTANT for Consumption Tier**: 
   - If "Managed certificate" option is not visible, try using the Azure CLI instead (see Step 3)
   - Consumption tier should support managed certificates, but the portal UI might require Key Vault

5. Click **"Add"** at the bottom

6. Wait 5-15 minutes for:
   - Domain validation
   - SSL certificate provisioning
   - Configuration propagation

---

### Step 3: Alternative Method Using Azure CLI (Recommended for Consumption Tier)

If the portal doesn't work well, use CLI:

```bash
# Add custom domain with managed certificate
az rest --method put \
  --uri "/subscriptions/$(az account show --query id -o tsv)/resourceGroups/CLOD1-Subman/providers/Microsoft.ApiManagement/service/subman-apim/gateways/managed?api-version=2023-05-01-preview" \
  --body '{
    "properties": {
      "customDomains": [
        {
          "hostname": "api.subman.online",
          "negotiateClientCertificate": false,
          "defaultSslBinding": true
        }
      ]
    }
  }'
```

**Or simpler approach:**
```bash
# This should work for Consumption tier
az apim update \
  --name subman-apim \
  --resource-group CLOD1-Subman \
  --set customProperties.Microsoft.WindowsAzure.ApiManagement.Gateway.Proxy.Url=https://api.subman.online
```

---

### Step 4: Verify Custom Domain Configuration

Wait 5-10 minutes after adding the domain, then verify:

```bash
# Check DNS resolution
nslookup api.subman.online

# Test HTTPS endpoint
curl -I https://api.subman.online

# Should return HTTP 200 or 404 (404 is fine, means APIM is responding)
```

---

### Step 5: Remove Custom Domain from Container Apps (Cleanup)

Once the API Management custom domain is working:

```bash
# Remove custom domain from Container App
az containerapp hostname delete \
  --resource-group CLOD1-Subman \
  --name contextalarm-api \
  --hostname api.subman.online
```

---

## 🔐 SSL Certificate Options for Consumption Tier

### Option 1: Managed Certificate (Recommended - FREE)
- ✅ FREE
- ✅ Auto-renewal
- ✅ Let's Encrypt certificate
- ❌ May require CLI instead of portal

### Option 2: Azure Key Vault Certificate
- ✅ Full control over certificate
- ✅ Can use custom CA
- ❌ Requires Key Vault setup
- ❌ Additional cost
- ❌ Manual renewal management

**For this migration, use Managed Certificate if possible.**

---

## ⚠️ Important Notes for Consumption Tier

1. **Only 1 custom domain** is supported on Gateway endpoint
2. **No custom domains** for Developer Portal or Management endpoint
3. **Managed certificates** should be supported, but portal UI might be limited
4. **DNS validation** is required before adding domain
5. **Propagation time**: Allow 10-15 minutes for full activation

---

## 🧪 Testing After Migration

### Test API endpoints:
```bash
# Test with new domain
curl -X GET https://api.subman.online/health
curl -X GET https://api.subman.online/api/users

# Compare with old Azure endpoint
curl -X GET https://subman-apim.azure-api.net/health
```

### Test in Postman:
1. Replace `https://contextalarm-api.lemonisland-cacf6fae.westus2.azurecontainerapps.io` 
2. With `https://api.subman.online`
3. All endpoints should work the same way

---

## 📊 Migration Checklist

- [ ] Step 1: Update CNAME in GoDaddy (api → subman-apim.azure-api.net)
- [ ] Wait 5-10 min for DNS propagation
- [ ] Verify DNS: `nslookup api.subman.online`
- [ ] Step 2: Add custom domain in Azure Portal OR use CLI
- [ ] Wait 10-15 min for SSL provisioning
- [ ] Step 3: Test HTTPS endpoint: `curl -I https://api.subman.online`
- [ ] Step 4: Update frontend/client apps to use new domain (if needed)
- [ ] Step 5: Remove custom domain from Container App
- [ ] Step 6: Monitor for 24 hours to ensure stability

---

## 🆘 Troubleshooting

### "Custom domain name cannot be added"
- ✅ Ensure CNAME is already configured in GoDaddy
- ✅ Wait longer for DNS propagation (try 30 minutes)
- ✅ Verify CNAME with: `nslookup api.subman.online 8.8.8.8`

### "Certificate provisioning failed"
- ✅ Ensure domain resolves correctly
- ✅ Check that port 80 is accessible (for Let's Encrypt validation)
- ✅ Try using Key Vault certificate instead

### Portal says "Key Vault required" for Consumption tier
- ✅ This might be a portal limitation
- ✅ Use Azure CLI method instead (Step 3)
- ✅ Or create a simple Key Vault and upload a certificate

### SSL certificate not trusted
- ✅ Wait 15 minutes for certificate provisioning
- ✅ Clear browser cache
- ✅ Check certificate details in browser

---

## 📞 Need Help?

If you encounter issues:
1. Check Azure Portal → API Management → Custom domains → Status
2. Review Activity Log for error messages
3. Verify DNS with multiple DNS servers
4. Check API Management health in Azure Portal

---

**Last Updated**: October 23, 2025
**Migration Status**: Ready to proceed





