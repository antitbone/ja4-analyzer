package logger

import (
	"testing"
)

// TestFormatLogEntry teste la fonction de formatage des logs
func TestFormatLogEntry(t *testing.T) {
	clientIP := "192.168.1.100"
	srcPort := uint16(54321)
	dstPort := uint16(443)
	ja4Sig := "t1_1301_0000_01"

	logEntry := FormatLogEntry(clientIP, srcPort, dstPort, ja4Sig)

	// Vérifier que l'entrée de log contient les éléments requis
	if len(logEntry) == 0 {
		t.Error("L'entrée de log générée est vide")
		return
	}

	// Vérifier que l'IP client est présente
	if !contains(logEntry, clientIP) {
		t.Errorf("L'IP client %s n'est pas présente dans l'entrée de log: %s", clientIP, logEntry)
	}

	// Vérifier que les ports sont présents
	if !contains(logEntry, "54321") {
		t.Errorf("Le port source 54321 n'est pas présent dans l'entrée de log: %s", logEntry)
	}

	if !contains(logEntry, "443") {
		t.Errorf("Le port destination 443 n'est pas présent dans l'entrée de log: %s", logEntry)
	}

	// Vérifier que la signature JA4 est présente
	if !contains(logEntry, ja4Sig) {
		t.Errorf("La signature JA4 %s n'est pas présente dans l'entrée de log: %s", ja4Sig, logEntry)
	}

	// Vérifier le format général
	if !contains(logEntry, "[") || !contains(logEntry, "]") {
		t.Errorf("L'entrée de log n'a pas le format attendu avec crochets: %s", logEntry)
	}

	t.Logf("Entrée de log formatée correctement: %s", logEntry)
}

// contains vérifie si une chaîne est présente dans une autre
func contains(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}