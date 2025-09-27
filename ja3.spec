Name: ja3
Version: 1.0.0
Release: 1%{?dist}
Summary: JA3/JA4 TLS Fingerprinting Tool for Network Analysis

License: MIT
BuildArch: x86_64
URL: https://github.com/antitbone/ja3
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
# Create the binary using our AMD64 build script
./build_amd64.sh

%install
mkdir -p %{buildroot}/usr/local/bin
mkdir -p %{buildroot}/etc/ja3
mkdir -p %{buildroot}/etc/systemd/system
mkdir -p %{buildroot}/usr/share/doc/ja3

# Install the binary
install -m 755 bin/ja3_linux_amd64 %{buildroot}/usr/local/bin/ja3

# Install configuration files
install -m 644 config/systemd_default_config.yaml %{buildroot}/etc/ja3/config.yaml
install -m 644 README.md %{buildroot}/usr/share/doc/ja3/

# Install systemd service file
install -m 644 ja3.service %{buildroot}/etc/systemd/system/

# Install installation script
install -m 755 install_systemd_service.sh %{buildroot}/usr/local/bin/ja3-setup-service

%files
/usr/local/bin/ja3
/usr/local/bin/ja3-setup-service
/etc/ja3/config.yaml
/etc/systemd/system/ja3.service
/usr/share/doc/ja3/README.md

%pre
# Create ja3 user if it doesn't exist (for future enhancement if needed)
getent group ja3 >/dev/null || groupadd -r ja3
getent passwd ja3 >/dev/null || useradd -r -g ja3 -d /var/lib/ja3 -s /sbin/nologin -c "JA3 Service User" ja3 || true

%post
# Reload systemd daemon to recognize the new service
systemctl daemon-reload
# Enable the service to start at boot
systemctl enable ja3.service || : 

%preun
if [ $1 -eq 0 ]; then
    # Stop and disable the service on removal
    systemctl stop ja3.service || : 
    systemctl disable ja3.service || : 
fi

%postun
# Reload systemd daemon after removal
systemctl daemon-reload || : 

%changelog
* Sat Sep 27 2025 Antitbone <antitbone@example.com> - 1.0.0-1
- Initial RPM release with JA3/JA4 TLS fingerprinting tool
- Includes systemd service support
- Includes automated installation script