#!/bin/bash

# Script de build pour les environnements sans cross-compilation
# Utilise les build tags pour permettre une compilation sur les architectures cibles

set -e

echo "Compilation de l'application JA3/JA4"
echo "Ce script s'attend à être exécuté sur l'architecture cible"

# Créer le répertoire de sortie s'il n'existe pas
mkdir -p bin

# Déterminer l'architecture cible
OS=$(go env GOOS)
ARCH=$(go env GOARCH)

echo "Détection de l'architecture : $OS/$ARCH"

# Nom de l'exécutable basé sur l'architecture
EXECUTABLE_NAME="ja3_${OS}_${ARCH}"
if [ "$OS" = "windows" ]; then
    EXECUTABLE_NAME="${EXECUTABLE_NAME}.exe"
fi

echo "Compilation pour $OS/$ARCH..."
CGO_ENABLED=1 go build -o "bin/${EXECUTABLE_NAME}" .

echo "Compilation terminée : bin/${EXECUTABLE_NAME}"

# Créer un lien symbolique pour le binaire principal (utile pour les déploiements)
if [ "$OS" = "linux" ]; then
    ln -sf "ja3_${OS}_${ARCH}" "bin/ja3"
    echo "Lien symbolique créé : bin/ja3 -> bin/ja3_${OS}_${ARCH}"
fi

echo "Le binaire est prêt dans le répertoire bin/"