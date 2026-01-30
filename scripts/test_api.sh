#!/bin/bash

# Configuration
API_URL="http://localhost:8080/api/v1"
EMAIL="test@example.com"
PASSWORD="password123"

echo "--- 1. Registering User ---"
REGISTER_RESPONSE=$(curl -s -X POST "$API_URL/auth/register" \
  -H "Content-Type: application/json" \
  -d "{\"email\":\"$EMAIL\", \"password\":\"$PASSWORD\"}")
echo $REGISTER_RESPONSE | jq . || echo $REGISTER_RESPONSE

echo -e "\n--- 2. Logging In ---"
LOGIN_RESPONSE=$(curl -s -X POST "$API_URL/auth/login" \
  -H "Content-Type: application/json" \
  -d "{\"email\":\"$EMAIL\", \"password\":\"$PASSWORD\"}")
echo $LOGIN_RESPONSE | jq . || echo $LOGIN_RESPONSE

ACCESS_TOKEN=$(echo $LOGIN_RESPONSE | jq -r .access_token)
REFRESH_TOKEN=$(echo $LOGIN_RESPONSE | jq -r .refresh_token)

if [ "$ACCESS_TOKEN" == "null" ]; then
    echo "Login failed!"
    exit 1
fi

echo -e "\n--- 3. Accessing Private Profile (/me) ---"
curl -s -X GET "$API_URL/me" \
  -H "Authorization: Bearer $ACCESS_TOKEN" | jq .

echo -e "\n--- 4. Refreshing Token ---"
echo $REFRESH_TOKEN
REFRESH_RESPONSE=$(curl -s -X POST "$API_URL/auth/refresh" \
  -H "Content-Type: application/json" \
  -d "{\"refresh_token\":\"$REFRESH_TOKEN\"}")
echo $REFRESH_RESPONSE | jq . || echo $REFRESH_RESPONSE

echo -e "\n--- 5. Attempting Admin Route as Regular User (Must fail with 403) ---"
curl -s -X GET "$API_URL/admin/users" \
  -H "Authorization: Bearer $ACCESS_TOKEN" | jq .

echo -e "\n--- 6. Logging Out ---"
LOGOUT_RESPONSE=$(curl -s -X POST "$API_URL/auth/logout" \
  -H "Content-Type: application/json" \
  -d "{\"refresh_token\":\"$REFRESH_TOKEN\"}")
echo $LOGOUT_RESPONSE | jq .

echo -e "\n--- 7. Attempting Refresh After Logout (Should fail with 401) ---"
curl -s -X POST "$API_URL/auth/refresh" \
  -H "Content-Type: application/json" \
  -d "{\"refresh_token\":\"$REFRESH_TOKEN\"}" | jq .
