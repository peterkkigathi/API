# Azure Student Account - Credit Analysis Report
**Generated:** October 14, 2025  
**Subscription:** Azure for Students  
**Subscription ID:** 672cae94-d4b3-4359-919c-3e8a1a2ddade

---

## 💰 **Credit Balance Summary**

| Item | Amount |
|------|--------|
| **Azure for Students Total Credit** | $100.00 USD (~$137 CAD) |
| **Current Spend (Oct 2025)** | **$6.87 CAD** |
| **Budget Set** | $50.00 CAD (Quarterly) |
| **Estimated Remaining** | ~**$130 CAD** |
| **Budget Used** | **13.7%** (6.87 / 50) |

> **Note:** Azure for Students typically provides $100 USD credit valid for 12 months from activation.

---

## 📊 **October 2025 Cost Breakdown (Month-to-Date)**

| Service | Cost (CAD) | Percentage | Purpose |
|---------|------------|------------|---------|
| **Azure Database for MySQL** | $3.31 | 48.0% | MySQL Flexible Server (submandb) |
| **API Management** | $2.20 | 31.9% | API Gateway (subman-apim) |
| **Virtual Network** | $1.31 | 19.0% | VNet + Private Endpoints |
| **Azure DNS** | $0.09 | 1.3% | DNS zones |
| **Storage** | $0.004 | 0.1% | Storage accounts |
| **TOTAL** | **$6.91 CAD** | 100% | |

---

## 📈 **Estimated Monthly Usage**

Based on current spending (October 1-14, 2025):

| Metric | Value |
|--------|-------|
| **Days into month** | 14 days |
| **Current spend** | $6.91 CAD |
| **Daily average** | $0.49 CAD/day |
| **Projected October total** | **~$15.19 CAD** |
| **Projected monthly (30 days)** | **~$14.70 CAD/month** |
| **Projected annual** | **~$176.40 CAD/year** |

> At this rate, your **$100 USD (~$137 CAD) credit will last approximately 9-10 months**.

---

## 🔍 **Active Resources Overview**

### **Compute & Hosting**
- ✅ Container Apps Environment (`contextalarm-env`)
- ✅ Container App - API (`contextalarm-api`)
- ✅ Container App - Frontend (`contextalarm-frontend`)
- ✅ API Management (`subman-apim`)

### **Database**
- ✅ MySQL Flexible Server (`submandb`) - **Largest cost driver**

### **Networking**
- ✅ Virtual Network (`CLOD1_Subman_VNet`)
- ✅ Private Endpoint for MySQL (x2)
- ✅ Private DNS Zone
- ✅ Public Load Balancer (`capp-svc-lb`)
- ✅ Public IP Address (`capp-svc-lb-ip`)

### **Storage & Monitoring**
- ✅ Storage Account (`apilogssubma`)
- ✅ Application Insights
- ✅ Log Analytics Workspace

---

## 💡 **Cost Optimization Recommendations**

### **High Impact (Can Save ~50%)**

1. **✅ API Management Tier - OPTIMIZED!**
   - Current: **Consumption tier** (pay-per-use)
   - Status: ✅ Already using the most cost-effective option!
   - Cost: ~$2.20/month (only pay for actual API calls)

2. **Downgrade MySQL Tier** 💰 **Save ~$1.50/month**
   - Current: **Burstable B1ms** (2 vCores, 2GB RAM)
   - Recommendation: Downgrade to **B1s** (1 vCore, 1GB RAM) for development
   - Command:
   ```bash
   az mysql flexible-server update \
     --resource-group CLOD1-Subman \
     --name submandb \
     --sku-name Standard_B1s
   ```
   - Note: B1s is sufficient for dev/test. Upgrade to B1ms when going to production.

3. **Reduce MySQL Backup Retention** 💰 **Save ~$0.30/month**
   - Current: **7 days** backup retention
   - Recommendation: **1 day** for development environment
   - Command:
   ```bash
   az mysql flexible-server update \
     --resource-group CLOD1-Subman \
     --name submandb \
     --backup-retention 1
   ```

4. **Optimize MySQL Storage IOPS** 💰 **Save ~$0.20/month**
   - Current: **360 IOPS** (auto-scaled)
   - Recommendation: Use minimum IOPS for dev workload

### **Medium Impact (Can Save ~20%)**

4. **Delete Unused Resources**
   - Old Network Watchers
   - Unused Private Endpoints (you have 2 for MySQL)
   - Default workspaces

5. **Container Apps - Scale to Zero**
   - Configure scale to zero when not in use
   - Especially useful for dev/test environments

### **Low Impact (Can Save ~5%)**

6. **DNS Zone Optimization**
   - Consolidate DNS queries if possible

7. **Storage Lifecycle Management**
   - Set up lifecycle policies to move old logs to cool/archive tier

---

## 📅 **Budget & Alerts Status**

| Budget Name | Amount | Period | Current Spend | Status |
|-------------|--------|--------|---------------|--------|
| **Projectbudget** | $50.00 CAD | Quarterly | $6.87 CAD (13.7%) | ✅ On track |

**Active Alerts:**
- ✅ Email alert at 50% of budget ($25 CAD)
- ✅ Forecast alert at 50% of budget
- 📧 Alert email: abqw1818@gmail.com

**Budget Period:** October 1, 2025 → September 30, 2027

---

## ⚠️ **Important Notes**

### **Student Credit Expiry**
- Azure for Students credits expire **12 months from activation**
- Check activation date: Run `az account show --query '[name, state]'`
- After expiry, upgrade to Pay-As-You-Go or apply for renewal

### **Free Services (Always Free)**
These don't count against your credit:
- ✅ Container Apps: First 180,000 vCPU-seconds free monthly
- ✅ Azure DNS: First hosted zone is free
- ✅ Application Insights: First 5GB data ingestion free monthly
- ✅ Log Analytics: First 5GB data ingestion free monthly

### **Cost Warnings**
- 🚨 API Management Developer tier = ~$50/month (avoid for student account)
- 🚨 MySQL with high IOPS = can spike costs
- 🚨 VNet integration = small hourly charge

---

## 🎯 **Action Plan**

### **Immediate (This Week)**
1. [x] ~~Verify API Management is on **Consumption tier** (not Developer)~~ ✅ **ALREADY OPTIMIZED**
2. [ ] **Downgrade MySQL from B1ms → B1s** (can save ~$1.50/month)
3. [ ] **Reduce MySQL backup retention from 7 days → 1 day** (save ~$0.30/month)
4. [ ] Review and delete second MySQL private endpoint if unused

### **Short Term (This Month)**
4. [ ] Set up Container Apps autoscaling to scale to zero
5. [ ] Reduce MySQL backup retention to 1 day for dev
6. [ ] Enable storage lifecycle policies

### **Long Term (Ongoing)**
7. [ ] Monitor costs weekly via Azure Portal
8. [ ] Review resource usage monthly
9. [ ] Delete development resources when not actively coding

---

## 📊 **Cost Tracking Commands**

```bash
# Check current month cost
az rest --method post \
  --url "https://management.azure.com/subscriptions/672cae94-d4b3-4359-919c-3e8a1a2ddade/providers/Microsoft.CostManagement/query?api-version=2023-11-01" \
  --body '{"type":"ActualCost","timeframe":"MonthToDate","dataset":{"granularity":"None","aggregation":{"totalCost":{"name":"PreTaxCost","function":"Sum"}}}}' \
  --query "properties.rows[0][0]"

# Check budget status
az consumption budget list --query "[].{Name:name, Amount:amount, Current:currentSpend.amount}"

# List all resources (check for unused ones)
az resource list --query "[].{Name:name, Type:type, Location:location}" -o table

# Check MySQL server details
az mysql flexible-server show \
  --resource-group CLOD1-Subman \
  --name submandb \
  --query "{Tier:sku.tier, SKU:sku.name, Storage:storage.storageSizeGB, Version:version}"
```

---

## 🏆 **Summary**

✅ **Credit Status:** Healthy - Only used $6.87 CAD of ~$137 CAD total  
✅ **Monthly Burn Rate:** ~$14.70 CAD/month (very reasonable)  
✅ **Runway:** ~9-10 months at current usage  
✅ **Budget Alerts:** Properly configured  
⚠️ **Optimization Potential:** Can reduce costs by 30-50% with tweaks  

**Your Azure for Students account is in great shape!** With some minor optimizations, you can extend your credit runway even further.

---

*Generated using Azure CLI Cost Management API*
