Name: ja3-analyzer
Version: 1.0.0
Release: 1%{?dist}
Summary: JA3/JA4 TLS Fingerprinting Tool for Network Analysis

License: MIT
BuildArch: x86_64
URL: https://github.com/antitbone/ja3-ja4-analyzer
Source0: %{name}-%{version}.tar.gz

# Dependencies required for build and runtime
BuildRequires: golang >= 1.22, gcc, make
Requires: golang >= 1.22, libpcap-devel, systemd

%description
JA3/JA4 TLS Fingerprinting Tool for Network Analysis.
This application captures TLS Client Hello packets and generates JA4 signatures
for network traffic analysis. It provides security monitoring capabilities
by analyzing TLS handshake patterns from network traffic.

%prep
%setup -n %{name}-%{version}

%build
# Create the binary using our AMD64 build script from scripts directory
cd scripts && ./build_amd64.sh && cd ..

%install
mkdir -p %{buildroot}/usr/local/bin
mkdir -p %{buildroot}/etc/ja3-analyzer
mkdir -p %{buildroot}/etc/systemd/system
mkdir -p %{buildroot}/usr/share/doc/ja3-analyzer

# Install the binary (built to bin directory by script)
install -m 755 bin/ja3_linux_amd64 %{buildroot}/usr/local/bin/ja3-analyzer

# Install configuration files
install -m 644 configs/systemd_default_config.yaml %{buildroot}/etc/ja3-analyzer/config.yaml
install -m 644 README.md %{buildroot}/usr/share/doc/ja3-analyzer/

# Install systemd service file
install -m 644 deployments/systemd/ja3-analyzer.service %{buildroot}/etc/systemd/system/

# Install installation script
install -m 755 scripts/install_systemd_service.sh %{buildroot}/usr/local/bin/ja3-analyzer-setup

%files
/usr/local/bin/ja3-analyzer
/usr/local/bin/ja3-analyzer-setup
/etc/ja3-analyzer/config.yaml
/etc/systemd/system/ja3-analyzer.service
/usr/share/doc/ja3-analyzer/README.md

%pre
# Create ja3-analyzer user if it doesn't exist (for future enhancement if needed)
getent group ja3-analyzer >/dev/null || groupadd -r ja3-analyzer
getent passwd ja3-analyzer >/dev/null || useradd -r -g ja3-analyzer -d /var/lib/ja3-analyzer -s /sbin/nologin -c "JA3/JA4 Analyzer Service User" ja3-analyzer || true

%post
# Reload systemd daemon to recognize the new service
systemctl daemon-reload
# Enable the service to start at boot
systemctl enable ja3-analyzer.service || : 

%preun
if [ $1 -eq 0 ]; then
    # Stop and disable the service on removal
    systemctl stop ja3-analyzer.service || : 
    systemctl disable ja3-analyzer.service || : 
fi

%postun
# Reload systemd daemon after removal
systemctl daemon-reload || : 

%changelog
* Sat Sep 27 2025 Antitbone <antitbone@example.com> - 1.0.0-1
- Initial RPM release with JA3/JA4 TLS fingerprinting tool
- Includes systemd service support
- Includes automated installation script