# JA4 TLS Fingerprinting Analyzer

This application captures TLS Client Hello packets and generates JA4 signatures for network traffic analysis.

## Project Structure

```
ja4-analyzer/
├── cmd/
│   └── ja4-analyzer/           # Main application entry point
│       └── main.go
├── internal/                   # Internal packages (not for external use)
│   ├── config/                 # Configuration management
│   │   ├── config.go
│   │   └── config_test.go
│   ├── ja4/                    # JA4 signature generation
│   │   ├── extractor.go
│   │   ├── extractor_test.go
│   │   └── generator.go
│   └── logger/                 # Logging functionality
│       ├── formatter.go
│       └── formatter_test.go
├── configs/                    # Configuration files
│   └── default_config.yaml
├── scripts/                    # Build and utility scripts
│   ├── build_amd64.sh
│   └── install_systemd_service.sh
├── deployments/                # Deployment configurations
│   ├── systemd/                # Systemd service files
│   │   └── ja4-analyzer.service
├── docs/                       # Documentation
├── go.mod
├── go.sum
└── Makefile
```

## Features

- Real-time JA4 fingerprint generation
- Network traffic capture and analysis
- TLS client/server hello parsing
- Support for JA4, JA4S, and JA4H fingerprints
- High-performance packet processing
- Comprehensive logging and configuration options
- Easy deployment with systemd integration
- RPM packaging for enterprise deployment
- Debug mode with `--debug` flag for packet inspection
- Enhanced BPF filtering for more accurate TLS packet detection
- Detailed TCP flags information in debug mode

## Building the Application

### Prerequisites
- Go 1.22+
- libpcap development headers (`libpcap-dev` on Debian/Ubuntu, `libpcap-devel` on RHEL/CentOS)

### Quick Build
```bash
# Build for current architecture
go build ./cmd/ja4-analyzer/

# Build for AMD64 Linux (production)
scripts/build_amd64.sh
```

## Running the Application

```bash
# With custom configuration
sudo ./ja4-analyzer -config configs/default_config.yaml

# With default settings
sudo ./ja4-analyzer
```

## Deployment Options

### Option 1: Systemd Service
For production deployment on systemd-based systems:

```bash
# Install using the automated script
sudo scripts/install_systemd_service.sh
```

## Configuration

The application supports configuration via YAML files. See `configs/default_config.yaml` for an example configuration with all available options.

## Security Features

- Path traversal protection for configuration files
- YAML content sanitization to prevent injection attacks
- Network packet validation with bounds checking
- Interface name validation
- Parameter limits to prevent resource exhaustion

## Development

### Prerequisites

- Go 1.22 or later
- Make
- GCC (for CGO-enabled pcap library)
- Docker (for multi-distribution RPM building)

### Building

```bash
# Build for current platform
make build

# Run tests
make test

# Run tests with coverage
make test-verbose
```

## Acknowledgments

- JA4 fingerprinting methodology by [Salesforce](https://github.com/salesforce/ja4)
- Packet capture using gopacket library