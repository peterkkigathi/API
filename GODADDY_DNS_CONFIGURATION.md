# DNS Configuration Guide for GoDaddy

## 🌐 **DNS Records to Configure in GoDaddy**

### **Domain: subman.online**

| Type | Name/Host | Value/Points to | TTL | Purpose |
|------|-----------|-----------------|-----|---------|
| **CNAME** | `api` | `contextalarm-api.lemonisland-cacf6fae.westus2.azurecontainerapps.io` | 600 | API endpoint |
| **A** | `@` or blank | `20.3.58.53` | 600 | Frontend (root domain) - Static IP |
| **TXT** | `asuid.api` | `11FFF3E705E0BECA1BB0FE8CDB108C17BC449B9027F1DA99865966E004D13BB7` | 600 | API domain verification |
| **TXT** | `asuid` | `11FFF3E705E0BECA1BB0FE8CDB108C17BC449B9027F1DA99865966E004D13BB7` | 600 | Frontend domain verification |

---

## 📋 **Step-by-Step Instructions for GoDaddy**

### **1. Log in to GoDaddy**
- Go to https://dnsmanagement.godaddy.com/
- Find your domain: `subman.online`
- Click on DNS

### **2. Update API Domain (api.subman.online)**

**Delete old CNAME record (if exists):**
- Find existing CNAME for `api`
- Delete the old record pointing to `delightfulsea-*.westus2.azurecontainerapps.io`

**Add new CNAME record:**
```
Type: CNAME
Name: api
Value: contextalarm-api.lemonisland-cacf6fae.westus2.azurecontainerapps.io
TTL: 600 seconds (10 minutes)
```

**Add TXT verification record:**
```
Type: TXT
Name: asuid.api
Value: 11FFF3E705E0BECA1BB0FE8CDB108C17BC449B9027F1DA99865966E004D13BB7
TTL: 600 seconds
```

### **3. Update Frontend Domain (subman.online)**

**Delete old CNAME record (if exists):**
- Find existing CNAME for `@` or root domain
- Delete the old record

**Add new A record:**
```
Type: A
Name: @ (or leave blank for root domain)
Value: 20.3.58.53
TTL: 600 seconds
```

**Note:** Using A record instead of CNAME for root domain (GoDaddy limitation). This points to the Container Apps Environment static IP which routes to both frontend and API apps.

**Add TXT verification record:**
```
Type: TXT
Name: asuid
Value: 11FFF3E705E0BECA1BB0FE8CDB108C17BC449B9027F1DA99865966E004D13BB7
TTL: 600 seconds
```

### **4. Save Changes**
- Click "Save" or "Save Changes"
- DNS propagation can take 5-30 minutes

---

## ✅ **Verification Commands**

After updating DNS, wait 5-10 minutes and run these commands to verify:

```bash
# Check API domain
dig api.subman.online
nslookup api.subman.online

# Check Frontend domain  
dig subman.online
nslookup subman.online

# Check TXT records
dig TXT asuid.api.subman.online
dig TXT asuid.subman.online
```

---

## 🔐 **Database Configuration - NO CHANGES NEEDED!**

### **Current Setup:**
- **MySQL Server**: `submandb.mysql.database.azure.com`
- **Private IP**: `10.0.4.4`
- **Private DNS Zone**: `privatelink.mysql.database.azure.com`

### **How it works:**
1. Your app uses hostname: `submandb.mysql.database.azure.com`
2. Container Apps are in VNet with Private DNS zone linked
3. DNS automatically resolves `submandb.mysql.database.azure.com` → `10.0.4.4` (private IP)
4. Traffic goes through private endpoint (never leaves Azure backbone)

### **GitHub Secrets - Keep As-Is:**
```
DB_HOST=submandb.mysql.database.azure.com  ✅ NO CHANGE NEEDED
DB_PORT=3306                                ✅ NO CHANGE NEEDED
DB_USER=<your-username>
DB_PASSWORD=<your-password>
DB_NAME=<your-database>
```

**The hostname stays the same!** The magic happens at the DNS level within the VNet.

---

## 🚀 **Next Steps After DNS Configuration**

1. **Wait for DNS propagation** (5-30 minutes)

2. **Bind SSL certificates:**
```bash
# API SSL binding
az containerapp hostname bind \
  --resource-group CLOD1-Subman \
  --name contextalarm-api \
  --hostname api.subman.online \
  --environment contextalarm-env \
  --validation-method CNAME

# Frontend SSL binding
az containerapp hostname bind \
  --resource-group CLOD1-Subman \
  --name contextalarm-frontend \
  --hostname subman.online \
  --environment contextalarm-env \
  --validation-method CNAME
```

3. **Trigger GitHub Actions deployment:**
```bash
# Commit and push to trigger deployment
git commit --allow-empty -m "Trigger deployment to VNet environment"
git push origin main
```

4. **Verify SSL certificates** (wait 5-10 min after binding):
```bash
curl -I https://api.subman.online
curl -I https://subman.online
```

---

## 📊 **Summary of Changes**

### **What Changed:**
- ✅ Container Apps Environment: Now VNet-integrated
- ✅ MySQL Access: Now via Private Endpoint (10.0.4.4)
- ✅ Default Domain: Changed from `delightfulsea-*` to `lemonisland-*`

### **What Stayed the Same:**
- ✅ DB_HOST: Still `submandb.mysql.database.azure.com`
- ✅ Custom Domains: Still `api.subman.online` and `subman.online`
- ✅ All GitHub Secrets: No changes needed
- ✅ Application Code: No changes needed

### **Security Benefits:**
- 🔒 MySQL not accessible from internet
- 🔒 All API ↔ DB traffic stays within Azure VNet
- 🔒 TLS encryption maintained
- 🔒 SSL certificates on custom domains

---

## ⏰ **Timeline**

| Step | Time | Status |
|------|------|--------|
| Update GoDaddy DNS | 5 min | ⏳ Pending |
| DNS Propagation | 5-30 min | ⏳ Waiting |
| Bind SSL Certificates | 2 min | ⏳ Pending |
| SSL Certificate Provisioning | 5-10 min | ⏳ Waiting |
| Deploy via GitHub Actions | 3-5 min | ⏳ Pending |
| **Total** | **20-50 min** | |

---

## 🆘 **Troubleshooting**

### **If DNS doesn't resolve:**
- Check TTL and wait longer
- Flush local DNS: `sudo systemd-resolve --flush-caches`
- Use Google DNS to test: `nslookup api.subman.online 8.8.8.8`

### **If SSL binding fails:**
- Ensure DNS is fully propagated first
- Check TXT records are correct
- Retry binding command after 5 minutes

### **If app can't connect to database:**
- Verify environment is VNet-integrated
- Check private DNS zone is linked to VNet
- Ensure DB_HOST is still `submandb.mysql.database.azure.com`

