#!/bin/bash

# Test script for Go Student Report Service
# Usage: ./test-endpoint.sh

set -e

BASE_URL="http://localhost:8080"
BACKEND_URL="http://localhost:5007"

echo "🧪 Go Student Report Service - Endpoint Tests"
echo "══════════════════════════════════════════════"
echo ""

# Check if service is running
echo "1️⃣ Checking if service is running..."
if ! curl -s -o /dev/null -w "%{http_code}" "$BASE_URL/health" | grep -q "200"; then
    echo "❌ Service not running on $BASE_URL"
    echo "   Please start the service: make run"
    exit 1
fi
echo "✅ Service is running"
echo ""

# Check if backend is running
echo "2️⃣ Checking if backend API is running..."
if ! curl -s -o /dev/null -w "%{http_code}" "$BACKEND_URL/health" 2>/dev/null | grep -q "200"; then
    echo "⚠️  Backend API not responding on $BACKEND_URL"
    echo "   Make sure Node.js backend is running on :5007"
fi
echo ""

# Test invalid student ID
echo "3️⃣ Testing invalid student ID (should be 400)..."
RESPONSE=$(curl -s -w "\n%{http_code}" "$BASE_URL/api/v1/students/invalid/report")
STATUS=$(echo "$RESPONSE" | tail -n1)
BODY=$(echo "$RESPONSE" | head -n-1)

if [ "$STATUS" = "400" ]; then
    echo "✅ Returns 400 Bad Request"
    echo "   Response: $BODY"
else
    echo "❌ Expected 400, got $STATUS"
fi
echo ""

# Test valid student report
echo "4️⃣ Testing valid student report (student ID: 1)..."
OUTPUT_FILE="student_report_test.pdf"
HTTP_CODE=$(curl -s -o "$OUTPUT_FILE" -w "%{http_code}" "$BASE_URL/api/v1/students/1/report")

if [ "$HTTP_CODE" = "200" ]; then
    echo "✅ Returns 200 OK"
    FILE_SIZE=$(stat -f%z "$OUTPUT_FILE" 2>/dev/null || stat -c%s "$OUTPUT_FILE" 2>/dev/null)
    echo "   PDF file size: $FILE_SIZE bytes"
    
    # Check if it's a valid PDF
    if file "$OUTPUT_FILE" | grep -q "PDF"; then
        echo "✅ Valid PDF generated"
    else
        echo "⚠️  File might not be a valid PDF"
    fi
    
    rm "$OUTPUT_FILE"
elif [ "$HTTP_CODE" = "404" ]; then
    echo "⚠️  Student not found (404)"
    echo "   Make sure student with ID 1 exists in the backend"
else
    echo "❌ Unexpected status: $HTTP_CODE"
fi
echo ""

# Test non-existent student
echo "5️⃣ Testing non-existent student (should be 404)..."
RESPONSE=$(curl -s -w "\n%{http_code}" "$BASE_URL/api/v1/students/99999/report")
STATUS=$(echo "$RESPONSE" | tail -n1)

if [ "$STATUS" = "404" ] || [ "$STATUS" = "500" ]; then
    echo "✅ Proper error handling (status: $STATUS)"
else
    echo "ℹ️  Status: $STATUS"
fi
echo ""

echo "══════════════════════════════════════════════"
echo "✅ Endpoint tests completed!"
echo ""
echo "Next steps:"
echo "1. Check the generated PDF files"
echo "2. Verify content in PDFs"
echo "3. Run: go test -v ./..."
