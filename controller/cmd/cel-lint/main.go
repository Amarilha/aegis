package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/google/cel-go/cel"
	"github.com/google/cel-go/checker/decls"
	"github.com/google/cel-go/common/types"
	"github.com/google/cel-go/common/types/ref"
	"gopkg.in/yaml.v3"
)

type Rule struct {
	Version  string `yaml:"version"`
	Metadata struct {
		ID       string   `yaml:"id"`
		Name     string   `yaml:"name"`
		Severity string   `yaml:"severity"`
		Category string   `yaml:"category"`
		Tags     []string `yaml:"tags"`
	} `yaml:"metadata"`
	Spec struct {
		Condition string `yaml:"condition"`
		Action    string `yaml:"action"`
	} `yaml:"spec"`
}

func main() {
	fmt.Println("CEL Linter - Aegis WAF Rule Validator")
	
	rulesDir := "./rules"
	if len(os.Args) > 1 {
		rulesDir = os.Args[1]
	}
	
	if _, err := os.Stat(rulesDir); os.IsNotExist(err) {
		fmt.Printf("Rules directory not found: %s\n", rulesDir)
		os.Exit(0)
	}
	
	files, err := filepath.Glob(filepath.Join(rulesDir, "*.yaml"))
	if err != nil {
		fmt.Printf("Error globbing rules: %v\n", err)
		os.Exit(1)
	}
	
	if len(files) == 0 {
		fmt.Println("No rule files found, skipping")
		os.Exit(0)
	}
	
	env, err := cel.NewEnv(
		decls.NewVariable("request", decls.NewObjectType("aegis.Request")),
		decls.NewVariable("response", decls.NewObjectType("aegis.Response")),
	)
	if err != nil {
		fmt.Printf("Failed to create CEL env: %v\n", err)
		os.Exit(1)
	}
	
	hasErrors := false
	for _, file := range files {
		content, err := os.ReadFile(file)
		if err != nil {
			fmt.Printf("Error reading %s: %v\n", file, err)
			hasErrors = true
			continue
		}
		
		var rule Rule
		if err := yaml.Unmarshal(content, &rule); err != nil {
			fmt.Printf("YAML parse error in %s: %v\n", file, err)
			hasErrors = true
			continue
		}
		
		ast, issues := env.Compile(rule.Spec.Condition)
		if issues != nil && issues.Err() != nil {
			fmt.Printf("CEL compile error in %s (rule %s): %v\n", file, rule.Metadata.ID, issues.Err())
			hasErrors = true
			continue
		}
		
		checked, issues := env.Check(ast)
		if issues != nil && issues.Err() != nil {
			fmt.Printf("CEL type-check error in %s (rule %s): %v\n", file, rule.Metadata.ID, issues.Err())
			hasErrors = true
			continue
		}
		
		fmt.Printf("✓ %s (%s) - valid\n", file, rule.Metadata.ID)
	}
	
	if hasErrors {
		fmt.Println("\nCEL lint FAILED")
		os.Exit(1)
	}
	
	fmt.Printf("\nCEL lint PASSED (%d rules validated)\n", len(files))
}