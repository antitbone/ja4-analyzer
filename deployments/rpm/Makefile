# Makefile for JA4 Analyzer RPM build

# RPM build parameters
NAME = ja4-analyzer
VERSION = 1.0.0
RELEASE = 1

# Directory structure for RPM build
RPM_BUILD_ROOT = $(shell pwd)/rpmbuild
SOURCES_DIR = $(RPM_BUILD_ROOT)/SOURCES
BUILD_DIR = $(RPM_BUILD_ROOT)/BUILD
RPMS_DIR = $(RPM_BUILD_ROOT)/RPMS
SRPMS_DIR = $(RPM_BUILD_ROOT)/SRPMS

# Default target
.PHONY: all rpm clean setup check-rpmbuild

all: rpm

# Create the RPM build directory structure
setup:
	@mkdir -p $(SOURCES_DIR) $(BUILD_DIR) $(RPMS_DIR) $(SRPMS_DIR)

# Check if rpm-build tools are available
check-rpmbuild:
	@command -v rpmbuild > /dev/null || { echo "Error: rpmbuild command not found. Please install rpm-build package."; exit 1; }

# Create source tarball and build RPM
rpm: check-rpmbuild setup
	@echo "Building RPM for $(NAME)-$(VERSION)-$(RELEASE)..."
	@echo "Creating source tarball..."
	@mkdir -p $(NAME)-$(VERSION)
	@rsync -a --exclude='rpmbuild' --exclude='*.rpm' --exclude='Makefile' . $(NAME)-$(VERSION)/
	@tar -czf $(SOURCES_DIR)/$(NAME)-$(VERSION).tar.gz $(NAME)-$(VERSION)
	@rm -rf $(NAME)-$(VERSION)
	@echo "Building RPM package..."
	@rpmbuild -ba --define "_topdir $(RPM_BUILD_ROOT)" ja4-analyzer.spec
	@echo "RPM build completed successfully!"
	@echo "RPM files are located in: $(RPM_BUILD_ROOT)/RPMS/x86_64/"
	@ls -la $(RPM_BUILD_ROOT)/RPMS/x86_64/ || echo "No RPMs found"

# Clean build artifacts
clean:
	rm -rf $(RPM_BUILD_ROOT)
	rm -f *.rpm

# Build on current system (for testing)
local-build:
	../../scripts/build_amd64.sh

help:
	@echo "Available targets:"
	@echo "  rpm     - Build the RPM package (default)"
	@echo "  clean   - Clean build artifacts"
	@echo "  local-build - Build binary locally for testing"
	@echo "  help    - Show this help"