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

### AMD64 (x86_64)
```bash
GOOS=linux GOARCH=amd64 go build -o ja3_amd64 .
```

### ARM (Raspberry Pi)
```bash
GOOS=linux GOARCH=arm GOARM=7 go build -o ja3_arm .
```

### ARM64
```bash
GOOS=linux GOARCH=arm64 go build -o ja3_arm64 .
```

**Remarque importante** : Pour une compilation croisée vers les architectures ARM, assurez-vous que les bibliothèques système requises (libpcap) sont accessibles ou installées dans votre environnement de compilation. Dans certains cas, la compilation croisée avec des dépendances C nécessite des outils spécifiques comme `cgo` configuré pour l'architecture cible.

Pour une compilation vers ARM sans dépendances système natives, vous pouvez utiliser le tag `netgo` :

```bash
CGO_ENABLED=0 GOOS=linux GOARCH=arm GOARM=7 go build -tags netgo -o ja3_arm .
```

Cependant, cela pourrait limiter certaines fonctionnalités de capture réseau.