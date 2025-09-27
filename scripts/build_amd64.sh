#!/bin/bash

# Script de build simplifié pour l'application JA4 Analyzer
# Ce script compile l'application uniquement pour AMD64/Linux

set -e  # Arrêter en cas d'erreur

echo "Compilation de l'application JA4 Analyzer pour AMD64/Linux..."
echo "Ce script ne nécessite pas d'outils de cross-compilation."

# Créer le répertoire de sortie s'il n'existe pas
mkdir -p bin

# Définir les variables d'environnement pour la compilation
export GOOS=linux
export GOARCH=amd64
export CGO_ENABLED=1  # Nécessaire pour la bibliothèque pcap

# Compiler pour AMD64
echo "Compilation pour Linux AMD64 ($GOOS/$GOARCH)..."
go build -o "bin/ja4-linux-amd64" ./cmd/ja4-analyzer/

echo "Compilation terminée: bin/ja4-linux-amd64"

# Réinitialiser les variables d'environnement
unset GOOS
unset GOARCH
unset CGO_ENABLED

echo "Compilation AMD64 terminée ! Le binaire est dans le répertoire 'bin/'."