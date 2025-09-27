#!/bin/bash

# Script de build multi-plateforme pour l'application JA3/JA4
# Ce script permet de compiler l'application pour différentes architectures

set -e  # Arrêter en cas d'erreur

echo "Compilation de l'application JA3/JA4 pour différentes architectures..."

# Créer le répertoire de sortie s'il n'existe pas
mkdir -p bin

# Fonction pour compiler pour une architecture spécifique
build_for_arch() {
    local os=$1
    local arch=$2
    local output_name=$3
    local description=$4

    echo "Compilation pour $description ($os/$arch)..."
    
    # Définir les variables d'environnement pour la compilation croisée
    export GOOS=$os
    export GOARCH=$arch
    
    # Déterminer le nom de l'exécutable en fonction du système d'exploitation
    local executable_name="ja3_${output_name}"
    if [ "$os" = "windows" ]; then
        executable_name="${executable_name}.exe"
    fi
    
    # Pour les builds avec CGO (nécessaires pour pcap), il faut s'assurer que CGO est activé
    # et que les dépendances C appropriées sont disponibles
    if [ "$arch" = "arm" ] || [ "$arch" = "arm64" ]; then
        echo "Compilation pour ARM nécessite des outils de cross-compilation pour CGO."
        echo "Si la compilation échoue, vous devrez compiler sur l'architecture cible."
        # Définir CGO_ENABLED=1 pour assurer que le binding C fonctionne
        export CGO_ENABLED=1
    else
        export CGO_ENABLED=1
    fi
    
    # Compiler
    go build -o "bin/${executable_name}" .
    echo "Compilation terminée: bin/${executable_name}"
    
    # Réinitialiser CGO_ENABLED pour la prochaine itération
    unset CGO_ENABLED
}

# Compilation pour Linux AMD64
build_for_arch "linux" "amd64" "linux_amd64" "Linux AMD64"

# Compilation pour Linux ARM (Raspberry Pi - ARMv6)
echo "Compilation pour Linux ARM (Raspberry Pi)..."
echo "Note : Cette compilation peut échouer si les outils de cross-compilation ARM ne sont pas installés."
echo "Dans ce cas, il faudra compiler directement sur le Raspberry Pi ou installer les cross-compilers."
echo "Souhaitez-vous tenter la compilation ARM ? (y/n)"
read -r arm_response
if [[ "$arm_response" =~ ^[Yy]$ ]]; then
    build_for_arch "linux" "arm" "linux_arm" "Linux ARM (Raspberry Pi)"
else
    echo "Compilation ARM ignorée."
fi

# Compilation pour Linux ARM64 (Raspberry Pi 4 et autres)
echo "Souhaitez-vous tenter la compilation pour Linux ARM64 (Raspberry Pi 4) ? (y/n)"
read -r arm64_response
if [[ "$arm64_response" =~ ^[Yy]$ ]]; then
    build_for_arch "linux" "arm64" "linux_arm64" "Linux ARM64"
fi

# Compilation pour macOS AMD64
build_for_arch "darwin" "amd64" "darwin_amd64" "macOS AMD64"

# Compilation pour Windows AMD64
build_for_arch "windows" "amd64" "windows_amd64" "Windows AMD64"

# Réinitialiser les variables d'environnement
unset GOOS
unset GOARCH

echo "Compilation terminée ! Les binaires sont dans le répertoire 'bin/'."