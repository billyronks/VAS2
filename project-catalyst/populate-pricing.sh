#!/bin/bash

# Sample pricing data population script
BASE_URL="http://localhost:8091"

echo "Populating sample SMS pricing data..."

# MTN Pricing
curl -X POST "$BASE_URL/api/v1/pricing/sms" \
  -H "Content-Type: application/json" \
  -d '{"telco": "MTN", "type": "transactional", "price": 4.00, "currency": "NGN"}'

curl -X POST "$BASE_URL/api/v1/pricing/sms" \
  -H "Content-Type: application/json" \
  -d '{"telco": "MTN", "type": "promotional", "price": 2.00, "currency": "NGN"}'

# Airtel Pricing
curl -X POST "$BASE_URL/api/v1/pricing/sms" \
  -H "Content-Type: application/json" \
  -d '{"telco": "Airtel", "type": "transactional", "price": 4.00, "currency": "NGN"}'

curl -X POST "$BASE_URL/api/v1/pricing/sms" \
  -H "Content-Type: application/json" \
  -d '{"telco": "Airtel", "type": "promotional", "price": 2.00, "currency": "NGN"}'

# Glo Pricing
curl -X POST "$BASE_URL/api/v1/pricing/sms" \
  -H "Content-Type: application/json" \
  -d '{"telco": "Glo", "type": "transactional", "price": 4.00, "currency": "NGN"}'

curl -X POST "$BASE_URL/api/v1/pricing/sms" \
  -H "Content-Type: application/json" \
  -d '{"telco": "Glo", "type": "promotional", "price": 2.00, "currency": "NGN"}'

# 9Mobile Pricing
curl -X POST "$BASE_URL/api/v1/pricing/sms" \
  -H "Content-Type: application/json" \
  -d '{"telco": "9Mobile", "type": "transactional", "price": 4.00, "currency": "NGN"}'

curl -X POST "$BASE_URL/api/v1/pricing/sms" \
  -H "Content-Type: application/json" \
  -d '{"telco": "9Mobile", "type": "promotional", "price": 2.00, "currency": "NGN"}'

echo "Sample pricing data populated!"
