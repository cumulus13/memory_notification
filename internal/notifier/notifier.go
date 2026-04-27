package notifier

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/cumulus13/go-gntp"
	"github.com/cumulus13/memory_notification/internal/config"
	"github.com/cumulus13/memory_notification/internal/memory"
)

// GrowlNotifier handles sending notifications via Growl
type GrowlNotifier struct {
	client       *gntp.Client
	config       *config.Config
	iconPath     string
	notificationTypes map[string]bool
}

// NewGrowlNotifier creates a new Growl notifier
func NewGrowlNotifier(cfg *config.Config) (*GrowlNotifier, error) {
	// Resolve icon path
	iconPath, err := resolveIconPath(cfg)
	if err != nil {
		return nil, fmt.Errorf("failed to resolve icon path: %w", err)
	}

	// Create GNTP client
	client := gntp.NewClient(cfg.App.Name)
	client.WithHost(cfg.Growl.Host)
	client.WithPort(cfg.Growl.Port)
	
	if cfg.App.Debug {
		client.WithDebug(true)
	}

	// Set icon mode
	switch cfg.Growl.IconMode {
	case "binary":
		client.WithIconMode(gntp.IconModeBinary)
	case "dataurl":
		client.WithIconMode(gntp.IconModeDataURL)
	case "fileurl":
		client.WithIconMode(gntp.IconModeFileURL)
	case "httpurl":
		client.WithIconMode(gntp.IconModeHttpURL)
	default:
		client.WithIconMode(gntp.IconModeBinary)
	}

	if cfg.Growl.Timeout > 0 {
		client.WithTimeout(time.Duration(cfg.Growl.Timeout) * time.Second)
	}

	return &GrowlNotifier{
		client:            client,
		config:            cfg,
		iconPath:          iconPath,
		notificationTypes: make(map[string]bool),
	}, nil
}

// SendMemoryNotification sends a memory status notification
func (n *GrowlNotifier) SendMemoryNotification(stage string, stats *memory.MemoryStats) error {
	title := fmt.Sprintf("Memory %s: %.1f%% used", stage, stats.UsedPercent)
	message := stats.Format()
	
	return n.sendNotification("Memory-Status", title, message, -1, false)
}

// SendActionNotification sends a notification triggered by an action
func (n *GrowlNotifier) SendActionNotification(eventType, title string, stats *memory.MemoryStats) error {
	message := stats.FormatSimple()
	
	// Set different priorities based on event type
	var priority int
	var sticky bool
	
	switch eventType {
	case "critical":
		priority = 2
		sticky = true
	case "low":
		priority = 1
		sticky = false
	case "ok":
		priority = -1
		sticky = false
	default:
		priority = 0
		sticky = false
	}
	
	return n.sendNotification("Memory-Action", title, message, priority, sticky)
}

func (n *GrowlNotifier) sendNotification(eventType, title, message string, priority int, sticky bool) error {
	// Load icon
	icon, err := gntp.LoadResource(n.iconPath)
	if err != nil {
		return fmt.Errorf("failed to load icon: %w", err)
	}

	// Register notification type if not already registered
	if !n.notificationTypes[eventType] {
		notifType := gntp.NewNotificationType(eventType).
			WithDisplayName(title).
			WithIcon(icon)
		
		if err := n.client.Register([]*gntp.NotificationType{notifType}); err != nil {
			// Ignore "already registered" errors
			if !isAlreadyRegistered(err) {
				return fmt.Errorf("failed to register notification type: %w", err)
			}
		}
		n.notificationTypes[eventType] = true
	}

	// Send notification with options
	options := gntp.NewNotifyOptions()
	
	if priority != -1 {
		options.WithPriority(priority)
	}
	
	if sticky {
		options.WithSticky(true)
	}

	if err := n.client.NotifyWithOptions(eventType, title, message, options); err != nil {
		return fmt.Errorf("failed to send notification: %w", err)
	}

	if n.config.App.Debug {
		log.Printf("Notification sent: [%s] %s\n%s", eventType, title, message)
	}

	return nil
}

// Close closes the notifier
func (n *GrowlNotifier) Close() {
	if n.client != nil {
		n.client.Close()
	}
}

func resolveIconPath(cfg *config.Config) (string, error) {
	// If custom icon path is specified in config, use it
	if cfg.Growl.IconPath != "" {
		if _, err := os.Stat(cfg.Growl.IconPath); err == nil {
			return cfg.Growl.IconPath, nil
		}
		return "", fmt.Errorf("custom icon not found: %s", cfg.Growl.IconPath)
	}

	// Look for memon.png in various locations
	searchPaths := []string{
		"memon.png",
		filepath.Join("assets", "memon.png"),
		filepath.Join("icons", "memon.png"),
	}

	// Also check executable directory
	if exe, err := os.Executable(); err == nil {
		exeDir := filepath.Dir(exe)
		searchPaths = append(searchPaths, filepath.Join(exeDir, "memon.png"))
	}

	for _, path := range searchPaths {
		if _, err := os.Stat(path); err == nil {
			return path, nil
		}
	}

	return "", fmt.Errorf("icon file not found in any of: %v", searchPaths)
}

func isAlreadyRegistered(err error) bool {
	if err == nil {
		return false
	}
	errStr := err.Error()
	return contains(errStr, "already registered") || contains(errStr, "duplicate")
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && searchString(s, substr)
}

func searchString(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if equalFold(s[i:i+len(substr)], substr) {
			return true
		}
	}
	return false
}

func equalFold(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := 0; i < len(a); i++ {
		ca, cb := a[i], b[i]
		if ca >= 'A' && ca <= 'Z' {
			ca += 'a' - 'A'
		}
		if cb >= 'A' && cb <= 'Z' {
			cb += 'a' - 'A'
		}
		if ca != cb {
			return false
		}
	}
	return true
}