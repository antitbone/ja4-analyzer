#!/bin/bash

# Script d'installation du service systemd pour JA4 Analyzer
# Utilisation : sudo ./install_systemd_service.sh

set -e

echo "Installation du service systemd pour JA4 Analyzer..."

JA4_DIR="/home/antitbone/code/ja3"
BINARY_NAME="ja4-linux-amd64"
BINARY_PATH="$JA4_DIR/bin/$BINARY_NAME"
SYSTEMD_SERVICE_PATH="/etc/systemd/system/ja4-analyzer.service"
CONFIG_DIR="/etc/ja4-analyzer"
DEFAULT_CONFIG_PATH="$JA4_DIR/configs/systemd_default_config.yaml"
SYSTEM_CONFIG_PATH="/etc/ja4-analyzer/config.yaml"

# Vérifier que le script est exécuté en tant que root
if [[ $EUID -ne 0 ]]; then
   echo "Ce script doit être exécuté en tant que root" 
   exit 1
fi

# Vérifier que le binaire existe
if [ ! -f "$BINARY_PATH" ]; then
    echo "Compilation du binaire..."
    cd $JA4_DIR/scripts
    ./build_amd64.sh
    cd ..
fi

echo "Copie du binaire dans /usr/local/bin..."
cp "$JA4_DIR/bin/$BINARY_NAME" /usr/local/bin/ja4-analyzer
chmod +x /usr/local/bin/ja4-analyzer

echo "Création du répertoire de configuration..."
mkdir -p "$CONFIG_DIR"

# Copier le fichier de configuration s'il n'existe pas déjà
if [ ! -f "$SYSTEM_CONFIG_PATH" ]; then
    echo "Copie du fichier de configuration par défaut..."
    cp "$DEFAULT_CONFIG_PATH" "$SYSTEM_CONFIG_PATH"
    echo "Configuration par défaut copiée. Veuillez la modifier selon vos besoins :"
    echo "  sudo nano $SYSTEM_CONFIG_PATH"
else
    echo "Fichier de configuration existant conservé : $SYSTEM_CONFIG_PATH"
fi

echo "Copie du fichier de service systemd..."
cp "$JA4_DIR/deployments/systemd/ja4-analyzer.service" "$SYSTEMD_SERVICE_PATH"

echo "Rechargement de la configuration systemd..."
systemctl daemon-reload

echo "Activation du service au démarrage..."
systemctl enable ja4-analyzer

echo " démarrage du service..."
systemctl start ja4-analyzer

echo "Vérification de l'état du service..."
systemctl status ja4-analyzer --no-pager -l

echo
echo "Installation terminée !"
echo "Le service JA4 Analyzer est maintenant configuré et en cours d'exécution."
echo
echo "Commandes utiles :"
echo "  Voir l'état : sudo systemctl status ja4-analyzer"
echo "  Redémarrer : sudo systemctl restart ja4-analyzer"
echo "  Arrêter : sudo systemctl stop ja4-analyzer"
echo "  Voir les logs : sudo journalctl -u ja4-analyzer -f"
echo
echo "Pour modifier la configuration, éditez : $SYSTEM_CONFIG_PATH"
echo "Après modification, redémarrez le service : sudo systemctl restart ja4-analyzer"