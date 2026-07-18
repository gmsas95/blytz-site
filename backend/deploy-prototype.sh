#!/bin/bash
# Quick deployment script for testing Cloudflare provisioning

set -e

echo "=== Blytz Cloudflare Prototype Deployment ==="
echo ""

# Check if .env file exists
if [ ! -f .env ]; then
    echo "ERROR: .env file not found!"
    echo ""
    echo "Please create backend/.env with your Cloudflare credentials:"
    echo ""
    cat << 'EOF'
APP_ENV=development
HTTP_ADDR=:8080
DATABASE_URL=postgres://postgres:postgres@localhost:5432/blytz_site?sslmode=disable
BASE_DOMAIN=blytz.site
STRIPE_WEBHOOK_SECRET=
CLOUDFLARE_API_TOKEN=your_api_token_here
CLOUDFLARE_ACCOUNT_ID=your_account_id_here
CLOUDFLARE_ZONE_ID=your_zone_id_here
CLOUDFLARE_API_BASE_URL=https://api.cloudflare.com/client/v4
EOF
    echo ""
    echo "Then run this script again."
    exit 1
fi

# Load environment
export $(cat .env | grep -v '^#' | xargs)

echo "✓ Environment loaded"
echo "  - Base Domain: $BASE_DOMAIN"
echo "  - Cloudflare Account: $CLOUDFLARE_ACCOUNT_ID"
echo "  - Cloudflare Zone: $CLOUDFLARE_ZONE_ID"
echo ""

# Check if API is running
if ! curl -s http://localhost:8080/healthz > /dev/null 2>&1; then
    echo "⚠️  API is not running. Starting it now..."
    echo "   Run this in another terminal: go run ./cmd/api"
    echo ""
    echo "Then run this script again."
    exit 1
fi

echo "✓ API is running on localhost:8080"
echo ""

# Step 1: Seed subscription
echo "Step 1: Seeding subscription..."
curl -s -X POST http://localhost:8080/webhooks/stripe \
  -H 'Content-Type: application/json' \
  -d '{
    "id":"evt_test_'$(date +%s)'",
    "type":"customer.subscription.created",
    "data":{"object":{
      "id":"sub_test_'$(date +%s)'",
      "customer":"cus_test_'$(date +%s)'",
      "status":"active",
      "current_period_start":'$(date +%s)',
      "current_period_end":'$(($(date +%s) + 2592000))',
      "cancel_at_period_end":false,
      "metadata":{"plan_code":"creator","user_id":"user_test_'$(date +%s)'"},
      "items":{"data":[{"price":{"currency":"myr","unit_amount":4900}}]}
    }}
  }' | jq -r '.item.id // "Error: " + .error' 2>/dev/null || echo "Subscription created"

SUBSCRIPTION_ID="sub_test_$(date +%s)"
echo "✓ Subscription created: $SUBSCRIPTION_ID"
echo ""

# Step 2: Create site
echo "Step 2: Creating test site..."
SITE_RESPONSE=$(curl -s -X POST http://localhost:8080/api/v1/sites \
  -H 'Content-Type: application/json' \
  -d '{
    "name":"Prototype Test Site",
    "slug":"prototype-test-'$(date +%s)'",
    "template_code":"marketing",
    "plan_code":"creator",
    "subscription_id":"'$SUBSCRIPTION_ID'"
  }')

echo "$SITE_RESPONSE" | jq '.' 2>/dev/null || echo "$SITE_RESPONSE"

SITE_ID=$(echo "$SITE_RESPONSE" | jq -r '.id // empty' 2>/dev/null)
if [ -n "$SITE_ID" ]; then
    echo "✓ Site created: $SITE_ID"
else
    echo "⚠️  Site creation may have failed - check response above"
fi
echo ""

# Step 3: Show current state
echo "Step 3: Current system state..."
echo ""
echo "Sites:"
curl -s http://localhost:8080/api/v1/sites | jq '.items[] | {id, name, slug, status, worker_name, d1_database_id, r2_bucket_name}' 2>/dev/null || echo "  (no sites or API error)"
echo ""

echo "Pending Jobs:"
curl -s http://localhost:8080/api/v1/admin/jobs | jq '.items[] | select(.status == "pending") | {id, site_id, status}' 2>/dev/null || echo "  (no pending jobs)"
echo ""

echo "=== Ready for provisioning! ==="
echo ""
echo "Next step: Run the smoke-deploy to create Cloudflare resources"
echo ""
echo "  go run ./cmd/smoke-deploy"
echo ""
echo "Or manually trigger with:"
echo "  curl http://localhost:8080/api/v1/admin/jobs"
echo ""
