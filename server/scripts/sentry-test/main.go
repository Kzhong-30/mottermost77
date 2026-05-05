// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

// Package main provides a simple Sentry integration test.
// Usage: go run ./scripts/sentry-test/main.go
// Requires MM_SENTRY_DSN environment variable to be set.
package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/getsentry/sentry-go"

	"github.com/mattermost/mattermost/server/platform/shared/sentry"
	"github.com/mattermost/mattermost/server/public/model"
	"github.com/mattermost/mattermost/server/public/shared/mlog"
)

var (
	dsn         = flag.String("dsn", "", "Sentry DSN (or use MM_SENTRY_DSN env var)")
	environment = flag.String("env", "test", "Environment (or use MM_SENTRY_ENVIRONMENT env var)")
	debug       = flag.Bool("debug", false, "Enable debug mode (or use MM_SENTRY_DEBUG env var)")
)

func main() {
	flag.Parse()

	if *dsn == "" {
		if envDSN := os.Getenv("MM_SENTRY_DSN"); envDSN != "" {
			*dsn = envDSN
		}
	}

	if *dsn == "" {
		fmt.Println("Error: Sentry DSN not provided")
		fmt.Println("Please set MM_SENTRY_DSN environment variable or use -dsn flag")
		fmt.Println("\nExample:")
		fmt.Println("  export MM_SENTRY_DSN=https://your-dsn@sentry.io/123456")
		fmt.Println("  go run ./scripts/sentry-test/main.go")
		os.Exit(1)
	}

	fmt.Println("=== Mattermost Sentry Integration Test ===")
	fmt.Printf("DSN: %s\n", maskDSN(*dsn))
	fmt.Printf("Environment: %s\n", *environment)
	fmt.Printf("Debug: %v\n", *debug)
	fmt.Println()

	cfg := sentry.ConfigFromEnv()
	if cfg.DSN == "" {
		cfg.DSN = *dsn
	}
	if *environment != "" && os.Getenv("MM_SENTRY_ENVIRONMENT") == "" {
		cfg.Environment = *environment
	}
	if *debug {
		cfg.Debug = true
	}
	cfg.Release = model.BuildHash

	fmt.Println("Initializing Sentry...")
	if err := sentry.Init(cfg); err != nil {
		fmt.Printf("Sentry initialization failed: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("Sentry initialized successfully!")
	fmt.Println()

	if !sentry.IsInitialized() {
		fmt.Println("Error: Sentry not initialized")
		os.Exit(1)
	}

	fmt.Println("=== Running Tests ===")

	fmt.Println("\n1. Testing CaptureMessage...")
	eventID := sentry.CaptureMessage("Mattermost Sentry test message - this is a test")
	if eventID != nil {
		fmt.Printf("   Message captured, EventID: %s\n", *eventID)
	} else {
		fmt.Println("   Note: Message may be sampled or not sent")
	}

	fmt.Println("\n2. Testing CaptureError...")
	testErr := errors.New("mattermost sentry test error: this is a simulated error for testing purposes")
	eventID = sentry.CaptureError(testErr, map[string]string{
		"test_type": "integration",
		"component": "sentry",
	})
	if eventID != nil {
		fmt.Printf("   Error captured, EventID: %s\n", *eventID)
	} else {
		fmt.Println("   Note: Error may be sampled or not sent")
	}

	fmt.Println("\n3. Testing custom tags and context...")
	sentry.WithScope(func(scope *sentry.Scope) {
		scope.SetTag("test_run", time.Now().Format(time.RFC3339))
		scope.SetTag("server_version", model.BuildNumber)
		scope.SetUser(sentry.User{
			ID:       "test-user-123",
			Username: "test.user",
			Email:    "test@example.com",
		})
		scope.SetContext("test_context", map[string]interface{}{
			"go_version": runtimeVersion(),
			"os":         osName(),
			"arch":       archName(),
		})

		eventID = sentry.CaptureMessage("Test message with custom scope")
		if eventID != nil {
			fmt.Printf("   Scoped message captured, EventID: %s\n", *eventID)
		}
	})

	fmt.Println("\n4. Testing mlog integration...")
	mlog.Info("This info log should NOT be sent to Sentry (below threshold)")
	mlog.Warn("This warn log should NOT be sent to Sentry (below threshold)")

	fmt.Println("\n5. Testing panic capture...")
	func() {
		defer func() {
			if r := recover(); r != nil {
				fmt.Printf("   Panic recovered: %v\n", r)
			}
		}()

		sentry.CapturePanic(func() {
			panic("test panic for sentry integration")
		})
	}()

	fmt.Println("\n=== Flushing Events ===")
	fmt.Println("Waiting 3 seconds for events to be sent...")
	flushed := sentry.Flush(3 * time.Second)
	if flushed {
		fmt.Println("All events flushed successfully")
	} else {
		fmt.Println("Warning: Not all events may have been flushed")
	}

	fmt.Println()
	fmt.Println("=== Test Complete ===")
	fmt.Println("\nSummary:")
	fmt.Println("  - Sentry initialization: SUCCESS")
	fmt.Println("  - Message capture: Tested")
	fmt.Println("  - Error capture: Tested")
	fmt.Println("  - Custom scope: Tested")
	fmt.Println("  - Panic capture: Tested")
	fmt.Println()
	fmt.Println("Please check your Sentry dashboard to verify events were received.")
}

func maskDSN(dsn string) string {
	parts := []rune(dsn)
	if len(parts) < 20 {
		return "***"
	}
	return string(parts[0:8]) + "..." + string(parts[len(parts)-8:])
}

func runtimeVersion() string {
	return "go1.x"
}

func osName() string {
	if v := os.Getenv("GOOS"); v != "" {
		return v
	}
	return "unknown"
}

func archName() string {
	if v := os.Getenv("GOARCH"); v != "" {
		return v
	}
	return "unknown"
}
