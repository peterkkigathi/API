# Frontend & Backend GitHub Actions - Configuration Complete ✅

## 📦 **Both Repositories Configured**

### **Backend (API) Repository:**
- **Repo**: `CLOD1-cloudweave/api`
- **Workflow**: `.github/workflows/docker-build-push.yml`
- **Container App**: `contextalarm-api`
- **Status**: ✅ Ready

### **Frontend Repository:**
- **Repo**: `CLOD1-cloudweave/frontend`
- **Workflow**: `.github/workflows/azure-container-apps.yml`
- **Container App**: `contextalarm-frontend`
- **Status**: ✅ Ready

---

## 🔐 **Shared Azure Service Principal**

Both repositories now use the **same service principal**:

```json
{
  "clientId": "********-****-****-****-************",
  "clientSecret": "****************************************",
  "subscriptionId": "672cae94-d4b3-4359-919c-3e8a1a2ddade",
  "tenantId": "c3ae45d4-7bfb-4d27-96d2-c2e16af79da6"
}
```
**Note:** Actual credentials are stored securely in GitHub Secrets as `AZURE_CREDENTIALS`

**Permissions:**
- Role: `Contributor`
- Scope: `/subscriptions/672cae94-d4b3-4359-919c-3e8a1a2ddade/resourceGroups/CLOD1-Subman`
- Can manage both container apps in the VNet environment

---

## 📋 **Workflow Configuration Comparison**

| Setting | Backend (API) | Frontend | Status |
|---------|---------------|----------|--------|
| **Container App** | `contextalarm-api` | `contextalarm-frontend` | ✅ |
| **Resource Group** | `CLOD1-Subman` | `CLOD1-Subman` | ✅ |
| **Environment** | `contextalarm-env` | `contextalarm-env` | ✅ VNet |
| **Image Registry** | `ghcr.io` | `ghcr.io` | ✅ |
| **Ingress Port** | `9090` | `80` | ✅ |
| **Replicas** | `0-3` | `0-3` | ✅ |
| **CPU/Memory** | `0.25/0.5Gi` | `0.25/0.5Gi` | ✅ |

---

## 🎯 **Backend (API) Workflow**

### **Environment Variables Set:**
```yaml
env:
  REGISTRY: ghcr.io
  IMAGE_NAME: clod1-cloudweave/api
  CONTAINER_APP_NAME: contextalarm-api
  RESOURCE_GROUP: CLOD1-Subman
  CONTAINER_APP_ENV: contextalarm-env
```

### **Deployment Process:**
1. **Test** → Run Go tests
2. **Build** → Build Go app + Docker image
3. **Push** → Push to GHCR
4. **Deploy** → Update container app with:
   - New image
   - All environment variables (DB, Redis, Stripe, etc.)
   - Ingress on port 9090
   - VNet-integrated environment

### **Secrets Used (26 total):**
- `AZURE_CREDENTIALS` ✅ Updated
- `GHCR_TOKEN` ✅
- `DB_HOST`, `DB_PORT`, `DB_USER`, `DB_PASSWORD`, `DB_NAME` ✅
- `REDIS_HOST`, `REDIS_PORT`, `REDIS_PASSWORD` ✅
- `JWT_SECRET` ✅
- `GEMINI_API_KEY`, `GEMINI_MODEL` ✅
- `GOOGLE_CLIENT_ID`, `GOOGLE_CLIENT_SECRET` ✅
- `TWILIO_ACCOUNT_SID`, `TWILIO_AUTH_TOKEN`, `TWILIO_PHONE_NUMBER` ✅
- `STRIPE_SECRET_KEY`, `STRIPE_PUBLISHABLE_KEY`, `STRIPE_WEBHOOK_SECRET`, `STRIPE_PRO_PLAN_PRICE_ID` ✅

---

## 🎨 **Frontend Workflow**

### **Environment Variables Set:**
```yaml
env:
  REGISTRY: ghcr.io
  IMAGE_NAME: clod1-cloudweave/frontend
  CONTAINER_APP_NAME: contextalarm-frontend
  RESOURCE_GROUP: CLOD1-Subman
  CONTAINER_APP_ENV: contextalarm-env
```

### **Deployment Process:**
1. **Test** → Validate project structure, Dockerfile, security
2. **Build** → Build Next.js app + Docker image with build args:
   - `NEXT_PUBLIC_API_BASE_URL=https://api.subman.online/v1`
   - `NEXT_PUBLIC_GOOGLE_CLIENT_ID`
   - `NEXT_PUBLIC_STRIPE_PUBLISHABLE_KEY`
   - `NEXT_PUBLIC_STRIPE_PRICE_ID`
3. **Push** → Push to GHCR
4. **Deploy** → Update container app with:
   - New image
   - Ingress on port 80
   - VNet-integrated environment

### **Secrets Used (11 total):**
- `AZURE_CREDENTIALS` ✅ Updated
- `GHCR_TOKEN` ✅
- `NEXT_PUBLIC_GOOGLE_CLIENT_ID` ✅
- `NEXT_PUBLIC_STRIPE_PUBLISHABLE_KEY` ✅
- `NEXT_PUBLIC_STRIPE_PRICE_ID` ✅
- `AZURE_CONTAINER_NAME`, `AZURE_CONTAINER_PASSWORD`, `AZURE_CONTAINER_SERVER`, `AZURE_CONTAINER_USERNAME` (legacy, not used)
- `RESOURCE_GROUP` ✅

---

## ✅ **What's Configured**

### **Azure Infrastructure:**
- [x] VNet-integrated Container Apps Environment (`contextalarm-env`)
- [x] API Container App (`contextalarm-api`) created
- [x] Frontend Container App (`contextalarm-frontend`) created
- [x] MySQL Private Endpoint configured (`10.0.4.4`)
- [x] Private DNS Zone linked
- [x] Service Principal with proper permissions

### **GitHub Backend (API):**
- [x] Service principal updated
- [x] All 26 secrets verified
- [x] Workflow configured for VNet environment
- [x] DB_HOST points to MySQL (DNS routes to private IP)

### **GitHub Frontend:**
- [x] Service principal updated
- [x] All secrets verified
- [x] Workflow configured for VNet environment
- [x] Build args include API URL (`api.subman.online`)

---

## 🚀 **Deployment Commands**

### **Deploy Both Apps:**

```bash
# Deploy Backend (API)
cd ~/Personal_Projects/AIP/API
gh workflow run docker-build-push.yml --repo CLOD1-cloudweave/api --ref main

# Deploy Frontend
cd ~/Personal_Projects/AIP/fe5/context-alarm-app
gh workflow run azure-container-apps.yml --repo CLOD1-cloudweave/frontend --ref main
```

### **Or trigger via Git push:**

```bash
# Backend
cd ~/Personal_Projects/AIP/API
git commit --allow-empty -m "Deploy API to VNet environment"
git push origin main

# Frontend
cd ~/Personal_Projects/AIP/fe5/context-alarm-app
git commit --allow-empty -m "Deploy Frontend to VNet environment"
git push origin main
```

---

## 📊 **Monitoring Deployments**

### **Watch Workflow Runs:**

```bash
# Backend
gh run watch --repo CLOD1-cloudweave/api

# Frontend
gh run watch --repo CLOD1-cloudweave/frontend
```

### **Check Container App Status:**

```bash
# API
az containerapp show \
  --name contextalarm-api \
  --resource-group CLOD1-Subman \
  --query "{name: name, state: properties.runningStatus, url: properties.configuration.ingress.fqdn}"

# Frontend
az containerapp show \
  --name contextalarm-frontend \
  --resource-group CLOD1-Subman \
  --query "{name: name, state: properties.runningStatus, url: properties.configuration.ingress.fqdn}"
```

### **View Logs:**

```bash
# API logs
az containerapp logs show \
  --name contextalarm-api \
  --resource-group CLOD1-Subman \
  --tail 50 --follow

# Frontend logs
az containerapp logs show \
  --name contextalarm-frontend \
  --resource-group CLOD1-Subman \
  --tail 50 --follow
```

---

## 🎯 **Complete Deployment Flow**

```
┌──────────────────────────────────────────────────────────┐
│  1. Configure DNS in GoDaddy                             │
│     - api.subman.online → API Container App              │
│     - subman.online → Frontend Container App             │
│     - TXT records for verification                       │
└──────────────────────────────────────────────────────────┘
                         ↓
┌──────────────────────────────────────────────────────────┐
│  2. Wait for DNS Propagation (5-30 min)                  │
│     - dig api.subman.online                              │
│     - dig subman.online                                  │
└──────────────────────────────────────────────────────────┘
                         ↓
┌──────────────────────────────────────────────────────────┐
│  3. Bind SSL Certificates                                │
│     - API: api.subman.online                             │
│     - Frontend: subman.online                            │
└──────────────────────────────────────────────────────────┘
                         ↓
┌──────────────────────────────────────────────────────────┐
│  4. Deploy Backend & Frontend                            │
│     - Trigger GitHub Actions workflows                   │
│     - Build & push Docker images                         │
│     - Update container apps                              │
└──────────────────────────────────────────────────────────┘
                         ↓
┌──────────────────────────────────────────────────────────┐
│  5. Verify Everything Works                              │
│     - Test API endpoints                                 │
│     - Test frontend UI                                   │
│     - Verify database connectivity (private endpoint)    │
└──────────────────────────────────────────────────────────┘
                         ↓
┌──────────────────────────────────────────────────────────┐
│  6. Lock Down MySQL                                      │
│     - Disable public network access                      │
│     - Remove firewall rules                              │
│     - All traffic via private endpoint                   │
└──────────────────────────────────────────────────────────┘
```

---

## 🔒 **Security Features**

### **Backend (API):**
- ✅ All secrets managed via GitHub Secrets
- ✅ Database connection via private endpoint
- ✅ TLS encryption for MySQL
- ✅ SSL certificate for api.subman.online
- ✅ VNet isolation

### **Frontend:**
- ✅ Build-time environment variables (NEXT_PUBLIC_*)
- ✅ No backend secrets exposed to browser
- ✅ SSL certificate for subman.online
- ✅ VNet isolation
- ✅ Communicates with API via HTTPS

---

## 📝 **Summary**

### **✅ Completed:**
1. Updated Azure Service Principal for both repositories
2. Verified all GitHub secrets (API: 26, Frontend: 11)
3. Confirmed workflow configurations
4. Container apps created in VNet environment
5. MySQL private endpoint configured
6. Ready for deployment

### **⏳ Pending:**
1. Configure DNS in GoDaddy
2. Wait for DNS propagation
3. Bind SSL certificates
4. Trigger deployments
5. Verify functionality
6. Lock down MySQL

### **🎯 Next Step:**
**Configure DNS in GoDaddy** using the instructions in `GODADDY_DNS_CONFIGURATION.md`

---

## 🆘 **Troubleshooting**

### **If API deployment fails:**
- Check `AZURE_CREDENTIALS` secret is set
- Verify `DB_HOST` is `submandb.mysql.database.azure.com`
- Check service principal has Contributor role
- Review workflow logs in GitHub Actions

### **If Frontend deployment fails:**
- Check `AZURE_CREDENTIALS` secret is set
- Verify build args are correct (API URL)
- Ensure `NEXT_PUBLIC_*` secrets are set
- Review workflow logs in GitHub Actions

### **If apps can't connect to database:**
- Verify container apps are in VNet environment
- Check private DNS zone is linked
- Ensure DB_HOST hasn't changed
- MySQL public access can remain enabled until verified

---

**Both repositories are now ready to deploy to the VNet-integrated environment!** 🚀
