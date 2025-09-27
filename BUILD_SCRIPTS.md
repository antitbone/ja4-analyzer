# Build Scripts for JA3/JA4 Application

This directory contains scripts to build the JA3/JA4 application for different architectures.

## Available Scripts

### `build.sh`
A comprehensive build script that compiles the application for multiple platforms:
- Linux AMD64
- Linux ARM (Raspberry Pi) - *with cross-compilation warning*
- Linux ARM64 
- macOS AMD64
- Windows AMD64

### `build_rpi_amd64.sh`
A specific build script for Raspberry Pi and AMD64 architectures only.

### `build_native.sh`
A script designed to be run natively on the target architecture (recommended for ARM builds).

## Usage

### Using the comprehensive build script:
```bash
./build.sh
```

### Using the specific build script:
```bash
./build_rpi_amd64.sh
```

### For native builds (especially recommended for Raspberry Pi):
```bash
./build_native.sh
```

## Output

Binaries will be placed in the `bin/` directory with the following naming convention:
- `ja3_linux_amd64` - Linux AMD64
- `ja3_linux_arm` - Linux ARM (Raspberry Pi)
- `ja3_linux_arm64` - Linux ARM64
- `ja3_darwin_amd64` - macOS AMD64
- `ja3_windows_amd64.exe` - Windows AMD64

## Requirements

- Go 1.22 or higher
- Appropriate cross-compilation tools if building on a different architecture
- For ARM builds: It's recommended to run `build_native.sh` directly on the Raspberry Pi

## Important Notes about ARM Builds

Due to the application's dependency on libpcap (through CGO), cross-compiling for ARM architectures can be challenging. The build scripts will prompt you when attempting ARM builds. For reliable ARM builds:

1. **Recommended approach**: Run `./build_native.sh` directly on your Raspberry Pi
2. **Alternative**: Install ARM cross-compilation toolchain on your development machine

## Notes

- The application requires special permissions (root) to capture network packets
- Make sure to run the resulting binary with appropriate permissions on the target system
- The main.go file uses `//go:build !no_pcap` tag which requires libpcap development libraries