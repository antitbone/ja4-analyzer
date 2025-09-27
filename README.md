# JA3/JA4 TLS Fingerprinting Analyzer

This application captures TLS Client Hello packets and generates JA4 signatures for network traffic analysis.

## Project Structure

```
ja3-ja4-analyzer/
├── cmd/
│   └── ja3-analyzer/           # Main application entry point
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
│   ├── build_native.sh
│   ├── build_rpi_amd64.sh
│   ├── build.sh
│   └── install_systemd_service.sh
├── deployments/                # Deployment configurations
│   ├── systemd/                # Systemd service files
│   │   └── ja3-analyzer.service
│   └── rpm/                    # RPM packaging files
│       ├── ja3-analyzer.spec
│       └── Makefile
├── docs/                       # Documentation
├── go.mod
├── go.sum
└── PROJECT_STRUCTURE.md        # Explanation of project organization
```

## Building the Application

### Prerequisites
- Go 1.22+
- libpcap development headers (`libpcap-dev` on Debian/Ubuntu, `libpcap-devel` on RHEL/CentOS)

### Quick Build
```bash
# Build for current architecture
go build ./cmd/ja3-analyzer/

# Build for AMD64 Linux (production)
scripts/build_amd64.sh
```

## Running the Application

```bash
# With custom configuration
sudo ./ja3-analyzer -config configs/default_config.yaml

# With default settings
sudo ./ja3-analyzer
```

## Deployment Options

### Option 1: Systemd Service
For production deployment on systemd-based systems:

```bash
# Install using the automated script
sudo scripts/install_systemd_service.sh
```

### Option 2: RPM Package (RHEL/CentOS/Rocky Linux)
For RPM-based systems:

```bash
# Build the RPM
cd deployments/rpm
make rpm

# Install the RPM
sudo rpm -ivh rpmbuild/RPMS/x86_64/ja3-analyzer-*.rpm
```

## Configuration

The application supports configuration via YAML files. See `configs/default_config.yaml` for an example configuration with all available options.

## Security Features

- Path traversal protection for configuration files
- YAML content sanitization to prevent injection attacks
- Network packet validation with bounds checking
- Interface name validation
- Parameter limits to prevent resource exhaustion