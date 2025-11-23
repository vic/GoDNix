package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/vic/godnix/pkg/parser"
)

func main() {
	parseCmd := flag.NewFlagSet("parse", flag.ExitOnError)
	printSexp := parseCmd.Bool("sexp", false, "Print Sexp")
	filePath := parseCmd.String("file", "", "Path to the Nix file to parse")
	dirPath := parseCmd.String("dir", "", "Path to the directory containing Nix files to parse")

	parseCmd.Parse(os.Args[1:])
	if *filePath != "" {
		result, err := parser.ParseFile(*filePath)
		if err != nil {
			fmt.Printf("Error parsing file: %v\n", err)
			os.Exit(1)
		}
		if *printSexp {
			fmt.Printf("%v\n", result.LispResult())
		}
	} else if *dirPath != "" {
		parseDirectory(*dirPath)
	} else {
		fmt.Println("Please provide a file path using --file or a directory path using --dir")
		os.Exit(1)
	}
}

func parseDirectory(dirPath string) {
	start := time.Now()
	fmt.Println("Reading .nix files...")

	var nixFiles []string
	err := filepath.Walk(dirPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() && strings.HasSuffix(info.Name(), ".nix") {
			nixFiles = append(nixFiles, path)
		}
		return nil
	})

	if err != nil {
		fmt.Printf("Error walking the path %s: %v\n", dirPath, err)
		return
	}

	readDuration := time.Since(start)
	fmt.Printf("Time taken to find %v .nix files: %v\n", len(nixFiles), readDuration)

	startParsing := time.Now()
	var wg sync.WaitGroup
	var mu sync.Mutex
	parsedCount := 0
	failedCount := 0
	failedFiles := []string{}

	for _, file := range nixFiles {
		wg.Add(1)
		go func(file string) {
			defer wg.Done()
			_, err := parser.ParseFile(file)
			mu.Lock()
			if err != nil {
				failedCount++
				failedFiles = append(failedFiles, file)
			} else {
				parsedCount++
			}
			mu.Unlock()
		}(file)
	}

	wg.Wait()
	parsingDuration := time.Since(startParsing)
	fmt.Printf("Parsing completed in %v\n", parsingDuration)
	fmt.Printf("Total files parsed: %d\n", parsedCount)
	fmt.Printf("Total files failed: %d\n", failedCount)
	if failedCount > 0 {
		fmt.Println("Failed files:")
		for _, file := range failedFiles {
			fmt.Println(file)
		}
	}
}
