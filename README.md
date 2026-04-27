# Memory Notifier v2.0

[![Go Version](https://img.shields.io/badge/Go-1.21%2B-blue)](https://golang.org/)
[![License](https://img.shields.io/badge/License-MIT-green)](LICENSE)

A feature-rich Go application that monitors system memory, sends Growl notifications, and automatically triggers memory cleanup with configurable thresholds and actions.

## 👤 Author
**Hadi Cahyadi**  
GitHub: [@cumulus13](https://github.com/cumulus13)  
Repository: [github.com/cumulus13/memory_notification](https://github.com/cumulus13/memory_notification)

## ✨ Features

### Core Features
- 📊 **Real-time memory monitoring** with detailed statistics
- 🔔 **Growl notifications** before and after memory cleanup
- 🧹 **Automated cleanup** using configurable commands
- ⚙️ **YAML-based configuration** with sensible defaults

### Advanced Features (v2.0)
- 📈 **Configurable memory thresholds** for warnings
- 🔄 **Retry logic** when memory targets aren't met
- 🎯 **Conditional actions** based on memory state (critical/low/ok)
- 🖼️ **Custom icon paths** configurable via settings
- 📝 **File logging** with rotation support
- ⏱️ **Continuous monitoring** mode with configurable intervals
- 🚨 **Priority-based notifications** (sticky, priority levels)
- 🔧 **Multiple cleanup commands** support with execution tracking

## 📦 Installation

### Prerequisites

1. **Go 1.21 or later**
2. **Growl for Windows** (or compatible GNTP server)
3. **cleanmem.exe** (or your preferred memory cleanup tool)

### Install from Source

```bash
# Clone the repository
git clone https://github.com/cumulus13/memory_notification.git
cd memory_notification

# Install dependencies
go mod download

# Build
go build -o memory_notification.exe ./cmd/memory_notification/

# Optional: Install globally
go install ./cmd/memory_notification/
```

### Download Binary

Pre-built binaries are available in the [Releases](https://github.com/cumulus13/memory_notification/releases) section.

## 🚀 Quick Start

### 1. Basic Usage

```bash
# Run with default settings
./memory_notification.exe

# Use custom config file
./memory_notification.exe -config custom_config.yaml

# Show version
./memory_notification.exe -version
```

### 2. Configuration

The application auto-generates a `config.yaml` on first run. Customize it to your needs:

```yaml
# Enable threshold monitoring
memory_threshold:
  enabled: true
  available_min_percent: 25  # Warn when available < 25%
  used_max_percent: 75       # Warn when used > 75%
  max_retries: 5             # Retry cleanup up to 5 times
  retry_delay: 60            # Wait 60 seconds between retries
  check_interval: 300        # Check every 5 minutes (0 = once)

# Customize cleanup commands
cleanup_actions:
  commands:
    - "cleanmem.exe"
    - "ipconfig /flushdns"

# Set custom icon
growl:
  icon_path: "C:/icons/custom_memory.png"
  icon_mode: "binary"
```

### 3. Advanced: Conditional Actions

```yaml
actions:
  on_memory_critical:
    available_below: 10  # Trigger when < 10% available
    commands:
      - "taskkill /f /im chrome.exe"
      - "taskkill /f /im firefox.exe"
    notification:
      title: "🚨 CRITICAL: Memory Shortage!"
      priority: 2
      sticky: true
  
  on_memory_low:
    available_below: 25
    commands:
      - "cleanmem.exe"
    notification:
      title: "⚠️ Low Memory Warning"
      priority: 1
  
  on_memory_ok:
    available_above: 50
    notification:
      title: "✅ Memory Status Good"
      priority: -1
```

## 📋 Configuration Reference

| Section | Key | Type | Default | Description |
|---------|-----|------|---------|-------------|
| `app` | `name` | string | `Memory Notifier` | Application name for Growl |
| `app` | `debug` | bool | `false` | Enable debug logging |
| `growl` | `host` | string | `localhost` | GNTP server address |
| `growl` | `port` | int | `23053` | GNTP server port |
| `growl` | `icon_mode` | string | `binary` | Icon delivery mode |
| `growl` | `icon_path` | string | `""` | Custom icon file path |
| `memory_threshold` | `enabled` | bool | `false` | Enable threshold monitoring |
| `memory_threshold` | `available_min_percent` | float | `20` | Min available % threshold |
| `memory_threshold` | `used_max_percent` | float | `80` | Max used % threshold |
| `memory_threshold` | `check_interval` | int | `0` | Monitoring interval (seconds) |
| `memory_threshold` | `max_retries` | int | `3` | Max cleanup retries |
| `memory_threshold` | `retry_delay` | int | `30` | Delay between retries |
| `cleanup_actions` | `commands` | []string | `[cleanmem.exe]` | Cleanup commands to run |
| `actions` | `on_memory_critical` | object | `null` | Critical memory actions |
| `actions` | `on_memory_low` | object | `null` | Low memory actions |
| `actions` | `on_memory_ok` | object | `null` | OK memory actions |
| `logging` | `file` | string | `memory_notifier.log` | Log file path |
| `logging` | `level` | string | `info` | Log level |

## 🎯 Use Cases

### 1. Scheduled Memory Cleanup
```bash
# Add to Windows Task Scheduler to run every hour
schtasks /create /tn "Memory Cleanup" /tr "C:\tools\memory_notifier.exe" /sc hourly
```

### 2. Continuous Monitoring Mode
```yaml
memory_threshold:
  enabled: true
  check_interval: 300  # Check every 5 minutes
  max_retries: 0       # Unlimited retries
```

### 3. Aggressive Cleanup for Low-Memory Systems
```yaml
actions:
  on_memory_critical:
    available_below: 15
    commands:
      - "cleanmem.exe"
      - "taskkill /f /im chrome.exe"
      - "taskkill /f /im slack.exe"
      - "taskkill /f /im spotify.exe"
```

## 🐛 Troubleshooting

### Common Issues

1. **Growl notifications not appearing**
   - Ensure Growl for Windows is running
   - Check firewall settings (port 23053)
   - Try different `icon_mode`: `dataurl` or `fileurl`

2. **cleanmem.exe not found**
   - Add to system PATH or place in same directory
   - Use absolute path in config: `C:/tools/cleanmem.exe`

3. **Permission errors**
   - Run as Administrator for system-wide cleanup
   - Check file permissions for log file

### Debug Mode
```bash
# Enable debug output
DEBUG=1 ./memory_notification.exe

# Or in config:
app:
  debug: true
```

## 🤝 Contributing

Contributions are welcome! Please:
1. Fork the repository
2. Create a feature branch
3. Submit a Pull Request

## 📄 License

MIT License - see LICENSE file for details.

## 📚 Changelog

### v2.0.0 (Current)
- ✨ Config file support (YAML)
- ✨ Memory threshold monitoring
- ✨ Conditional actions based on memory state
- ✨ Custom icon path support
- ✨ File logging with rotation
- ✨ Continuous monitoring mode
- ✨ Priority-based notifications
- ✨ Multiple cleanup commands
- ✨ Retry logic for failed cleanups

### v1.0.0
- 🎉 Initial release
- Basic memory monitoring and notifications
- cleanmem.exe integration

## 🙏 Acknowledgments

- [go-gntp](https://github.com/cumulus13/go-gntp) - GNTP client for Go
- [gopsutil](https://github.com/shirou/gopsutil) - System information library
- Growl for Windows team

## 👤 Author
        
[Hadi Cahyadi](mailto:cumulus13@gmail.com)
    

[![Buy Me a Coffee](https://www.buymeacoffee.com/assets/img/custom_images/orange_img.png)](https://www.buymeacoffee.com/cumulus13)

[![Donate via Ko-fi](https://ko-fi.com/img/githubbutton_sm.svg)](https://ko-fi.com/cumulus13)
 
[Support me on Patreon](https://www.patreon.com/cumulus13)