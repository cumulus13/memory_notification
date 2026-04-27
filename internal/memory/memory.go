package memory

import (
	"fmt"
	"os/exec"
	"runtime"
	"time"

	"github.com/cumulus13/memory_notification/internal/config"
	"github.com/shirou/gopsutil/v3/mem"
)

// MemoryStats represents system memory statistics
type MemoryStats struct {
	Total        uint64
	Used         uint64
	Available    uint64
	UsedPercent  float64
	Free         uint64
	Timestamp    time.Time
}

// CommandResult represents the result of executing a command
type CommandResult struct {
	Command  string
	Output   string
	Error    error
	Duration time.Duration
}

// Monitor handles memory monitoring and cleanup operations
type Monitor struct {
	config *config.Config
}

// NewMonitor creates a new memory monitor
func NewMonitor(cfg *config.Config) *Monitor {
	return &Monitor{
		config: cfg,
	}
}

// GetMemoryStats retrieves current memory statistics
func (m *Monitor) GetMemoryStats() (*MemoryStats, error) {
	v, err := mem.VirtualMemory()
	if err != nil {
		return nil, fmt.Errorf("failed to read memory: %w", err)
	}

	return &MemoryStats{
		Total:       v.Total,
		Used:        v.Used,
		Available:   v.Available,
		UsedPercent: v.UsedPercent,
		Free:        v.Free,
		Timestamp:   time.Now(),
	}, nil
}

// AvailablePercent returns the percentage of available memory
func (s *MemoryStats) AvailablePercent() float64 {
	if s.Total == 0 {
		return 0
	}
	return float64(s.Available) / float64(s.Total) * 100
}

// Format returns a human-readable string representation of memory stats
func (s *MemoryStats) Format() string {
	return fmt.Sprintf("Used: %s / Total: %s | Available: %s (%.1f%%)",
		formatBytes(s.Used),
		formatBytes(s.Total),
		formatBytes(s.Available),
		s.AvailablePercent(),
	)
}

// FormatSimple returns a simple string representation
func (s *MemoryStats) FormatSimple() string {
	return fmt.Sprintf("Memory: %.1f%% used (Available: %s)",
		s.UsedPercent, formatBytes(s.Available))
}

// ExecuteCleanupCommands executes all configured cleanup commands
func (m *Monitor) ExecuteCleanupCommands() []CommandResult {
	var results []CommandResult

	for _, cmd := range m.config.CleanupActions.Commands {
		result := m.ExecuteCommand(cmd)
		results = append(results, result)
	}

	return results
}

// ExecuteCommand executes a single command and returns the result
func (m *Monitor) ExecuteCommand(command string) CommandResult {
	start := time.Now()

	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		cmd = exec.Command("cmd", "/C", command)
	} else {
		cmd = exec.Command("sh", "-c", command)
	}

	output, err := cmd.CombinedOutput()

	return CommandResult{
		Command:  command,
		Output:   string(output),
		Error:    err,
		Duration: time.Since(start),
	}
}

func formatBytes(b uint64) string {
	const unit = 1024
	if b < unit {
		return fmt.Sprintf("%d B", b)
	}
	div, exp := uint64(unit), 0
	for n := b / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(b)/float64(div), "KMGTPE"[exp])
}