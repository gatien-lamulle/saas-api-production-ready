#!/bin/bash

# Configuration
API_URL="http://localhost:8080/api/v1"
EMAIL="user_$(date +%s)@example.com"
PASSWORD="password123"
ADMIN_EMAIL="admin@example.com"
ADMIN_PASSWORD="adminpassword123"

echo "--- 1. Registering Regular User ---"
REGISTER_RESPONSE=$(curl -s -X POST "$API_URL/auth/register" \
  -H "Content-Type: application/json" \
  -d "{\"email\":\"$EMAIL\", \"password\":\"$PASSWORD\"}")
echo $REGISTER_RESPONSE | jq .

echo -e "\n--- 2. Logging In as Regular User ---"
LOGIN_RESPONSE=$(curl -s -X POST "$API_URL/auth/login" \
  -H "Content-Type: application/json" \
  -d "{\"email\":\"$EMAIL\", \"password\":\"$PASSWORD\"}")
ACCESS_TOKEN=$(echo $LOGIN_RESPONSE | jq -r .access_token)

echo -e "\n--- 3. Testing RBAC: Admin Route as Regular User (Must fail 403) ---"
curl -s -o /dev/null -w "Status Code: %{http_code}\n" -X GET "$API_URL/admin/users" \
  -H "Authorization: Bearer $ACCESS_TOKEN"

echo -e "\n--- 4. Logging In as Seeded Admin ---"
ADMIN_LOGIN=$(curl -s -X POST "$API_URL/auth/login" \
  -H "Content-Type: application/json" \
  -d "{\"email\":\"$ADMIN_EMAIL\", \"password\":\"$ADMIN_PASSWORD\"}")
ADMIN_TOKEN=$(echo $ADMIN_LOGIN | jq -r .access_token)
echo "Admin logged in successfully."

echo -e "\n--- 5. Testing Pagination & Filtering (Admin Only Route) ---"
echo "Fetching first 1 users..."
curl -s "$API_URL/admin/users?page=1&limit=3" \
  -H "Authorization: Bearer $ADMIN_TOKEN" | jq .

echo -e "\n--- 6. Testing Rate Limiting (Burst of 110 requests) ---"
echo "Sending burst. Please wait..."
for i in {1..110}; do
  CODE=$(curl -s -o /dev/null -w "%{http_code}" "$API_URL/me" -H "Authorization: Bearer $ACCESS_TOKEN")
  if [ "$CODE" == "429" ]; then
    echo "Burst stopped at request $i with status 429 (Too Many Requests). Success!"
    break
  fi
done

echo -e "\n--- 7. Documentation ---"
echo "Swagger UI available at: http://localhost:8080/swagger/index.html"

echo -e "\nDone."
