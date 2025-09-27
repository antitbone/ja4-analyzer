#!/bin/bash

# Script d'installation du service systemd pour JA3/JA4
# Utilisation : sudo ./install_systemd_service.sh

set -e

echo "Installation du service systemd pour JA3/JA4..."

JA3_DIR="/home/antitbone/code/ja3"
BINARY_NAME="ja3_linux_amd64"
BINARY_PATH="$JA3_DIR/bin/$BINARY_NAME"
SYSTEMD_SERVICE_PATH="/etc/systemd/system/ja3.service"
CONFIG_DIR="/etc/ja3"
DEFAULT_CONFIG_PATH="$JA3_DIR/config/systemd_default_config.yaml"
SYSTEM_CONFIG_PATH="/etc/ja3/config.yaml"

# Vérifier que le script est exécuté en tant que root
if [[ $EUID -ne 0 ]]; then
   echo "Ce script doit être exécuté en tant que root" 
   exit 1
fi

# Vérifier que le binaire existe
if [ ! -f "$BINARY_PATH" ]; then
    echo "Compilation du binaire..."
    cd $JA3_DIR
    ./build_amd64.sh
fi

echo "Copie du binaire dans /usr/local/bin..."
cp "$BINARY_PATH" /usr/local/bin/ja3
chmod +x /usr/local/bin/ja3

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
cp "$JA3_DIR/ja3.service" "$SYSTEMD_SERVICE_PATH"

echo "Rechargement de la configuration systemd..."
systemctl daemon-reload

echo "Activation du service au démarrage..."
systemctl enable ja3

echo " démarrage du service..."
systemctl start ja3

echo "Vérification de l'état du service..."
systemctl status ja3 --no-pager -l

echo
echo "Installation terminée !"
echo "Le service JA3/JA4 est maintenant configuré et en cours d'exécution."
echo
echo "Commandes utiles :"
echo "  Voir l'état : sudo systemctl status ja3"
echo "  Redémarrer : sudo systemctl restart ja3"
echo "  Arrêter : sudo systemctl stop ja3"
echo "  Voir les logs : sudo journalctl -u ja3 -f"
echo
echo "Pour modifier la configuration, éditez : $SYSTEM_CONFIG_PATH"
echo "Après modification, redémarrez le service : sudo systemctl restart ja3"