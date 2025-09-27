// Package logger contient les fonctions pour formater les logs dans le format requis
package logger

import (
	"fmt"
	"time"
)

// FormatLogEntry formate une entrée de log dans le format:
// [TIMESTAMP] IP_CLIENT:SRC_PORT -> DST_PORT [JA4_SIGNATURE]
func FormatLogEntry(clientIP string, srcPort, dstPort uint16, ja4Sig string) string {
	// Créer le timestamp au format ISO 8601
	timestamp := time.Now().Format(time.RFC3339)
	
	// Formater l'entrée de log
	logEntry := fmt.Sprintf("[%s] %s:%d -> %d [%s]", 
		timestamp, 
		clientIP, 
		srcPort, 
		dstPort, 
		ja4Sig)
	
	return logEntry
}