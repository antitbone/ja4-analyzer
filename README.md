# Application JA3/JA4

Cette application capture les paquets TLS Client Hello et génère des signatures JA4 pour l'analyse de trafic réseau.

## Fonctionnalités

- Capture de paquets réseau avec filtre BPF avancé spécifique
- Extraction des données TLS pour la génération de signatures JA4
- Utilisation de la bibliothèque `github.com/voukatas/go-ja4` pour le calcul des empreintes
- Journalisation au format personnalisé : `[TIMESTAMP] IP_CLIENT:SRC_PORT -> DST_PORT [JA4_SIGNATURE]`
- Configuration via fichier YAML
- **NOUVEAU** - Capture du trafic **entrant uniquement** (filtrage intelligent des paquets destinés à des adresses locales)
- **NOUVEAU** - Scripts de build pour Raspberry Pi et AMD64
- **NOUVEAU** - Sécurité renforcée : validation des entrées, protection contre les attaques de type path traversal et YAML

## Dépendances système

Pour compiler cette application, vous devez installer les paquets système suivants :

```bash
sudo apt install libpcap-dev
```

## Installation

1. Assurez-vous que Go 1.22+ est installé
2. Installez les dépendances système
3. Clonez le projet
4. Téléchargez les dépendances Go :

```bash
go mod tidy
```

## Compilation

### Utilisation des scripts de build (recommandé)

L'application inclut des scripts de build pour simplifier la compilation :

```bash
# Pour une compilation spécifique AMD64 (sans dépendances de cross-compilation)
./build_amd64.sh

# Pour une compilation spécifique Raspberry Pi et AMD64
./build_rpi_amd64.sh

# Pour une compilation multi-plateforme
./build.sh

# Pour une compilation native sur l'architecture cible (recommandé pour Raspberry Pi)
./build_native.sh
```

### Compilation manuelle

Pour votre système local :
```bash
go build .
```

Pour AMD64 (Linux) :
```bash
GOOS=linux GOARCH=amd64 go build -o ja3_amd64 .
```

Pour ARM (Raspberry Pi) :
```bash
# Nécessite l'installation de libpcap-dev sur le système cible
GOOS=linux GOARCH=arm GOARM=7 go build -o ja3_arm .
```

## Exécution

L'application nécessite les privilèges root pour capturer les paquets réseau :

```bash
sudo ./ja3 -config config.yaml
```

Ou sans fichier de configuration (utilise les valeurs par défaut) :

```bash
sudo ./ja3
```

## Déploiement en tant que service systemd

Pour déployer l'application comme un service système, vous avez deux options :

### Option 1 : Installation manuelle

1. Compilez l'application pour AMD64 :
```bash
./build_amd64.sh
```

2. Copiez le binaire dans un emplacement système :
```bash
sudo cp bin/ja3_linux_amd64 /usr/local/bin/ja3
sudo chmod +x /usr/local/bin/ja3
```

3. Créez le répertoire de configuration et copiez le fichier de configuration :
```bash
sudo mkdir -p /etc/ja3
sudo cp config/systemd_default_config.yaml /etc/ja3/config.yaml
```

4. Modifiez la configuration selon vos besoins :
```bash
sudo nano /etc/ja3/config.yaml
```

5. Copiez le fichier de service systemd :
```bash
sudo cp ja3.service /etc/systemd/system/
```

6. Rechargez la configuration systemd :
```bash
sudo systemctl daemon-reload
```

7. Activez et démarrez le service :
```bash
sudo systemctl enable ja3
sudo systemctl start ja3
```

8. Vérifiez l'état du service :
```bash
sudo systemctl status ja3
```

9. Consultez les logs du service :
```bash
sudo journalctl -u ja3 -f
```

### Option 2 : Installation automatisée avec le script

Un script d'installation automatisé est disponible :
```bash
sudo ./install_systemd_service.sh
```

### Option 3 : Installation via RPM (pour CentOS 7, Rocky Linux 10, etc.)

1. Assurez-vous que les dépendances sont installées :
```bash
# Pour CentOS 7 / Rocky Linux
sudo yum install -y rpm-build golang libpcap-devel systemd
# ou pour Rocky Linux 9+
sudo dnf install -y rpm-build golang libpcap-devel systemd
```

2. Construisez le RPM :
```bash
make rpm
```

3. Installez le paquet RPM :
```bash
# Le paquet se trouve dans rpmbuild/RPMS/x86_64/
sudo rpm -ivh rpmbuild/RPMS/x86_64/ja3-*.rpm
```

4. Le service est automatiquement activé et démarré après installation.

Pour désinstaller le paquet RPM :
```bash
sudo rpm -e ja3
```

## Options de configuration

Le fichier `config.yaml` permet de configurer :

- L'interface réseau à écouter
- Le port à surveiller (443 par défaut)
- Le filtre BPF personnalisé
- Le format de sortie
- Les options de journalisation

## Format de log

Les logs sont générés dans le format suivant :
```
[TIMESTAMP] IP_CLIENT:SRC_PORT -> DST_PORT [JA4_SIGNATURE]
```

Cela permet une corrélation facile avec les logs NCSA ou autres systèmes de journalisation.

## Nouvelles fonctionnalités

### Filtrage du trafic entrant uniquement

L'application a été modifiée pour capturer **uniquement le trafic entrant** sur les interfaces réseau configurées. Cela signifie :

- Seuls les paquets TLS Client Hello destinés aux adresses IP locales sont traités
- Le trafic sortant (initié localement) est ignoré
- Meilleure précision pour la surveillance des connexions entrantes
- Moins de bruit dans les logs (seulement les connexions externes vers le système local)

### Scripts de build

- `build_amd64.sh` - Script simplifié pour AMD64/Linux (sans dépendances de cross-compilation)
- `build_rpi_amd64.sh` - Script dédié pour Raspberry Pi et AMD64
- `build.sh` - Script pour plusieurs plateformes
- `build_native.sh` - Script pour compilation native sur la cible
- Voir `BUILD_SCRIPTS.md` pour plus de détails

### Sécurité renforcée

L'application inclut désormais des mesures de sécurité importantes pour protéger contre diverses attaques :

#### Validation des chemins de fichiers de configuration
- Protection contre les attaques de type "path traversal" (ex: `../../../etc/passwd`)
- Vérification que les fichiers de configuration sont dans des répertoires autorisés
- Empêche l'accès non autorisé à des fichiers système via des chemins malveillants

#### Validation du contenu YAML
- Protection contre les attaques YAML comme "Billion Laughs"
- Contrôle des tailles de chaînes et des structures répétées
- Prévention des attaques par déni de service via des fichiers de configuration malveillants

#### Validation des entrées réseau
- Vérification des longueurs et tailles de paquets TLS
- Limites sur le nombre de suites de chiffrement et d'extensions TLS
- Protection contre les dépassements de tampon et les boucles infinies dans l'analyse des paquets

#### Validation des paramètres de configuration
- Contrôle des valeurs de configuration (ports, tailles de tampon, etc.)
- Vérification des noms d'interface réseau pour empêcher l'injection
- Limites de sécurité sur les valeurs critiques pour éviter les attaques par déni de service

## Bibliothèque JA4

Cette application utilise la bibliothèque `github.com/voukatas/go-ja4` pour le calcul des signatures JA4, ce qui assure une implémentation conforme à la spécification.

## Compatibilité multi-plateforme

L'application est compatible avec plusieurs architectures :
- AMD64 (x86_64) - Linux, Windows, macOS
- ARM (Raspberry Pi 3/4) - Linux
- ARM64 (Raspberry Pi 4, M1/M2 Macs) - Linux, macOS

Note : Pour une compilation croisée vers ARM, le système cible doit avoir les bibliothèques système nécessaires installées.