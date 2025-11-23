package main

import (
	"fmt"
	"os"
	"time"

	"github.com/vic/godnet/pkg/deltanet"
	"github.com/vic/godnet/pkg/lambda"
	"github.com/vic/godnix/pkg/compiler"
	"github.com/vic/godnix/pkg/parser"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintf(os.Stderr, "Usage: %s <file.nix> [output]\n", os.Args[0])
		os.Exit(1)
	}

	nixFile := os.Args[1]
	outputName := ""
	if len(os.Args) > 2 {
		outputName = os.Args[2]
	}

	if err := compileAndRun(nixFile, outputName); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func compileAndRun(nixFile, outputName string) error {
	// Parse Nix file
	fmt.Fprintf(os.Stderr, "Parsing %s...\n", nixFile)
	p, err := parser.ParseFile(nixFile)
	if err != nil {
		return fmt.Errorf("parse error: %w", err)
	}

	// Translate to Lambda calculus
	fmt.Fprintf(os.Stderr, "Translating to Lambda calculus...\n")
	translator := compiler.NewTranslator(p)
	term, err := translator.Translate()
	if err != nil {
		return fmt.Errorf("translation error: %w", err)
	}

	fmt.Fprintf(os.Stderr, "Lambda term: %s\n\n", term)

	// Evaluate directly using deltanet
	fmt.Fprintf(os.Stderr, "Evaluating...\n")
	fmt.Fprintf(os.Stderr, "=================================\n")
	return evaluateDirect(term)
}

func evaluateDirect(term lambda.Term) error {
	// Create network
	net := deltanet.NewNetwork()

	// Translate lambda term to deltanet
	rootNode, rootPort, varNames := lambda.ToDeltaNet(term, net)

	// Connect to output
	output := net.NewVar()
	net.Link(rootNode, rootPort, output, 0)

	// Reduce
	start := time.Now()
	net.ReduceAll()
	elapsed := time.Since(start)

	// Get result
	resultNode, resultPort := net.GetLink(output, 0)
	result := lambda.FromDeltaNet(net, resultNode, resultPort, varNames)

	// Try to decode as Church numeral
	if num, ok := decodeChurchNumeral(result); ok {
		fmt.Printf("%d\n", num)
	} else {
		fmt.Printf("%s\n", result)
	}

	// Print stats
	stats := net.GetStats()
	seconds := elapsed.Seconds()
	fmt.Fprintf(os.Stderr, "\nStats:\n")
	fmt.Fprintf(os.Stderr, "Time: %v\n", elapsed)
	fmt.Fprintf(os.Stderr, "Total Reductions: %d", stats.TotalReductions)
	if seconds > 0 {
		fmt.Fprintf(os.Stderr, " (%.2f ops/sec)", float64(stats.TotalReductions)/seconds)
	}
	fmt.Fprintf(os.Stderr, "\n")

	return nil
}

// decodeChurchNumeral attempts to decode a lambda term as a Church numeral
// Church numeral: λf. λx. f (f (... (f x) ...))
func decodeChurchNumeral(term lambda.Term) (int, bool) {
	// Must be: λf. λx. body
	abs1, ok := term.(lambda.Abs)
	if !ok {
		return 0, false
	}

	abs2, ok := abs1.Body.(lambda.Abs)
	if !ok {
		return 0, false
	}

	// Count applications of f to x
	count := 0
	current := abs2.Body

	for {
		app, ok := current.(lambda.App)
		if !ok {
			break
		}

		// Check if function is the f variable
		funVar, ok := app.Fun.(lambda.Var)
		if !ok || funVar.Name != abs1.Arg {
			return 0, false
		}

		count++
		current = app.Arg
	}

	// Final term should be x
	if varX, ok := current.(lambda.Var); ok && varX.Name == abs2.Arg {
		return count, true
	}

	return 0, false
}
