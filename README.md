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
│   ├── build_native.sh
│   ├── build_rpi_amd64.sh
│   ├── build.sh
│   └── install_systemd_service.sh
├── deployments/                # Deployment configurations
│   ├── systemd/                # Systemd service files
│   │   └── ja4-analyzer.service
│   └── rpm/                    # RPM packaging files
│       ├── ja4-analyzer.spec
│       └── Makefile
├── docs/                       # Documentation
├── go.mod
├── go.sum
└── PROJECT_STRUCTURE.md        # Explanation of project organization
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

### Option 2: RPM Package (RHEL/CentOS/Rocky Linux)
For RPM-based systems, you can either:

#### Build RPMs using the traditional method:
```bash
# Build the RPM
cd deployments/rpm
make rpm

# Install the RPM
sudo rpm -ivh rpmbuild/RPMS/x86_64/ja4-analyzer-*.rpm
```

#### Build RPMs for multiple distributions using Docker:
```bash
# Build RPMs for all supported distributions
make build-rpms

# Test built RPMs
make test-rpms
```

Built RPMs will be available in the `dist/rpms/` directory, organized by distribution.

See [RPM Packaging Documentation](docs/RPM_PACKAGING.md) for more details.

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

# Build for multiple platforms
make build-multi

# Run tests
make test

# Run tests with coverage
make test-verbose
```

### Building RPM Packages

```bash
# Build RPM packages for all supported distributions
make build-rpms

# Test built RPM packages
make test-rpms
```

## Contributing

Contributions are welcome! Please see [CONTRIBUTING.md](CONTRIBUTING.md) for guidelines.

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## Acknowledgments

- JA4 fingerprinting methodology by [Salesforce](https://github.com/salesforce/ja4)
- Packet capture using gopacket library