#!/bin/bash

echo "=============================================="
echo "  Container Apps & Private Endpoint Status"
echo "=============================================="
echo ""

# Check Container Apps
echo "📦 Container Apps:"
az containerapp list --resource-group CLOD1-Subman --query "[].{Name: name, State: properties.runningStatus, FQDN: properties.configuration.ingress.fqdn}" -o table

echo ""
echo "🌐 Custom Domains:"
echo "API:"
az containerapp hostname list --name contextalarm-api --resource-group CLOD1-Subman -o table

echo ""
echo "Frontend:"
az containerapp hostname list --name contextalarm-frontend --resource-group CLOD1-Subman -o table

echo ""
echo "🔐 MySQL Private Endpoint:"
echo "Private IP: 10.0.4.4"
echo "FQDN: submandb.mysql.database.azure.com (resolves to private IP within VNet)"

echo ""
echo "🗄️ MySQL Server Status:"
az mysql flexible-server show --resource-group CLOD1-Subman --name submandb --query "{Name: name, State: state, PublicAccess: network.publicNetworkAccess}" -o table

echo ""
echo "🔍 Private DNS Record:"
az network private-dns record-set a show --resource-group CLOD1-Subman --zone-name "privatelink.mysql.database.azure.com" --name submandb --query "{FQDN: fqdn, IP: aRecords[0].ipv4Address}" -o table

echo ""
echo "=============================================="
echo "  DNS Configuration Needed in GoDaddy"
echo "=============================================="
echo ""
echo "See GODADDY_DNS_CONFIGURATION.md for detailed instructions"
echo ""
echo "Quick Reference:"
echo "1. CNAME: api → contextalarm-api.lemonisland-cacf6fae.westus2.azurecontainerapps.io"
echo "2. CNAME: @ → contextalarm-frontend.lemonisland-cacf6fae.westus2.azurecontainerapps.io"
echo "3. TXT: asuid.api → 11FFF3E705E0BECA1BB0FE8CDB108C17BC449B9027F1DA99865966E004D13BB7"
echo "4. TXT: asuid → 11FFF3E705E0BECA1BB0FE8CDB108C17BC449B9027F1DA99865966E004D13BB7"
echo ""
echo "=============================================="
echo "  GitHub Secrets Status"
echo "=============================================="
echo ""
echo "DB_HOST: Keep as 'submandb.mysql.database.azure.com' ✅"
echo "All other secrets: No changes needed ✅"
echo ""
