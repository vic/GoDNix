package main

import (
	"os"
	"testing"

	"github.com/vic/godnet/pkg/deltanet"
	"github.com/vic/godnet/pkg/lambda"
	"github.com/vic/godnix/pkg/compiler"
	"github.com/vic/godnix/pkg/parser"
)

func TestSimpleInteger(t *testing.T) {
	result, err := compileAndEvaluate("../../examples/simple.nix")
	if err != nil {
		t.Fatalf("Failed to compile and evaluate: %v", err)
	}
	if result != 42 {
		t.Errorf("Expected 42, got %d", result)
	}
}

func TestAddition(t *testing.T) {
	result, err := compileAndEvaluate("../../examples/add.nix")
	if err != nil {
		t.Fatalf("Failed to compile and evaluate: %v", err)
	}
	if result != 5 {
		t.Errorf("Expected 5, got %d", result)
	}
}

func TestIdentityFunction(t *testing.T) {
	result, err := compileAndEvaluate("../../examples/identity.nix")
	if err != nil {
		t.Fatalf("Failed to compile and evaluate: %v", err)
	}
	if result != 7 {
		t.Errorf("Expected 7, got %d", result)
	}
}

func TestLetBinding(t *testing.T) {
	result, err := compileAndEvaluate("../../examples/let.nix")
	if err != nil {
		t.Fatalf("Failed to compile and evaluate: %v", err)
	}
	if result != 8 {
		t.Errorf("Expected 8, got %d", result)
	}
}

func TestLambdaFunction(t *testing.T) {
	result, err := compileAndEvaluate("../../examples/lambda.nix")
	if err != nil {
		t.Fatalf("Failed to compile and evaluate: %v", err)
	}
	if result != 10 {
		t.Errorf("Expected 10, got %d", result)
	}
}

func TestInlineExpressions(t *testing.T) {
	tests := []struct {
		name     string
		expr     string
		expected int
	}{
		{"zero", "0", 0},
		{"one", "1", 1},
		{"simple_add", "1 + 2", 3},
		{"multi_add", "1 + 2 + 3", 6},
		{"identity_zero", "(x: x) 0", 0},
		{"const_combinator", "(x: y: x) 5 3", 5},
		{"nested_let", "let a = 1; b = 2; c = 3; in a + b + c", 6},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := compileAndEvaluateString(tt.expr)
			if err != nil {
				t.Fatalf("Failed to compile and evaluate: %v", err)
			}
			if result != tt.expected {
				t.Errorf("Expected %d, got %d", tt.expected, result)
			}
		})
	}
}

func TestParseErrors(t *testing.T) {
	tests := []struct {
		name string
		expr string
	}{
		{"unclosed_paren", "(x: x"},
		{"invalid_syntax", "let in"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := compileAndEvaluateString(tt.expr)
			if err == nil {
				t.Error("Expected error for invalid expression, got nil")
			}
		})
	}
}

func TestUnsupportedFeatures(t *testing.T) {
	tests := []struct {
		name string
		expr string
	}{
		{"string", `"hello"`},
		{"list", "[1 2 3]"},
		{"set", "{a = 1;}"},
		{"subtraction", "5 - 3"},
		{"multiplication", "2 * 3"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := compileAndEvaluateString(tt.expr)
			if err == nil {
				t.Errorf("Expected error for unsupported feature, got nil")
			}
		})
	}
}

// Helper functions

func compileAndEvaluate(nixFile string) (int, error) {
	// Parse Nix file
	p, err := parser.ParseFile(nixFile)
	if err != nil {
		return 0, err
	}

	// Translate to Lambda calculus
	translator := compiler.NewTranslator(p)
	term, err := translator.Translate()
	if err != nil {
		return 0, err
	}

	// Evaluate
	return evaluate(term)
}

func compileAndEvaluateString(nixExpr string) (int, error) {
	// Parse Nix string
	p, err := parser.ParseString(nixExpr)
	if err != nil {
		return 0, err
	}

	// Translate to Lambda calculus
	translator := compiler.NewTranslator(p)
	term, err := translator.Translate()
	if err != nil {
		return 0, err
	}

	// Evaluate
	return evaluate(term)
}

func evaluate(term lambda.Term) (int, error) {
	// Create network
	net := deltanet.NewNetwork()

	// Translate lambda term to deltanet
	rootNode, rootPort, varNames := lambda.ToDeltaNet(term, net)

	// Connect to output
	output := net.NewVar()
	net.Link(rootNode, rootPort, output, 0)

	// Reduce
	net.ReduceAll()

	// Get result
	resultNode, resultPort := net.GetLink(output, 0)
	result := lambda.FromDeltaNet(net, resultNode, resultPort, varNames)

	// Try to decode as Church numeral
	if num, ok := decodeChurchNumeral(result); ok {
		return num, nil
	}

	return 0, nil
}

// TestCompilerPackage tests the compiler package directly
func TestTranslatorIntNode(t *testing.T) {
	p, err := parser.ParseString("123")
	if err != nil {
		t.Fatalf("Parse error: %v", err)
	}

	translator := compiler.NewTranslator(p)
	term, err := translator.Translate()
	if err != nil {
		t.Fatalf("Translation error: %v", err)
	}

	result, err := evaluate(term)
	if err != nil {
		t.Fatalf("Evaluation error: %v", err)
	}

	if result != 123 {
		t.Errorf("Expected 123, got %d", result)
	}
}

func TestTranslatorFunction(t *testing.T) {
	p, err := parser.ParseString("x: x")
	if err != nil {
		t.Fatalf("Parse error: %v", err)
	}

	translator := compiler.NewTranslator(p)
	term, err := translator.Translate()
	if err != nil {
		t.Fatalf("Translation error: %v", err)
	}

	// Check it's an abstraction
	abs, ok := term.(lambda.Abs)
	if !ok {
		t.Fatalf("Expected Abs, got %T", term)
	}

	if abs.Arg != "x" {
		t.Errorf("Expected argument 'x', got '%s'", abs.Arg)
	}
}

func TestTranslatorNestedFunctions(t *testing.T) {
	p, err := parser.ParseString("x: y: z: x")
	if err != nil {
		t.Fatalf("Parse error: %v", err)
	}

	translator := compiler.NewTranslator(p)
	term, err := translator.Translate()
	if err != nil {
		t.Fatalf("Translation error: %v", err)
	}

	// Check it's nested abstractions
	abs1, ok := term.(lambda.Abs)
	if !ok {
		t.Fatalf("Expected first Abs, got %T", term)
	}

	abs2, ok := abs1.Body.(lambda.Abs)
	if !ok {
		t.Fatalf("Expected second Abs, got %T", abs1.Body)
	}

	abs3, ok := abs2.Body.(lambda.Abs)
	if !ok {
		t.Fatalf("Expected third Abs, got %T", abs2.Body)
	}

	// Body should be a variable reference to x
	varX, ok := abs3.Body.(lambda.Var)
	if !ok {
		t.Fatalf("Expected Var, got %T", abs3.Body)
	}

	if varX.Name != "x" {
		t.Errorf("Expected variable 'x', got '%s'", varX.Name)
	}
}

func TestLambdaTermString(t *testing.T) {
	tests := []struct {
		name string
		expr string
	}{
		{"simple_var", "x"},
		{"simple_abs", "x: x"},
		{"simple_app", "(x: x) y"},
		{"nested", "x: y: x y"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p, err := parser.ParseString(tt.expr)
			if err != nil {
				t.Fatalf("Parse error: %v", err)
			}

			translator := compiler.NewTranslator(p)
			term, err := translator.Translate()
			if err != nil {
				t.Fatalf("Translation error: %v", err)
			}

			str := term.String()
			if str == "" {
				t.Error("Expected non-empty string representation")
			}
		})
	}
}

func TestChurchNumeralEncoding(t *testing.T) {
	// Test that integers are properly encoded and decoded
	testCases := []struct {
		value int
		expr  string
	}{
		{0, "0"},
		{1, "1"},
		{2, "2"},
		{5, "5"},
		{10, "10"},
		{42, "42"},
		{100, "100"},
	}

	for _, tc := range testCases {
		t.Run(tc.expr, func(t *testing.T) {
			result, err := compileAndEvaluateString(tc.expr)
			if err != nil {
				t.Fatalf("Failed to evaluate %s: %v", tc.expr, err)
			}

			if result != tc.value {
				t.Errorf("Expected %d, got %d", tc.value, result)
			}
		})
	}
}

func TestMain(m *testing.M) {
	// Ensure examples directory exists before running tests
	if _, err := os.Stat("../../examples"); os.IsNotExist(err) {
		// Running from different directory, try current
		if _, err := os.Stat("examples"); os.IsNotExist(err) {
			panic("examples directory not found")
		}
	}

	os.Exit(m.Run())
}
