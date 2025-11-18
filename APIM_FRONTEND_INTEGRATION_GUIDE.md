# Frontend Integration Guide - Using API Management

**Date:** October 23, 2025  
**Status:** ✅ Ready to Use

---

## 🎯 Overview

Your API is now accessible through Azure API Management with:
- ✅ **CORS configured** for `https://subman.online`
- ✅ **Rate limiting** capabilities
- ✅ **Analytics** and monitoring
- ✅ **Direct access** (no custom domain needed)

---

## 🔗 API Endpoints

### **Old (Direct Container Apps):**
```
https://api.subman.online/[endpoint]
```

### **New (Through API Management):**
```
https://subman-apim.azure-api.net/subman/[endpoint]
```

**Note:** Add `/subman` prefix to all endpoints!

---

## 📝 Frontend Code Changes

### **Change 1: Update API Base URL**

**Before:**
```javascript
const API_BASE_URL = 'https://api.subman.online';

// Example calls
fetch(`${API_BASE_URL}/users`)
fetch(`${API_BASE_URL}/subscriptions`)
fetch(`${API_BASE_URL}/dashboard`)
```

**After:**
```javascript
const API_BASE_URL = 'https://subman-apim.azure-api.net/subman';

// Same calls - just different base URL
fetch(`${API_BASE_URL}/users`)
fetch(`${API_BASE_URL}/subscriptions`)
fetch(`${API_BASE_URL}/dashboard`)
```

---

## ✅ CORS Configuration

CORS is **already configured** in APIM to allow:
- ✅ `https://subman.online` (production)
- ✅ `http://localhost:3000` (development)
- ✅ `http://localhost:5173` (Vite development)

**Allowed Methods:**
- GET, POST, PUT, DELETE, PATCH, OPTIONS

**Allowed Headers:**
- All headers (`*`)

**Credentials:**
- ✅ Enabled (`allow-credentials: true`)

---

## 🧪 Testing

### **Test 1: CORS Preflight**
```bash
curl -H "Origin: https://subman.online" \
     -H "Access-Control-Request-Method: GET" \
     -X OPTIONS \
     https://subman-apim.azure-api.net/subman/health
```

**Expected:** CORS headers in response ✅

### **Test 2: Actual API Call**
```javascript
// From browser console on https://subman.online
fetch('https://subman-apim.azure-api.net/subman/health')
  .then(r => r.json())
  .then(d => console.log('✅ Success:', d))
  .catch(e => console.error('❌ Error:', e));
```

### **Test 3: With Credentials**
```javascript
fetch('https://subman-apim.azure-api.net/subman/users', {
  credentials: 'include',
  headers: {
    'Authorization': 'Bearer YOUR_TOKEN',
    'Content-Type': 'application/json'
  }
})
```

---

## 🔑 Subscription Key (If Required)

If you get a `401 Access denied due to missing subscription key` error:

### **Option 1: Wait (Recommended)**
The subscription requirement was disabled, but might take 5-10 minutes to propagate. Try again later.

### **Option 2: Add Subscription Key Header**
If required, add this header to your requests:

```javascript
fetch('https://subman-apim.azure-api.net/subman/users', {
  headers: {
    'Ocp-Apim-Subscription-Key': 'YOUR_SUBSCRIPTION_KEY',
    'Content-Type': 'application/json'
  }
})
```

**To get a subscription key:**
1. Go to Azure Portal → subman-apim → Subscriptions
2. Create or view existing subscription
3. Copy the Primary Key

---

## 🔄 Migration Strategy

### **Gradual Migration (Recommended):**

**Step 1:** Keep both endpoints working
```javascript
const USE_APIM = process.env.REACT_APP_USE_APIM === 'true';
const API_BASE_URL = USE_APIM 
  ? 'https://subman-apim.azure-api.net/subman'
  : 'https://api.subman.online';
```

**Step 2:** Test in development with APIM

**Step 3:** Deploy to production with feature flag

**Step 4:** Monitor for issues

**Step 5:** Remove old endpoint once stable

---

## 📊 What You Get with APIM

| Feature | Direct Container Apps | Through APIM |
|---------|---------------------|--------------|
| **URL** | `api.subman.online` | `subman-apim.azure-api.net/subman` |
| **CORS** | ✅ Working | ✅ Configured |
| **Rate Limiting** | ❌ No | ✅ Yes (configurable) |
| **Analytics** | ❌ Limited | ✅ Full analytics |
| **Request Throttling** | ❌ No | ✅ Yes |
| **API Caching** | ❌ No | ✅ Available |
| **Custom Policies** | ❌ No | ✅ Yes |
| **Monitoring** | ⚠️ Basic | ✅ Advanced |

---

## ⚙️ Rate Limiting Configuration

**Currently:** No rate limits applied (unlimited)

**To add rate limits** (do this in Azure Portal or CLI):

```xml
<rate-limit calls="100" renewal-period="60" />
<!-- 100 calls per 60 seconds -->
```

**Example policies you can add:**
- Rate limiting per IP
- Rate limiting per user
- Request throttling
- Response caching
- Request/response transformation

---

## 🐛 Troubleshooting

### **Issue: CORS error**
**Solution:** 
- Check browser console for specific error
- Verify origin is `https://subman.online`
- Ensure you're not using `http://` in production

### **Issue: 401 Subscription Key Required**
**Solution:**
- Wait 5-10 minutes for cache to clear
- Or add subscription key header (see above)

### **Issue: 404 Not Found**
**Solution:**
- Ensure you added `/subman` prefix
- Check endpoint path is correct
- Example: `/subman/users` not `/users`

### **Issue: Slow Response**
**Solution:**
- APIM adds ~50-100ms latency (normal)
- Check Azure APIM status
- Consider enabling caching for GET requests

---

## 📈 Monitoring & Analytics

**View API usage in Azure Portal:**
1. Go to: CLOD1-Subman → subman-apim
2. Click: **Analytics** (left menu)
3. See:
   - Request counts
   - Response times
   - Error rates
   - Top APIs
   - Geographic distribution

---

## 🔒 Security Best Practices

1. **Always use HTTPS** - Frontend should enforce `https://`
2. **Don't expose subscription keys** in frontend code
3. **Use environment variables** for API URLs
4. **Implement proper error handling** for 401/403 responses
5. **Add request timeouts** to prevent hanging requests

---

## 📝 Environment Variables

### **.env.development**
```bash
REACT_APP_API_BASE_URL=http://localhost:8080
# or for testing APIM in dev:
REACT_APP_API_BASE_URL=https://subman-apim.azure-api.net/subman
```

### **.env.production**
```bash
REACT_APP_API_BASE_URL=https://subman-apim.azure-api.net/subman
```

---

## 🚀 Deployment Checklist

- [ ] Update API base URL in frontend code
- [ ] Add `/subman` prefix to all endpoints
- [ ] Test in development environment
- [ ] Verify CORS is working
- [ ] Test all critical API endpoints
- [ ] Check error handling for 401/404/500
- [ ] Deploy to staging
- [ ] Smoke test in staging
- [ ] Deploy to production
- [ ] Monitor for errors in first 24 hours

---

## 📞 Support & Questions

**Backend API:** Running on Container Apps (no changes needed)  
**APIM Configuration:** Already configured with CORS  
**Frontend Changes:** Update API base URL only  

**Test Endpoint:**
```
https://subman-apim.azure-api.net/subman/health
```

---

**Status:** ✅ **Ready for Integration**  
**Last Updated:** October 23, 2025





