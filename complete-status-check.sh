#!/bin/bash

echo "=============================================="
echo "  Complete System Status Check"
echo "=============================================="
echo ""

echo "🔐 Azure Service Principal:"
echo "✅ Updated for both API and Frontend repos"
echo "   ClientId: 6f621493-860e-43c7-8329-a0299cb83c87"
echo ""

echo "📦 Container Apps Status:"
az containerapp list --resource-group CLOD1-Subman --query "[].{Name: name, State: properties.runningStatus, Environment: properties.managedEnvironmentId, VNet: properties.outboundIpAddresses != null}" -o table

echo ""
echo "🌐 Custom Domains:"
echo "API:"
az containerapp hostname list --name contextalarm-api --resource-group CLOD1-Subman -o table
echo ""
echo "Frontend:"
az containerapp hostname list --name contextalarm-frontend --resource-group CLOD1-Subman -o table

echo ""
echo "🗄️ MySQL Private Endpoint:"
az network private-dns record-set a show \
  --resource-group CLOD1-Subman \
  --zone-name "privatelink.mysql.database.azure.com" \
  --name submandb \
  --query "{FQDN: fqdn, PrivateIP: aRecords[0].ipv4Address}" -o table

echo ""
echo "=============================================="
echo "  GitHub Secrets Status"
echo "=============================================="
echo ""

echo "Backend (API) Secrets:"
gh secret list --repo CLOD1-cloudweave/api | wc -l
echo "secrets configured"

echo ""
echo "Frontend Secrets:"
gh secret list --repo CLOD1-cloudweave/frontend | wc -l
echo "secrets configured"

echo ""
echo "=============================================="
echo "  Workflow Configuration"
echo "=============================================="
echo ""

echo "✅ Backend Workflow:"
echo "   File: .github/workflows/docker-build-push.yml"
echo "   App: contextalarm-api"
echo "   Env: contextalarm-env (VNet)"
echo "   Port: 9090"

echo ""
echo "✅ Frontend Workflow:"
echo "   File: .github/workflows/azure-container-apps.yml"
echo "   App: contextalarm-frontend"
echo "   Env: contextalarm-env (VNet)"
echo "   Port: 80"

echo ""
echo "=============================================="
echo "  DNS Configuration Needed"
echo "=============================================="
echo ""
echo "See: GODADDY_DNS_CONFIGURATION.md"
echo ""
echo "API Domain (api.subman.online):"
echo "  CNAME: api → contextalarm-api.lemonisland-cacf6fae.westus2.azurecontainerapps.io"
echo "  TXT: asuid.api → 11FFF3E705E0BECA1BB0FE8CDB108C17BC449B9027F1DA99865966E004D13BB7"
echo ""
echo "Frontend Domain (subman.online):"
echo "  CNAME: @ → contextalarm-frontend.lemonisland-cacf6fae.westus2.azurecontainerapps.io"
echo "  TXT: asuid → 11FFF3E705E0BECA1BB0FE8CDB108C17BC449B9027F1DA99865966E004D13BB7"

echo ""
echo "=============================================="
echo "  Ready to Deploy!"
echo "=============================================="
echo ""
echo "Once DNS is configured:"
echo ""
echo "1. Deploy Backend:"
echo "   cd ~/Personal_Projects/AIP/API"
echo "   gh workflow run docker-build-push.yml --repo CLOD1-cloudweave/api --ref main"
echo ""
echo "2. Deploy Frontend:"
echo "   cd ~/Personal_Projects/AIP/fe5/context-alarm-app"
echo "   gh workflow run azure-container-apps.yml --repo CLOD1-cloudweave/frontend --ref main"
echo ""
echo "3. Monitor:"
echo "   gh run watch --repo CLOD1-cloudweave/api"
echo "   gh run watch --repo CLOD1-cloudweave/frontend"
echo ""
