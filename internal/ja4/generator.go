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