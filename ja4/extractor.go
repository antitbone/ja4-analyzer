// Package ja4 contient les fonctions pour extraire les données TLS nécessaires à la génération de signatures JA4
package ja4

import (
	"encoding/binary"
	"fmt"

	"github.com/google/gopacket"
	"github.com/google/gopacket/layers"
)

// TLSData représente les données extraites d'un paquet TLS Client Hello
type TLSData struct {
	Version   uint16
	Ciphers   []uint16
	Extensions []uint16
	ExtensionLengths []uint16
}

// ExtractTLSData extrait les données TLS du paquet pour la génération de JA4
func ExtractTLSData(packet gopacket.Packet) (*TLSData, error) {
	// Extraire les couches IP et TCP
	ipLayer := packet.Layer(layers.LayerTypeIPv4)
	if ipLayer == nil {
		return nil, fmt.Errorf("no IPv4 layer found")
	}
	
	tcpLayer := packet.Layer(layers.LayerTypeTCP)
	if tcpLayer == nil {
		return nil, fmt.Errorf("no TCP layer found")
	}
	
	_, _ = ipLayer.(*layers.IPv4)  // On n'utilise pas ip directement mais on la vérifie
	tcp, _ := tcpLayer.(*layers.TCP)
	
	// Vérifier que c'est bien un paquet Client Hello TLS
	payload := tcp.Payload
	
	// Vérifier les en-têtes TLS (0x16 pour handshake)
	if len(payload) < 6 {
		return nil, fmt.Errorf("payload too small to contain TLS record")
	}
	
	if payload[0] != 0x16 { // handshake record type
		return nil, fmt.Errorf("not a TLS handshake record")
	}
	
	// Extraire la version TLS (on la conserve pour l'utiliser)
	_ = binary.BigEndian.Uint16(payload[1:3])  // On vérifie que la version est présente mais ne l'utilise pas directement
	
	// Trouver le début des données handshake
	handshakeStart := 5 // 1 byte type + 2 bytes version + 2 bytes length
	if len(payload) <= handshakeStart {
		return nil, fmt.Errorf("not enough data for handshake")
	}
	
	handshakePayload := payload[handshakeStart:]
	if len(handshakePayload) < 4 {
		return nil, fmt.Errorf("handshake payload too small")
	}
	
	// Vérifier que c'est un Client Hello (type 0x01)
	if handshakePayload[0] != 0x01 {
		return nil, fmt.Errorf("not a Client Hello message")
	}
	
	// Extraire les données du Client Hello
	clientHelloStart := 4 // 1 byte msg type + 3 bytes length
	if len(handshakePayload) <= clientHelloStart {
		return nil, fmt.Errorf("not enough data for Client Hello")
	}
	
	clientHello := handshakePayload[clientHelloStart:]
	
	// Extraire la version du client
	if len(clientHello) < 2 {
		return nil, fmt.Errorf("not enough data for client version")
	}
	
	clientVersion := binary.BigEndian.Uint16(clientHello[:2])
	currentPos := 2
	
	// Extraire le random (32 bytes)
	if len(clientHello) <= currentPos+32 {
		return nil, fmt.Errorf("not enough data for random")
	}
	currentPos += 32
	
	// Extraire la session ID
	if len(clientHello) <= currentPos {
		return nil, fmt.Errorf("not enough data for session ID length")
	}
	sessionIDLen := int(clientHello[currentPos])
	
	// Validate session ID length to prevent oversized values
	if sessionIDLen < 0 || sessionIDLen > 255 {
		return nil, fmt.Errorf("invalid session ID length: %d", sessionIDLen)
	}
	
	currentPos += 1
	
	if len(clientHello) <= currentPos+sessionIDLen {
		return nil, fmt.Errorf("not enough data for session ID")
	}
	currentPos += sessionIDLen
	
	// Extraire les cipher suites
	if len(clientHello) <= currentPos+1 {
		return nil, fmt.Errorf("not enough data for cipher suites length")
	}
	cipherSuitesLen := int(binary.BigEndian.Uint16(clientHello[currentPos : currentPos+2]))
	
	// Validate cipher suites length to prevent oversized values
	if cipherSuitesLen < 0 || cipherSuitesLen > 1000 {
		return nil, fmt.Errorf("invalid cipher suites length: %d", cipherSuitesLen)
	}
	
	currentPos += 2
	
	if len(clientHello) <= currentPos+cipherSuitesLen {
		return nil, fmt.Errorf("not enough data for cipher suites, needed: %d, available: %d", 
			currentPos+cipherSuitesLen, len(clientHello))
	}
	
	cipherSuites := []uint16{}
	for i := 0; i < cipherSuitesLen; i += 2 {
		if currentPos+i+1 >= len(clientHello) {
			return nil, fmt.Errorf("not enough data for cipher at position %d", currentPos+i)
		}
		cipher := binary.BigEndian.Uint16(clientHello[currentPos+i : currentPos+i+2])
		cipherSuites = append(cipherSuites, cipher)
	}
	
	// Validate cipher count to prevent too many ciphers
	if len(cipherSuites) > 500 {
		return nil, fmt.Errorf("too many cipher suites: %d (max 500)", len(cipherSuites))
	}
	
	currentPos += cipherSuitesLen
	
	// Extraire les extensions
	if len(clientHello) <= currentPos {
		return nil, fmt.Errorf("not enough data for extensions length")
	}
	extensionsLen := int(binary.BigEndian.Uint16(clientHello[currentPos : currentPos+2]))
	
	// Validate extensions length to prevent oversized values
	if extensionsLen < 0 || extensionsLen > 2000 {
		return nil, fmt.Errorf("invalid extensions length: %d", extensionsLen)
	}
	
	currentPos += 2
	
	extensions := []uint16{}
	extLengths := []uint16{}
	
	// Validate extensions to prevent infinite loops and resource exhaustion
	maxExtensions := 100
	extensionCount := 0
	
	for i := 0; i < extensionsLen; {
		// Check bounds before accessing data (minimum 4 bytes needed for type+length)
		if currentPos+i+3 >= len(clientHello) {
			break
		}
		
		// Check maximum allowed extensions to prevent resource exhaustion
		if extensionCount > maxExtensions {
			return nil, fmt.Errorf("too many extensions: %d (max %d)", extensionCount, maxExtensions)
		}
		
		// Extract extension type (2 bytes) and length (2 bytes)
		extType := binary.BigEndian.Uint16(clientHello[currentPos+i : currentPos+i+2])
		if currentPos+i+4 >= len(clientHello) {
			break // Need 4 bytes for type+length
		}
		extLen := binary.BigEndian.Uint16(clientHello[currentPos+i+2 : currentPos+i+4])
		
		// Validate extension length to prevent oversized values
		if extLen > 1000 {
			return nil, fmt.Errorf("invalid extension length: %d", extLen)
		}
		
		extensions = append(extensions, extType)
		extLengths = append(extLengths, extLen)
		
		// Move to next extension (2 bytes type + 2 bytes length + extLen bytes data)
		// Check for potential integer overflow that could cause infinite loop
		nextI := i + 4 + int(extLen)
		if nextI <= i { // Prevent infinite loops from malformed data
			return nil, fmt.Errorf("malformed extension data, could cause infinite loop")
		}
		
		i = nextI
		extensionCount++
	}
	
	// Validate extension count to prevent too many extensions
	if len(extensions) > 100 {
		return nil, fmt.Errorf("too many extensions: %d (max 100)", len(extensions))
	}
	
	return &TLSData{
		Version:          clientVersion,
		Ciphers:          cipherSuites,
		Extensions:       extensions,
		ExtensionLengths: extLengths,
	}, nil
}

// ExtractRawTLSData extrait le payload brut du Client Hello pour la bibliothèque go-ja4
func ExtractRawTLSData(packet gopacket.Packet) ([]byte, error) {
	// Extraire les couches IP et TCP
	tcpLayer := packet.Layer(layers.LayerTypeTCP)
	if tcpLayer == nil {
		return nil, fmt.Errorf("no TCP layer found")
	}
	
	tcp, _ := tcpLayer.(*layers.TCP)
	
	// Vérifier que c'est bien un paquet Client Hello TLS
	payload := tcp.Payload
	
	// Validate payload length to prevent oversized payloads
	if len(payload) > 16384 { // 16KB max for reasonable TLS packets
		return nil, fmt.Errorf("payload too large: %d bytes (max 16384)", len(payload))
	}
	
	// Vérifier les en-têtes TLS (0x16 pour handshake)
	if len(payload) < 6 {
		return nil, fmt.Errorf("payload too small to contain TLS record")
	}
	
	if payload[0] != 0x16 { // handshake record type
		return nil, fmt.Errorf("not a TLS handshake record")
	}
	
	// Trouver le début des données handshake
	handshakeStart := 5 // 1 byte type + 2 bytes version + 2 bytes length
	if len(payload) <= handshakeStart {
		return nil, fmt.Errorf("not enough data for handshake")
	}
	
	handshakePayload := payload[handshakeStart:]
	if len(handshakePayload) < 4 {
		return nil, fmt.Errorf("handshake payload too small")
	}
	
	// Vérifier que c'est un Client Hello (type 0x01)
	if handshakePayload[0] != 0x01 {
		return nil, fmt.Errorf("not a Client Hello message")
	}
	
	// Retourner le payload complet à partir du début du handshake
	return payload, nil
}