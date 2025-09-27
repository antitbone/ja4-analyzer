# Instructions pour l'installation des dépendances

## Sur Ubuntu/Debian

```bash
sudo apt update
sudo apt install -y libpcap-dev
```

## Sur CentOS/RHEL/Fedora

```bash
# CentOS/RHEL
sudo yum install -y libpcap-devel

# Ou Fedora
sudo dnf install -y libpcap-devel
```

## Sur Alpine

```bash
apk add --no-cache libpcap-dev
```

## Vérification

Après installation, vous devriez pouvoir compiler l'application :

```bash
cd /home/antitbone/code/ja3
go mod tidy
go build .
```

## Compilation croisée

Pour compiler l'application pour d'autres architectures :

GOOS=linux GOARCH=amd64 go build -o ja4-analyzer-amd64 .
GOOS=linux GOARCH=arm GOARM=7 go build -o ja4-analyzer-arm .
GOOS=linux GOARCH=arm64 go build -o ja4-analyzer-arm64 .
CGO_ENABLED=0 GOOS=linux GOARCH=arm GOARM=7 go build -tags netgo -o ja4-analyzer-arm .

Cependant, cela pourrait limiter certaines fonctionnalités de capture réseau.