# 🌐 Custom Domain Setup Guide: api.subman.online

## Overview
Configure your custom domain `api.subman.online` with Azure Container Apps and get **FREE automatic HTTPS/SSL certificate**.

---

## Step 1: Configure DNS Records in GoDaddy

### 📝 DNS Records to Add

Login to your GoDaddy account and add these DNS records for `subman.online`:

#### Option A: CNAME Record (Recommended)
```
Type: CNAME
Name: api
Value: contextalarm-api.delightfulsea-0c7e8b33.westus2.azurecontainerapps.io
TTL: 600 (or default)
```

#### Option B: A Record (Alternative)
```
Type: A
Name: api
Value: 20.120.197.52
TTL: 600 (or default)
```

**💡 Recommendation**: Use **CNAME** as it's more flexible if Azure changes the underlying infrastructure.

### How to Add in GoDaddy:
1. Go to https://dcc.godaddy.com/manage/dns
2. Select your domain `subman.online`
3. Click "Add" or "Add Record"
4. Choose record type (CNAME or A)
5. Fill in the details above
6. Click "Save"

---

## Step 2: Verify DNS Propagation

After adding the DNS record, wait 5-10 minutes and verify:

```bash
# Check if DNS has propagated
nslookup api.subman.online

# Or use dig
dig api.subman.online

# Expected result for CNAME:
# api.subman.online → contextalarm-api.delightfulsea-0c7e8b33.westus2.azurecontainerapps.io

# Expected result for A record:
# api.subman.online → 20.120.197.52
```

---

## Step 3: Add Custom Domain to Container App

Once DNS has propagated, run this command:

```bash
az containerapp hostname add \
  --name contextalarm-api \
  --resource-group CLOD1-Subman \
  --hostname api.subman.online
```

This will:
- ✅ Validate that DNS points to your Container App
- ✅ Add the custom domain to your app
- ⏳ Prepare for SSL certificate binding

---

## Step 4: Bind FREE Managed SSL Certificate

Azure Container Apps provides **FREE managed SSL certificates**:

```bash
az containerapp hostname bind \
  --name contextalarm-api \
  --resource-group CLOD1-Subman \
  --hostname api.subman.online \
  --environment contextalarm-env \
  --validation-method CNAME
```

This will:
- ✅ Request a FREE SSL/TLS certificate from Azure
- ✅ Automatically renew before expiration
- ✅ Enable HTTPS on your custom domain

**Note**: Certificate provisioning can take 5-15 minutes.

---

## Step 5: Verify HTTPS is Working

Test your custom domain:

```bash
# Test HTTP (will redirect to HTTPS)
curl -I http://api.subman.online/health

# Test HTTPS
curl https://api.subman.online/health

# Pretty print the health check
curl https://api.subman.online/health | jq .
```

Expected response:
```json
{
  "service": "SubManager API",
  "status": "healthy",
  "timestamp": "2025-10-08T15:20:00Z",
  "uptime": "250ns",
  "version": "v1.2.0"
}
```

---

## Step 6: Update GitHub Workflow (Optional)

You can add a step to automatically configure custom domains in your CI/CD:

Add to `.github/workflows/docker-build-push.yml` after deployment:

```yaml
    - name: Configure Custom Domain
      run: |
        echo "🌐 Configuring custom domain..."
        
        # Add custom domain if not already added
        az containerapp hostname list \
          --name ${{ env.CONTAINER_APP_NAME }} \
          --resource-group ${{ env.RESOURCE_GROUP }} \
          --query "[?name=='api.subman.online']" -o tsv || \
        az containerapp hostname add \
          --name ${{ env.CONTAINER_APP_NAME }} \
          --resource-group ${{ env.RESOURCE_GROUP }} \
          --hostname api.subman.online
        
        echo "✅ Custom domain configured!"
```

---

## Complete Setup Commands (Run in Order)

### 1. Wait for DNS Propagation
```bash
# Check DNS
nslookup api.subman.online
```

### 2. Add Custom Domain
```bash
az containerapp hostname add \
  --name contextalarm-api \
  --resource-group CLOD1-Subman \
  --hostname api.subman.online
```

### 3. Bind SSL Certificate
```bash
az containerapp hostname bind \
  --name contextalarm-api \
  --resource-group CLOD1-Subman \
  --hostname api.subman.online \
  --environment contextalarm-env \
  --validation-method CNAME
```

### 4. Verify
```bash
curl https://api.subman.online/health
```

---

## Troubleshooting

### Issue: "DNS validation failed"
**Cause**: DNS hasn't propagated yet  
**Solution**: Wait 10-15 minutes and try again. Check DNS with `nslookup api.subman.online`

### Issue: "Certificate binding failed"
**Cause**: Container Apps environment doesn't have custom domain verification  
**Solution**: Use CNAME validation method (already in commands above)

### Issue: "502 Bad Gateway"
**Cause**: App isn't responding on port 9090  
**Solution**: Check container logs:
```bash
az containerapp logs show \
  --name contextalarm-api \
  --resource-group CLOD1-Subman \
  --follow
```

### Issue: Certificate not auto-renewing
**Cause**: Rarely happens, but certificate auto-renewal might fail  
**Solution**: Azure automatically handles renewals, but you can manually re-bind:
```bash
az containerapp hostname bind \
  --name contextalarm-api \
  --resource-group CLOD1-Subman \
  --hostname api.subman.online \
  --environment contextalarm-env \
  --validation-method CNAME
```

---

## DNS Configuration Examples

### If you're using GoDaddy:
1. Log in to GoDaddy
2. Go to "My Products" → "DNS"
3. Click on your domain `subman.online`
4. Add CNAME record:
   - **Type**: CNAME
   - **Name**: api
   - **Value**: contextalarm-api.delightfulsea-0c7e8b33.westus2.azurecontainerapps.io
   - **TTL**: 600 seconds

### If you're using Cloudflare:
1. Log in to Cloudflare
2. Select your domain
3. Go to DNS settings
4. Add CNAME record:
   - **Type**: CNAME
   - **Name**: api
   - **Target**: contextalarm-api.delightfulsea-0c7e8b33.westus2.azurecontainerapps.io
   - **Proxy status**: DNS only (grey cloud) - **Important!**
   - **TTL**: Auto

**Note for Cloudflare**: Disable the proxy (orange cloud) for the initial setup. You can enable it after SSL is working.

---

## Security Features

### Automatic HTTPS Redirect
Azure Container Apps automatically redirects HTTP → HTTPS once SSL is configured.

### TLS Version
- Minimum TLS version: 1.2
- Supports TLS 1.3
- Strong cipher suites only

### Certificate Details
- **Issuer**: DigiCert (via Azure)
- **Validity**: 90 days
- **Auto-renewal**: 30 days before expiration
- **Cost**: FREE ✅

---

## Multiple Domains (Optional)

You can add multiple domains to the same app:

```bash
# Add www subdomain
az containerapp hostname add \
  --name contextalarm-api \
  --resource-group CLOD1-Subman \
  --hostname www.subman.online

# Bind SSL
az containerapp hostname bind \
  --name contextalarm-api \
  --resource-group CLOD1-Subman \
  --hostname www.subman.online \
  --environment contextalarm-env \
  --validation-method CNAME
```

---

## Monitoring Your Domain

### Check SSL Certificate Status
```bash
az containerapp hostname list \
  --name contextalarm-api \
  --resource-group CLOD1-Subman \
  --output table
```

### Check Certificate Expiration
```bash
echo | openssl s_client -servername api.subman.online -connect api.subman.online:443 2>/dev/null | openssl x509 -noout -dates
```

### Test SSL Configuration
```bash
# Using SSL Labs
# Visit: https://www.ssllabs.com/ssltest/analyze.html?d=api.subman.online

# Or use testssl.sh
testssl.sh https://api.subman.online
```

---

## Update Your Application URLs

After custom domain is configured, update these:

### 1. Frontend Configuration
Update your frontend to use the new domain:
```javascript
const API_URL = 'https://api.subman.online';
```

### 2. Stripe Webhooks
Update webhook URL in Stripe dashboard:
```
https://api.subman.online/api/stripe/webhook
```

### 3. OAuth Redirect URIs
Update authorized redirect URIs in Google Console:
```
https://api.subman.online/auth/callback
```

### 4. CORS Settings
Update CORS in your `main.go` if needed:
```go
config := cors.DefaultConfig()
config.AllowOrigins = []string{
    "https://subman.online",
    "https://www.subman.online",
    "https://api.subman.online",
}
```

---

## Cost

| Item | Cost |
|------|------|
| Custom Domain | FREE ✅ |
| SSL Certificate | FREE ✅ |
| Certificate Renewal | FREE ✅ |
| Container Apps Hosting | $0-5/month (free tier) ✅ |

**Total**: Still within FREE tier! 🎉

---

## Summary

Once you complete these steps, you'll have:

- ✅ Custom domain: `api.subman.online`
- ✅ HTTPS with automatic SSL certificate
- ✅ Auto-renewing certificate (FREE)
- ✅ Automatic HTTP → HTTPS redirect
- ✅ Professional API endpoint for your app

Your API will be accessible at:
```
https://api.subman.online
```

Health check:
```
https://api.subman.online/health
```

---

## Quick Reference Commands

```bash
# Add domain
az containerapp hostname add --name contextalarm-api --resource-group CLOD1-Subman --hostname api.subman.online

# Bind SSL
az containerapp hostname bind --name contextalarm-api --resource-group CLOD1-Subman --hostname api.subman.online --environment contextalarm-env --validation-method CNAME

# List domains
az containerapp hostname list --name contextalarm-api --resource-group CLOD1-Subman

# Remove domain (if needed)
az containerapp hostname delete --name contextalarm-api --resource-group CLOD1-Subman --hostname api.subman.online

# Test
curl https://api.subman.online/health
```

---

## Next Steps

1. ✅ Add DNS record in GoDaddy
2. ⏳ Wait 5-10 minutes for DNS propagation
3. ✅ Run the commands to add custom domain and bind SSL
4. ✅ Test with `curl https://api.subman.online/health`
5. ✅ Update your frontend and integrations to use new domain

🎊 That's it! Your API will be live on your custom domain with HTTPS!
