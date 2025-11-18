# Azure Monthly Cost Analysis
## Resource Group: CLOD1-Subman

**Generated**: October 8, 2025  
**Region**: West US 2 (primary)

---

## 📊 Current Resources

### 1. Azure MySQL Flexible Server (`submandb`)
- **SKU**: Standard_B1ms (Burstable Tier)
- **vCores**: 1
- **Memory**: 2 GB
- **Storage**: 20 GB (default)
- **Backup Retention**: 7 days
- **Region**: West US 2
- **High Availability**: Disabled

**💰 Estimated Monthly Cost**: **~$15-18 USD**
- Compute: ~$12.41/month
- Storage: ~$2.30/month (20 GB × $0.115/GB)
- Backup: Included in first 100% of storage

### 2. Azure Container Apps (`contextalarm-api`)
- **Environment**: Consumption plan (FREE tier)
- **Container**: contextalarm-api
- **CPU**: 0.25 vCPU
- **Memory**: 0.5 GiB
- **Scaling**: 0-3 replicas
- **Ingress**: External (HTTPS enabled)
- **Custom Domain**: api.subman.online
- **SSL Certificate**: Managed (FREE)

**💰 Estimated Monthly Cost**: **$0-5 USD**
- Consumption Plan Includes:
  - 180,000 vCPU-seconds FREE per month
  - 360,000 GiB-seconds FREE per month
- Your Usage (if running 24/7):
  - vCPU-seconds: ~648,000/month (0.25 vCPU × 2,592,000 seconds)
  - GiB-seconds: ~1,296,000/month (0.5 GiB × 2,592,000 seconds)
- **Overage Charges**:
  - vCPU: (648,000 - 180,000) × $0.000024 = ~$11.23/month
  - Memory: (1,296,000 - 360,000) × $0.000003 = ~$2.81/month
  
**Note**: With min-replicas=0, your app scales to zero when idle, which can keep you within FREE tier limits!

### 3. Container Apps Environment (`contextalarm-env`)
- **Type**: Consumption workload profile
- **Region**: West US 2

**💰 Estimated Monthly Cost**: **$0 USD**
- Consumption plan environment: FREE
- No additional charges for environment itself

### 4. Managed Certificate
- **Type**: Azure-managed SSL certificate
- **Domain**: api.subman.online

**💰 Estimated Monthly Cost**: **$0 USD**
- Managed certificates are FREE

### 5. Storage Account (`apilogssubma`)
- **SKU**: Standard_LRS (Locally Redundant)
- **Kind**: StorageV2 (General Purpose v2)
- **Access Tier**: Hot
- **Region**: Canada Central
- **Purpose**: Container Apps logs

**💰 Estimated Monthly Cost**: **$1-3 USD**
- Storage: ~$0.0208/GB (minimal logs)
- Transactions: Minimal
- Estimated: ~$1-3/month for logs

---

## 💵 TOTAL ESTIMATED MONTHLY COST

| Resource | Monthly Cost |
|----------|-------------|
| MySQL Flexible Server (B1ms) | $15-18 |
| Container Apps (with auto-scaling to 0) | $0-14 |
| Container Apps Environment | $0 |
| Managed SSL Certificate | $0 |
| Storage Account (Logs) | $1-3 |
| **TOTAL** | **$16-35/month** |

---

## 🎯 Cost Optimization Achieved

### What You're Saving:
1. **AKS Cluster**: ~$73/month → **SAVED by migrating to Container Apps**
2. **Load Balancer**: ~$20/month → **SAVED (Container Apps has built-in ingress)**
3. **SSL Certificate**: ~$0-75/year → **FREE with managed certificates**

### Previous Setup (AKS):
- AKS Cluster: ~$73/month
- MySQL: ~$15/month
- Load Balancer: ~$20/month
- Storage: ~$5/month
- **Previous Total**: ~$113/month

### Current Setup (Container Apps):
- **Total**: ~$16-35/month
- **Monthly Savings**: ~$78-97 USD (69-86% reduction!)

---

## 📉 Further Cost Optimization Tips

### 1. Reduce Container Apps to FREE Tier
**Current**: Running 24/7 costs ~$14/month  
**Solution**: With `min-replicas=0` (already set!), your app scales to zero when idle
- If idle 50% of time: ~$7/month
- If idle 75% of time: ~$3.50/month
- If idle 90% of time: ~$1.40/month

### 2. Optimize MySQL Database
**Current**: Standard_B1ms = $15-18/month

**Options**:
- Already on cheapest tier (Burstable B1ms) ✅
- Consider reducing backup retention from 7 to 1 day (minimal savings)
- Enable auto-pause if supported (not available on MySQL Flexible)

### 3. Storage Account Optimization
**Current**: Hot tier in Canada Central

**Options**:
- Move to Cool tier if logs rarely accessed: Save ~30%
- Set lifecycle policy to delete old logs: Save storage costs
- Move to West US 2 (same region as app): Reduce egress

---

## 🎊 Best Case Scenario

With aggressive optimization (min-replicas=0, app mostly idle):

| Resource | Monthly Cost |
|----------|-------------|
| MySQL Flexible Server | $15 |
| Container Apps (mostly idle) | $0-2 |
| Storage Account | $1 |
| **OPTIMIZED TOTAL** | **$16-18/month** |

---

## 📊 Cost Monitoring Commands

### Check current month's costs:
```bash
az consumption usage list \
  --start-date $(date -d '1 month ago' +%Y-%m-%d) \
  --end-date $(date +%Y-%m-%d) \
  --query "[?contains(instanceName, 'CLOD1-Subman')]" \
  -o table
```

### Monitor Container Apps usage:
```bash
az monitor metrics list \
  --resource /subscriptions/672cae94-d4b3-4359-919c-3e8a1a2ddade/resourceGroups/CLOD1-Subman/providers/Microsoft.App/containerApps/contextalarm-api \
  --metric "Replicas" \
  --start-time $(date -d '24 hours ago' -u +%Y-%m-%dT%H:%M:%SZ) \
  --end-time $(date -u +%Y-%m-%dT%H:%M:%SZ) \
  --interval PT1H
```

### Check MySQL usage:
```bash
az mysql flexible-server show \
  --name submandb \
  --resource-group CLOD1-Subman \
  --query "{State:state, Tier:sku.tier, Storage:storage.storageSizeGB}"
```

---

## 🚨 Cost Alerts (Recommended)

Set up budget alerts to avoid surprises:

```bash
# Create a budget for $25/month with 80% alert
az consumption budget create \
  --resource-group CLOD1-Subman \
  --budget-name "monthly-budget" \
  --amount 25 \
  --time-grain Monthly \
  --time-period start='2025-10-01' \
  --category Cost
```

---

## 📝 Summary

✅ **You're running a production-ready API with custom domain and HTTPS for ~$16-35/month**  
✅ **86% cost reduction** from previous AKS setup  
✅ **Best optimization**: Already using free tier Container Apps with auto-scaling to 0  
✅ **Database**: Already on cheapest MySQL tier (B1ms)  

**Recommendation**: Keep current setup! It's already highly optimized. Monitor usage and if the app is mostly idle, you'll stay closer to $16/month.
