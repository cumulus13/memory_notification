package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/cumulus13/memory_notification/internal/config"
	"github.com/cumulus13/memory_notification/internal/memory"
	"github.com/cumulus13/memory_notification/internal/notifier"
)

var (
	configFile = flag.String("config", "config.yaml", "Path to configuration file")
	version    = flag.Bool("version", false, "Show version information")
)

const (
	appVersion = "2.0.0"
	appAuthor  = "Hadi Cahyadi"
	appRepo    = "github.com/cumulus13/memory_notification"
)

func main() {
	flag.Parse()

	if *version {
		fmt.Printf("%s v%s\nAuthor: %s\nRepository: %s\n",
			"Memory Notifier", appVersion, appAuthor, appRepo)
		os.Exit(0)
	}

	// Load configuration
	cfg, err := config.LoadConfig(*configFile)
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Setup logging
	if err := setupLogging(cfg); err != nil {
		log.Printf("Warning: Failed to setup file logging: %v", err)
	}

	log.Printf("Starting %s v%s", cfg.App.Name, cfg.App.Version)
	log.Printf("Configuration loaded from: %s", *configFile)

	// Initialize notifier
	notif, err := notifier.NewGrowlNotifier(cfg)
	if err != nil {
		log.Fatalf("Failed to initialize notifier: %v", err)
	}
	defer notif.Close()

	// Initialize memory monitor
	monitor := memory.NewMonitor(cfg)

	// ─── Stage 1: Before cleanup ───
	log.Println("Stage 1: Capturing memory before cleanup...")
	memBefore, err := monitor.GetMemoryStats()
	if err != nil {
		log.Fatalf("Failed to get memory stats: %v", err)
	}

	log.Printf("Memory before: %s", memBefore.Format())
	if err := notif.SendMemoryNotification("Before", memBefore); err != nil {
		log.Printf("Warning: Failed to send 'before' notification: %v", err)
	}

	// Execute conditional actions based on memory state
	if err := executeActions(cfg, monitor, notif, memBefore); err != nil {
		log.Printf("Error executing actions: %v", err)
	}

	// ─── Stage 2: Execute cleanup commands ───
	log.Println("Stage 2: Executing cleanup commands...")
	results := monitor.ExecuteCleanupCommands()
	for _, result := range results {
		if result.Error != nil {
			log.Printf("Error executing '%s': %v", result.Command, result.Error)
		} else {
			log.Printf("Successfully executed '%s': %s", result.Command, result.Output)
		}
	}

	// ─── Stage 3: After cleanup ───
	log.Println("Stage 3: Capturing memory after cleanup...")
	memAfter, err := monitor.GetMemoryStats()
	if err != nil {
		log.Fatalf("Failed to get memory stats: %v", err)
	}

	log.Printf("Memory after: %s (Change: %.1f%%)",
		memAfter.Format(), memBefore.UsedPercent-memAfter.UsedPercent)

	if err := notif.SendMemoryNotification("After", memAfter); err != nil {
		log.Printf("Warning: Failed to send 'after' notification: %v", err)
	}

	// ─── Stage 4: Threshold monitoring (if enabled) ───
	if cfg.MemoryThreshold.Enabled {
		log.Println("Stage 4: Starting threshold monitoring...")
		if err := monitorThresholds(cfg, monitor, notif, memAfter); err != nil {
			log.Printf("Error in threshold monitoring: %v", err)
		}
	}

	log.Println("Memory notification process completed successfully")
}

func executeActions(cfg *config.Config, monitor *memory.Monitor, notif *notifier.GrowlNotifier, stats *memory.MemoryStats) error {
	availablePercent := stats.AvailablePercent()

	// Check for critical condition
	if cfg.Actions.OnMemoryCritical != nil && availablePercent < cfg.Actions.OnMemoryCritical.AvailableBelow {
		log.Printf("CRITICAL: Available memory %.1f%% below threshold %.1f%%",
			availablePercent, cfg.Actions.OnMemoryCritical.AvailableBelow)

		// Execute critical commands
		for _, cmd := range cfg.Actions.OnMemoryCritical.Commands {
			result := monitor.ExecuteCommand(cmd)
			if result.Error != nil {
				log.Printf("Error executing critical command '%s': %v", cmd, result.Error)
			} else {
				log.Printf("Executed critical command '%s': %s", cmd, result.Output)
			}
		}

		// Send critical notification
		if cfg.Actions.OnMemoryCritical.Notification.Title != "" {
			if err := notif.SendActionNotification("critical", cfg.Actions.OnMemoryCritical.Notification.Title, stats); err != nil {
				return fmt.Errorf("failed to send critical notification: %w", err)
			}
		}
		return nil
	}

	// Check for low memory condition
	if cfg.Actions.OnMemoryLow != nil && availablePercent < cfg.Actions.OnMemoryLow.AvailableBelow {
		log.Printf("WARNING: Available memory %.1f%% below threshold %.1f%%",
			availablePercent, cfg.Actions.OnMemoryLow.AvailableBelow)

		for _, cmd := range cfg.Actions.OnMemoryLow.Commands {
			result := monitor.ExecuteCommand(cmd)
			if result.Error != nil {
				log.Printf("Error executing low memory command '%s': %v", cmd, result.Error)
			} else {
				log.Printf("Executed low memory command '%s': %s", cmd, result.Output)
			}
		}

		if cfg.Actions.OnMemoryLow.Notification.Title != "" {
			if err := notif.SendActionNotification("low", cfg.Actions.OnMemoryLow.Notification.Title, stats); err != nil {
				return fmt.Errorf("failed to send low memory notification: %w", err)
			}
		}
		return nil
	}

	// Check for OK condition
	if cfg.Actions.OnMemoryOk != nil && availablePercent > cfg.Actions.OnMemoryOk.AvailableAbove {
		log.Printf("OK: Available memory %.1f%% above threshold %.1f%%",
			availablePercent, cfg.Actions.OnMemoryOk.AvailableAbove)

		if cfg.Actions.OnMemoryOk.Notification.Title != "" {
			if err := notif.SendActionNotification("ok", cfg.Actions.OnMemoryOk.Notification.Title, stats); err != nil {
				return fmt.Errorf("failed to send OK notification: %w", err)
			}
		}
	}

	return nil
}

func monitorThresholds(cfg *config.Config, monitor *memory.Monitor, notif *notifier.GrowlNotifier, initialStats *memory.MemoryStats) error {
	retries := 0

	for {
		// Check current memory stats
		stats, err := monitor.GetMemoryStats()
		if err != nil {
			return fmt.Errorf("failed to get memory stats during monitoring: %w", err)
		}

		// Check thresholds
		if stats.AvailablePercent() < cfg.MemoryThreshold.AvailableMinPercent {
			log.Printf("WARNING: Available memory %.1f%% below minimum threshold %.1f%%",
				stats.AvailablePercent(), cfg.MemoryThreshold.AvailableMinPercent)

			// Send warning notification
			if err := notif.SendMemoryNotification("Threshold-Warning", stats); err != nil {
				log.Printf("Error sending threshold warning: %v", err)
			}

			// Try cleanup commands
			results := monitor.ExecuteCleanupCommands()
			for _, result := range results {
				if result.Error != nil {
					log.Printf("Error executing '%s': %v", result.Command, result.Error)
				}
			}

			retries++
			if retries >= cfg.MemoryThreshold.MaxRetries {
				log.Printf("Reached maximum retries (%d), stopping threshold monitoring", cfg.MemoryThreshold.MaxRetries)
				break
			}

			log.Printf("Retry %d/%d in %d seconds...", retries, cfg.MemoryThreshold.MaxRetries, cfg.MemoryThreshold.RetryDelay)
			time.Sleep(time.Duration(cfg.MemoryThreshold.RetryDelay) * time.Second)
			continue
		}

		if stats.UsedPercent > cfg.MemoryThreshold.UsedMaxPercent {
			log.Printf("WARNING: Used memory %.1f%% exceeds maximum threshold %.1f%%",
				stats.UsedPercent, cfg.MemoryThreshold.UsedMaxPercent)

			if err := notif.SendMemoryNotification("Threshold-Warning", stats); err != nil {
				log.Printf("Error sending threshold warning: %v", err)
			}
		}

		// If interval is 0, only check once
		if cfg.MemoryThreshold.CheckInterval == 0 {
			break
		}

		// Wait for next check
		time.Sleep(time.Duration(cfg.MemoryThreshold.CheckInterval) * time.Second)
	}

	return nil
}

func setupLogging(cfg *config.Config) error {
	if cfg.Logging.File != "" {
		logFile, err := os.OpenFile(cfg.Logging.File, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
		if err != nil {
			return err
		}
		log.SetOutput(logFile)
	}

	if cfg.Logging.Level == "debug" || cfg.App.Debug {
		log.SetFlags(log.Ldate | log.Ltime | log.Lmicroseconds | log.Lshortfile)
	} else {
		log.SetFlags(log.Ldate | log.Ltime)
	}

	return nil
}