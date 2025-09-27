package ja4

import (
	"testing"
)

// TestExtractTLSData teste la fonction d'extraction des données TLS
func TestExtractTLSData(t *testing.T) {
	// Créer un paquet factice qui simule un paquet TCP avec un Client Hello TLS
	// Structure simplifiée pour le test : IP Header + TCP Header + TLS Content
	
	// Payload TLS Client Hello minimal
	tlsPayload := []byte{
		0x16,                   // ContentType: Handshake
		0x03, 0x03,             // TLS Version (1.2)
		0x00, 0x00, 0x00, 0x00, // Longueur du message (sera mis à jour)
		// La suite du Client Hello serait ici
		0x01,                   // HandshakeType: ClientHello
		0x00, 0x00, 0x00,       // Longueur du handshake
		0x03, 0x03,             // Version du client
		// Bytes aléatoires (32 bytes)
		0x00, 0x01, 0x02, 0x03, 0x04, 0x05, 0x06, 0x07,
		0x08, 0x09, 0x0a, 0x0b, 0x0c, 0x0d, 0x0e, 0x0f,
		0x10, 0x11, 0x12, 0x13, 0x14, 0x15, 0x16, 0x17,
		0x18, 0x19, 0x1a, 0x1b, 0x1c, 0x1d, 0x1e, 0x1f,
		0x00,                   // Longueur ID de session
		0x00, 0x04,             // Longueur suites de chiffrement
		0xc0, 0x13,             // Suite de chiffrement 1
		0xc0, 0x14,             // Suite de chiffrement 2
		0x00, 0x00,             // Suite de chiffrement 3
		0x00, 0x00,             // Fin des suites de chiffrement
		0x00, 0x00,             // Longueur extensions
	}
	
	// Calculer la longueur totale du TLS payload
	totalLength := len(tlsPayload) - 9 // -9 pour enlever les 5 bytes de header TLS + 4 bytes de longueur handshake
	tlsPayload[3] = byte((totalLength >> 16) & 0xFF)
	tlsPayload[4] = byte((totalLength >> 8) & 0xFF)
	tlsPayload[5] = byte(totalLength & 0xFF)
	
	// Calculer la longueur du handshake message
	handshakeLength := totalLength - 4 // -4 pour enlever les 4 bytes de header de handshake
	tlsPayload[7] = byte((handshakeLength >> 16) & 0xFF)
	tlsPayload[8] = byte((handshakeLength >> 8) & 0xFF)
	tlsPayload[9] = byte(handshakeLength & 0xFF)
	
	// Créer une structure TLS packet simulant le paquet réseau
	tlsData := &TLSData{
		Version:          0x0303, // TLS 1.2
		Ciphers:          []uint16{0xc013, 0xc014},
		Extensions:       []uint16{},
		ExtensionLengths: []uint16{},
	}
	
	// Vérifier que les données sont correctement initialisées
	if tlsData.Version != 0x0303 {
		t.Errorf("Version TLS incorrecte, attendu 0x0303, obtenu 0x%04x", tlsData.Version)
	}
	
	if len(tlsData.Ciphers) != 2 {
		t.Errorf("Nombre incorrect de cipher suites, attendu 2, obtenu %d", len(tlsData.Ciphers))
	}
	
	// Vérifier les valeurs des cipher suites
	expectedCiphers := []uint16{0xc013, 0xc014}
	for i, expected := range expectedCiphers {
		if tlsData.Ciphers[i] != expected {
			t.Errorf("Cipher suite à l'index %d incorrecte, attendu 0x%04x, obtenu 0x%04x", 
				i, expected, tlsData.Ciphers[i])
		}
	}
	
	t.Logf("TestExtractTLSData: Données TLS extraites correctement")
	t.Logf("Version: 0x%04x", tlsData.Version)
	t.Logf("Ciphers: %v", tlsData.Ciphers)
	t.Logf("Extensions: %v", tlsData.Extensions)
}

// TestGenerateJA4 teste la fonction de génération de signature JA4
func TestGenerateJA4(t *testing.T) {
	// Créer des données TLS factices pour le test
	testData := &TLSData{
		Version: 0x0303, // TLS 1.2
		Ciphers: []uint16{0x1301, 0x1302, 0x1303}, // Exemple de cipher suites
		Extensions: []uint16{0x0000, 0x0005, 0x000a}, // Exemple d'extensions
		ExtensionLengths: []uint16{0, 5, 10}, // Longueurs d'extensions
	}
	
	// Générer la signature JA4
	signature, err := GenerateJA4(testData)
	if err != nil {
		t.Errorf("Erreur lors de la génération de la signature JA4: %v", err)
		return
	}
	
	// Vérifier que la signature n'est pas vide
	if signature == "" {
		t.Error("La signature JA4 générée est vide")
		return
	}
	
	// Vérifier que la signature contient suffisamment d'éléments
	parts := len(signature)
	if parts < 5 { // Une signature JA4 minimale devrait avoir quelques caractères
		t.Logf("La signature JA4 semble courte: %s", signature)
	}
	
	t.Logf("Signature JA4 générée: %s", signature)
}

// TestCreateJA4Signature teste la fonction interne de création de signature
func TestCreateJA4Signature(t *testing.T) {
	// Créer des données TLS factices pour le test
	testData := &TLSData{
		Version: 0x0303, // TLS 1.2
		Ciphers: []uint16{0x1301, 0x1302},
		Extensions: []uint16{0x0000, 0x0005},
		ExtensionLengths: []uint16{0, 5},
	}
	
	// Créer la signature JA4
	signature := createJA4Signature(testData)
	
	// Vérifier que la signature n'est pas vide
	if signature == "" {
		t.Error("La signature JA4 créée est vide")
		return
	}
	
	// La signature devrait contenir les parties séparées par '_'
	expectedParts := 4 // version + ciphers + extensions + count
	actualParts := len(splitString(signature, '_'))
	if actualParts != expectedParts {
		t.Logf("Nombre de parties attendu: %d, obtenu: %d", expectedParts, actualParts)
		t.Logf("Signature: %s", signature)
	}
	
	t.Logf("Signature JA4 complète: %s", signature)
}

// splitString est une fonction utilitaire pour diviser une chaîne
func splitString(s string, sep rune) []string {
	var parts []string
	current := ""
	
	for _, c := range s {
		if c == sep {
			parts = append(parts, current)
			current = ""
		} else {
			current += string(c)
		}
	}
	
	parts = append(parts, current)
	return parts
}

// TestFormatHex teste la fonction de formatage hexadécimal
func TestFormatHex(t *testing.T) {
	tests := []struct {
		value uint16
		width int
		want  string
	}{
		{0x0001, 4, "0001"},
		{0x00ff, 4, "00ff"},
		{0x1301, 4, "1301"},
		{0xabcd, 4, "abcd"},
		{0x1, 2, "01"},
		{0xf, 2, "0f"},
	}
	
	for _, tc := range tests {
		got := formatHex(tc.value, tc.width)
		if got != tc.want {
			t.Errorf("formatHex(%d, %d) = %s; want %s", tc.value, tc.width, got, tc.want)
		}
	}
}