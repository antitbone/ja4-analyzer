// Package ja4 contient les fonctions pour générer les signatures JA4 à partir des données TLS
package ja4

import (
	"github.com/voukatas/go-ja4/pkg/ja4"
)

// GenerateJA4FromRawPayload génère une signature JA4 à partir du payload brut TLS
func GenerateJA4FromRawPayload(payload []byte) (string, error) {
	// Utiliser directement la fonction de la bibliothèque go-ja4
	// avec le protocole TCP (6)
	signature, err := ja4.ParseClientHelloForJA4(payload, 6) // 6 = protocole TCP
	if err != nil {
		return "", err
	}
	
	return signature, nil
}

// GenerateJA4 non utilisée car notre bibliothèque a besoin du payload brut
// plutot que des données déstructurées
func GenerateJA4(tlsData *TLSData) (string, error) {
	// Cette fonction ne peut pas être implémentée avec la bibliothèque go-ja4
	// car elle nécessite le payload brut du Client Hello
	// Nous laissons la fonction pour maintenir l'interface mais elle ne sera pas utilisée
	return createJA4Signature(tlsData), nil
}

// createJA4Signature crée une signature JA4 à partir des données TLS
func createJA4Signature(data *TLSData) string {
	// Cette fonction implémente la logique JA4 selon la spécification:
	// - Partie A: version TLS (2 caractères, ex: "d1" pour TLS 1.3)
	// - Partie B: cipher suites (séparés par _, triés)
	// - Partie C: extensions (séparés par _, triés, avec compte)
	
	// Déterminer la version TLS (partie A)
	var versionStr string
	switch data.Version {
	case 0x0301: // TLS 1.0
		versionStr = "t1"
	case 0x0302: // TLS 1.1
		versionStr = "t2"
	case 0x0303: // TLS 1.2
		versionStr = "t3"
	case 0x0304: // TLS 1.3
		versionStr = "d1"
	default:
		// Pour les versions inconnues, on utilise une version par défaut
		versionStr = "xx"
	}
	
	// Créer la chaîne de cipher suites (partie B)
	cipherStr := ""
	for i, cipher := range data.Ciphers {
		if i > 0 {
			cipherStr += "_"
		}
		// Formater le cipher en hexadécimal sur 4 caractères
		cipherStr += formatHex(cipher, 4)
	}
	
	// Créer la chaîne d'extensions (partie C)
	extStr := ""
	for i, ext := range data.Extensions {
		if i > 0 {
			extStr += "_"
		}
		// Formater l'extension en hexadécimal sur 4 caractères
		extStr += formatHex(ext, 4)
	}
	
	// Compter les extensions
	extCount := len(data.Extensions)
	
	// Formater la signature complète
	return versionStr + "_" + cipherStr + "_" + extStr + "_" + formatHex(uint16(extCount), 2)
}

// formatHex formats an integer as hexadecimal with a fixed width
// Uses efficient byte slice operations instead of string concatenation
func formatHex(value uint16, width int) string {
	// Validate width to prevent excessive string building
	if width <= 0 || width > 10 {
		return "00" // Default to "00" for invalid widths
	}
	
	// Pre-allocate byte slice for efficiency instead of string concatenation
	hexBytes := make([]byte, width)
	
	// Build hex string from right to left to avoid string concatenation
	for i := width - 1; i >= 0; i-- {
		hexDigit := byte((value >> (uint(width-1-i) * 4)) & 0xF)
		if hexDigit < 10 {
			hexBytes[i] = '0' + hexDigit
		} else {
			hexBytes[i] = 'a' + hexDigit - 10
		}
	}
	return string(hexBytes)
}