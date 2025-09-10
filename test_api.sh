#!/bin/bash

BASE_URL="http://localhost:8080"

echo "Testing Bookstore API..."

# Test health check
echo "1. Testing health check..."
curl -s "$BASE_URL/health" | jq .

# Test categories
echo -e "\n2. Testing categories..."
echo "Getting all categories:"
curl -s "$BASE_URL/categories" | jq .

echo -e "\nCreating a new category:"
curl -s -X POST "$BASE_URL/categories" \
  -H "Content-Type: application/json" \
  -d '{"name": "Test Category"}' | jq .

# Test books
echo -e "\n3. Testing books..."
echo "Getting all books:"
curl -s "$BASE_URL/books" | jq .

echo -e "\nGetting books by category (category_id=1):"
curl -s "$BASE_URL/books?category_id=1" | jq .

echo -e "\nCreating a new book:"
curl -s -X POST "$BASE_URL/books" \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Test Book",
    "author": "Test Author",
    "price": 100000.00,
    "stock": 10,
    "category_id": 1
  }' | jq .

echo -e "\nAPI testing complete!"
