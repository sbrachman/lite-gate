#!/bin/bash

# Seed test data for load tests
# Usage: ./seed-data.sh [base_url]

BASE_URL="${1:-http://localhost:8080}"
EMAIL="loadtest@litegate.io"
PASSWORD="LoadTest123!"

echo "Seeding data for load tests at $BASE_URL"

# Register user
echo "Registering user..."
REGISTER_RESP=$(curl -s -X POST "$BASE_URL/auth/register" \
  -H "Content-Type: application/json" \
  -d "{\"email\": \"$EMAIL\", \"password\": \"$PASSWORD\", \"name\": \"Load Test User\"}")

TOKEN=$(echo $REGISTER_RESP | jq -r '.token')

# If registration failed, try login
if [ "$TOKEN" == "null" ] || [ -z "$TOKEN" ]; then
  echo "User exists, logging in..."
  LOGIN_RESP=$(curl -s -X POST "$BASE_URL/auth/login" \
    -H "Content-Type: application/json" \
    -d "{\"email\": \"$EMAIL\", \"password\": \"$PASSWORD\"}")
  TOKEN=$(echo $LOGIN_RESP | jq -r '.token')
fi

if [ "$TOKEN" == "null" ] || [ -z "$TOKEN" ]; then
  echo "Error: Could not get auth token"
  exit 1
fi

echo "Got auth token"

# Get organization
ORG_RESP=$(curl -s -X GET "$BASE_URL/api/v1/organizations" \
  -H "Authorization: Bearer $TOKEN")
ORG_ID=$(echo $ORG_RESP | jq -r '.[0].id')
echo "Organization ID: $ORG_ID"

# Create project
echo "Creating project..."
PROJECT_RESP=$(curl -s -X POST "$BASE_URL/api/v1/projects" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d "{\"name\": \"Load Test Project\", \"key\": \"load-test\", \"organizationId\": \"$ORG_ID\"}")
PROJECT_ID=$(echo $PROJECT_RESP | jq -r '.id')

if [ "$PROJECT_ID" == "null" ]; then
  echo "Project may already exist, fetching..."
  PROJECTS_RESP=$(curl -s -X GET "$BASE_URL/api/v1/projects" \
    -H "Authorization: Bearer $TOKEN")
  PROJECT_ID=$(echo $PROJECTS_RESP | jq -r '.[0].id')
fi

echo "Project ID: $PROJECT_ID"

# Get environments
ENVS_RESP=$(curl -s -X GET "$BASE_URL/api/v1/projects/$PROJECT_ID/environments" \
  -H "Authorization: Bearer $TOKEN")
STAGING_ENV_ID=$(echo $ENVS_RESP | jq -r '.[] | select(.key=="staging") | .id')
echo "Staging Environment ID: $STAGING_ENV_ID"

# Get staging SDK key (rotate to get raw key)
ROTATE_RESP=$(curl -s -X POST "$BASE_URL/api/v1/environments/$STAGING_ENV_ID/rotate-key" \
  -H "Authorization: Bearer $TOKEN")
SDK_KEY=$(echo $ROTATE_RESP | jq -r '.rawSdkKey')
echo "SDK Key: $SDK_KEY"

# Create test flags
FLAGS=(
  "new-checkout-flow|New Checkout Flow|boolean|false"
  "beta-dashboard|Beta Dashboard|boolean|false"
  "feature-x|Feature X|boolean|false"
  "banner-color|Banner Color|string|red"
  "timeout-ms|Request Timeout|number|100"
)

echo "Creating flags..."
for FLAG in "${FLAGS[@]}"; do
  IFS='|' read -r KEY NAME TYPE DEFAULT <<< "$FLAG"

  PAYLOAD="{\"name\": \"$NAME\", \"key\": \"$KEY\", \"type\": \"$TYPE\", \"defaultValue\": $DEFAULT}"
  if [ "$TYPE" == "string" ]; then
    PAYLOAD="{\"name\": \"$NAME\", \"key\": \"$KEY\", \"type\": \"$TYPE\", \"defaultValue\": \"$DEFAULT\"}"
  fi

  FLAG_RESP=$(curl -s -X POST "$BASE_URL/api/v1/projects/$PROJECT_ID/flags" \
    -H "Authorization: Bearer $TOKEN" \
    -H "Content-Type: application/json" \
    -d "$PAYLOAD")
  FLAG_ID=$(echo $FLAG_RESP | jq -r '.id')

  if [ "$FLAG_ID" != "null" ] && [ -n "$FLAG_ID" ]; then
    echo "Created flag: $KEY ($FLAG_ID)"

    # Enable flag in staging
    curl -s -X POST "$BASE_URL/api/v1/flags/$FLAG_ID/toggle/$STAGING_ENV_ID" \
      -H "Authorization: Bearer $TOKEN" \
      -H "Content-Type: application/json" \
      -d '{"enabled": true}' > /dev/null

    # Add a targeting rule for internal users
    curl -s -X POST "$BASE_URL/api/v1/flags/$FLAG_ID/environments/$STAGING_ENV_ID/rules" \
      -H "Authorization: Bearer $TOKEN" \
      -H "Content-Type: application/json" \
      -d "{\"condition\": \"user.email.endsWith('@litegate.com')\", \"serveValue\": true, \"priority\": 1}" > /dev/null
  fi
done

# Create segments
echo "Creating segments..."
SEGMENTS=(
  "beta-testers|Beta Testers|user.beta == true"
  "internal-users|Internal Users|user.email.endsWith('@litegate.com')"
  "enterprise-users|Enterprise Users|user.plan == 'enterprise'"
)

for SEGMENT in "${SEGMENTS[@]}"; do
  IFS='|' read -r KEY NAME CONDITION <<< "$SEGMENT"

  SEGMENT_RESP=$(curl -s -X POST "$BASE_URL/api/v1/projects/$PROJECT_ID/segments" \
    -H "Authorization: Bearer $TOKEN" \
    -H "Content-Type: application/json" \
    -d "{\"name\": \"$NAME\", \"key\": \"$KEY\", \"rules\": [{\"condition\": \"$CONDITION\"}]}")
  SEGMENT_ID=$(echo $SEGMENT_RESP | jq -r '.id')

  if [ "$SEGMENT_ID" != "null" ] && [ -n "$SEGMENT_ID" ]; then
    echo "Created segment: $KEY ($SEGMENT_ID)"
  fi
done

echo ""
echo "=== Load Test Environment Ready ==="
echo "Base URL: $BASE_URL"
echo "SDK Key: $SDK_KEY"
echo "Project ID: $PROJECT_ID"
echo "Staging Env ID: $STAGING_ENV_ID"
echo ""
echo "Run SDK evaluation load test:"
echo "  SDK_KEY=$SDK_KEY k6 run load-tests/sdk-evaluation.js"
echo ""
echo "Run API CRUD load test:"
echo "  k6 run load-tests/api-crud.js"
