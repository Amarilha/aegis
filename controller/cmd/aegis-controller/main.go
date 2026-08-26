package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/Amarilha/aegis/controller/pkg/compiler"
	"github.com/Amarilha/aegis/controller/pkg/distribution"
	"github.com/Amarilha/aegis/controller/pkg/gitwatch"
	"github.com/Amarilha/aegis/controller/pkg/metrics"
)

var (
	version   = "dev"
	commit    = "unknown"
	date      = "unknown"
)

func main() {
	var (
		configPath = flag.String("config", "", "Path to config file")
		port       = flag.Int("port", 8080, "gRPC server port")
		metricsPort = flag.Int("metrics-port", 9090, "Prometheus metrics port")
		hotReload   = flag.Bool("hot-reload", false, "Enable hot reload on SIGHUP")
		showVersion = flag.Bool("version", false, "Show version and exit")
	)
	flag.Parse()

	if *showVersion {
		fmt.Printf("Aegis Controller v%s (commit: %s, built: %s)\n", version, commit, date)
		os.Exit(0)
	}

	fmt.Printf("Starting Aegis Controller v%s...\n", version)

	// Initialize metrics
	metrics.Init(*metricsPort)

	// Initialize CEL compiler
	celCompiler, err := compiler.New()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to initialize CEL compiler: %v\n", err)
		os.Exit(1)
	}

	// Initialize Git watcher
	gitWatcher, err := gitwatch.New(*configPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to initialize Git watcher: %v\n", err)
		os.Exit(1)
	}

	// Initialize distribution manager (hot reload)
	distMgr := distribution.New(*port, *hotReload)

	// Start components
	go celCompiler.Run()
	go gitWatcher.Run()
	go distMgr.Run()

	// Block forever
	select {}
}