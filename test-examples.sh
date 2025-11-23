#!/bin/bash

# Test all examples and verify outputs

echo "Testing godnix compiler examples..."
echo "==================================="
echo

cd "$(dirname "$0")"

# Test 1: Simple integer
echo "Test 1: Simple integer (42)"
result=$(./godnix examples/simple.nix 2>/dev/null)
if [ "$result" = "42" ]; then
    echo "✓ PASS"
else
    echo "✗ FAIL: Expected 42, got $result"
fi
echo

# Test 2: Addition
echo "Test 2: Addition (2 + 3)"
result=$(./godnix examples/add.nix 2>/dev/null)
if [ "$result" = "5" ]; then
    echo "✓ PASS"
else
    echo "✗ FAIL: Expected 5, got $result"
fi
echo

# Test 3: Identity function
echo "Test 3: Identity function ((x: x) 7)"
result=$(./godnix examples/identity.nix 2>/dev/null)
if [ "$result" = "7" ]; then
    echo "✓ PASS"
else
    echo "✗ FAIL: Expected 7, got $result"
fi
echo

# Test 4: Let binding
echo "Test 4: Let binding (x=5, y=3, x+y)"
result=$(./godnix examples/let.nix 2>/dev/null)
if [ "$result" = "8" ]; then
    echo "✓ PASS"
else
    echo "✗ FAIL: Expected 8, got $result"
fi
echo

# Test 5: Lambda functions
echo "Test 5: Lambda functions (add 4 6)"
result=$(./godnix examples/lambda.nix 2>/dev/null)
if [ "$result" = "10" ]; then
    echo "✓ PASS"
else
    echo "✗ FAIL: Expected 10, got $result"
fi
echo

echo "==================================="
echo "All tests completed!"
