#!/bin/bash

# Script de build spécifique pour Raspberry Pi et AMD64
# Ce script compile l'application pour Raspberry Pi (ARM) et AMD64

set -e  # Arrêter en cas d'erreur

echo "Compilation de l'application JA3/JA4 pour Raspberry Pi et AMD64..."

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
    
    # Le nom de l'exécutable
    local executable_name="ja3_${output_name}"
    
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
build_for_arch "linux" "amd64" "amd64" "Linux AMD64"

# Compilation pour Raspberry Pi (ARM)
echo "Compilation pour Raspberry Pi (ARM)..."
echo "Note : Cette compilation peut échouer si les outils de cross-compilation ARM ne sont pas installés."
echo "Dans ce cas, il faudra compiler directement sur le Raspberry Pi ou installer les cross-compilers."
echo "Souhaitez-vous tenter la compilation ARM ? (y/n)"
read -r arm_response
if [[ "$arm_response" =~ ^[Yy]$ ]]; then
    build_for_arch "linux" "arm" "arm" "Raspberry Pi (ARM)"
else
    echo "Compilation ARM ignorée."
fi

# Pour Raspberry Pi 4 (ARM64) - optionnellement
echo "Souhaitez-vous tenter la compilation pour Raspberry Pi 4 (ARM64) ? (y/n)"
read -r response
if [[ "$response" =~ ^[Yy]$ ]]; then
    build_for_arch "linux" "arm64" "arm64" "Raspberry Pi 4 (ARM64)"
fi

# Réinitialiser les variables d'environnement
unset GOOS
unset GOARCH

echo "Compilation terminée ! Les binaires sont dans le répertoire 'bin/'."
echo "Fichiers générés :"
ls -la bin/