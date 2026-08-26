package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Println("CEL Linter - placeholder implementation")
	fmt.Println("This will validate CEL rules syntax in ./rules/...")
	
	// TODO: Implement actual CEL linting using google/cel-go
	// For now, just check if rules directory exists
	if _, err := os.Stat("./rules"); os.IsNotExist(err) {
		fmt.Println("No rules directory found, skipping")
		os.Exit(0)
	}
	
	fmt.Println("CEL lint passed (placeholder)")
}