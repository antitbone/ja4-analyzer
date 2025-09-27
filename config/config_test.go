package config

import (
	"os"
	"testing"
)

// TestLoadFromFile teste le chargement de la configuration à partir d'un fichier
func TestLoadFromFile(t *testing.T) {
	// Créer un fichier de configuration temporaire pour le test dans le répertoire courant
	tempConfig := `capture:
  interface: "eth0"
  port: 443
  bpf_filter: "tcp port 443"
output:
  format: "ncsa"
processing:
  max_concurrent: 100
advanced:
  buffer_size: 1600
`
	
	// Create temp file in current directory to pass path validation
	tempFile, err := os.CreateTemp(".", "config_test_*.yaml")
	if err != nil {
		t.Fatalf("Erreur lors de la création du fichier temporaire: %v", err)
	}
	defer os.Remove(tempFile.Name())
	
	_, err = tempFile.WriteString(tempConfig)
	if err != nil {
		t.Fatalf("Erreur lors de l'écriture dans le fichier temporaire: %v", err)
	}
	tempFile.Close()
	
	// Charger la configuration
	config, err := LoadFromFile(tempFile.Name())
	if err != nil {
		t.Fatalf("Erreur lors du chargement de la configuration: %v", err)
	}
	
	// Vérifier les valeurs
	if config.Capture.Interface != "eth0" {
		t.Errorf("Interface incorrecte, attendue 'eth0', obtenue '%s'", config.Capture.Interface)
	}
	
	if config.Capture.Port != 443 {
		t.Errorf("Port incorrect, attendu 443, obtenu %d", config.Capture.Port)
	}
	
	if config.Capture.BPFFilter != "tcp port 443" {
		t.Errorf("Filtre BPF incorrect, attendu 'tcp port 443', obtenu '%s'", config.Capture.BPFFilter)
	}
	
	if config.Output.Format != "ncsa" {
		t.Errorf("Format de sortie incorrect, attendu 'ncsa', obtenu '%s'", config.Output.Format)
	}
}

// TestNewDefaultConfig teste la création d'une configuration par défaut
func TestNewDefaultConfig(t *testing.T) {
	// Créer une configuration par défaut
	config := NewDefaultConfig()
	
	// Vérifier que les valeurs par défaut sont correctes
	if config.Capture.Interface == "" {
		t.Error("L'interface devrait avoir une valeur par défaut")
	}
	
	if config.Capture.Port == 0 {
		t.Error("Le port devrait avoir une valeur par défaut")
	}
	
	// Note: BPFFilter peut être vide par défaut, ce qui est normal
	// Il sera généré en fonction du port
	
	// Vérifier d'autres valeurs par défaut
	if config.Capture.Interface != "any" {
		t.Errorf("Interface par défaut incorrecte, attendue 'any', obtenue '%s'", config.Capture.Interface)
	}
	
	if config.Capture.Port != 443 {
		t.Errorf("Port par défaut incorrect, attendu 443, obtenu %d", config.Capture.Port)
	}
	
	if !config.Processing.JA4Enabled {
		t.Error("JA4 devrait être activé par défaut")
	}
	
	if !config.Processing.LogErrors {
		t.Error("La journalisation des erreurs devrait être activée par défaut")
	}
}

// TestLoadConfigNonExistent teste le chargement d'un fichier qui n'existe pas
func TestLoadConfigNonExistent(t *testing.T) {
	_, err := LoadFromFile("fichier_inexistant.yaml")
	if err == nil {
		t.Error("Devrait retourner une erreur pour un fichier inexistant")
	}
}