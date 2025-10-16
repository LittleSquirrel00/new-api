package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/QuantumNous/new-api/internal/app"
	"github.com/QuantumNous/new-api/internal/wire"
	"go.uber.org/zap"
)

var (
	version = "1.0.0"
	build   = "dev"
)

func main() {
	var (
		showVersion = flag.Bool("version", false, "Show version information")
		showHelp    = flag.Bool("help", false, "Show help information")
		coreMode    = flag.Bool("core", false, "Run in core mode (minimal deployment)")
	)
	flag.Parse()

	if *showVersion {
		fmt.Printf("New API v%s (build: %s)\n", version, build)
		os.Exit(0)
	}

	if *showHelp {
		printHelp()
		os.Exit(0)
	}

	// 初始化应用
	var application *app.Application
	var err error

	if *coreMode {
		fmt.Println("Starting in core mode...")
		application, err = wire.InitializeCoreApp()
	} else {
		fmt.Println("Starting in full mode...")
		application, err = wire.InitializeApp()
	}

	if err != nil {
		fmt.Printf("Failed to initialize application: %v\n", err)
		os.Exit(1)
	}

	// 启动应用
	if err := application.Start(); err != nil {
		fmt.Printf("Failed to start application: %v\n", err)
		os.Exit(1)
	}

	// 等待中断信号
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	fmt.Println("Shutting down application...")

	// 优雅关闭
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := application.Stop(ctx); err != nil {
		fmt.Printf("Failed to stop application gracefully: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("Application stopped")
}

func printHelp() {
	fmt.Println("New API - A modern API gateway for AI services")
	fmt.Println()
	fmt.Println("Usage:")
	fmt.Println("  new-api [flags]")
	fmt.Println()
	fmt.Println("Flags:")
	fmt.Println("  -version    Show version information")
	fmt.Println("  -help       Show this help message")
	fmt.Println("  -core       Run in core mode (minimal deployment)")
	fmt.Println()
	fmt.Println("Environment Variables:")
	fmt.Println("  NEW_API_SERVER_PORT         Server port (default: 3000)")
	fmt.Println("  NEW_API_SERVER_MODE         Server mode: debug, release, test (default: release)")
	fmt.Println("  NEW_API_DATABASE_TYPE       Database type: mysql, postgresql, sqlite (default: sqlite)")
	fmt.Println("  NEW_API_DATABASE_DSN        Database connection string")
	fmt.Println("  NEW_API_REDIS_ENABLED       Enable Redis cache (default: false)")
	fmt.Println("  NEW_API_REDIS_ADDR          Redis address (default: localhost:6379)")
	fmt.Println("  NEW_API_ETCD_ENABLED        Enable etcd service discovery (default: false)")
	fmt.Println("  NEW_API_ETCD_ENDPOINTS      Etcd endpoints (default: localhost:2379)")
	fmt.Println("  NEW_API_QUEUE_ENABLED       Enable task queue (default: false)")
	fmt.Println("  NEW_API_METRICS_ENABLED     Enable metrics (default: true)")
	fmt.Println("  NEW_API_LOG_LEVEL           Log level: debug, info, warn, error (default: info)")
	fmt.Println("  NEW_API_LOG_FORMAT          Log format: json, console (default: json)")
	fmt.Println("  NEW_API_DEPLOYMENT_MODE     Deployment mode: core, full (default: full)")
	fmt.Println()
	fmt.Println("Configuration File:")
	fmt.Println("  The application looks for config.yaml in the following locations:")
	fmt.Println("  - Current directory")
	fmt.Println("  - ./configs/")
	fmt.Println("  - /etc/new-api/")
	fmt.Println()
	fmt.Println("Examples:")
	fmt.Println("  # Run in full mode with default settings")
	fmt.Println("  new-api")
	fmt.Println()
	fmt.Println("  # Run in core mode")
	fmt.Println("  new-api -core")
	fmt.Println()
	fmt.Println("  # Run with custom port")
	fmt.Println("  NEW_API_SERVER_PORT=8080 new-api")
	fmt.Println()
	fmt.Println("  # Run with MySQL database")
	fmt.Println("  NEW_API_DATABASE_TYPE=mysql NEW_API_DATABASE_DSN='user:pass@tcp(localhost:3306)/db' new-api")
}
