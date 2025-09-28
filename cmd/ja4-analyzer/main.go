//go:build !no_pcap

package main

import (
	"flag"
	"fmt"
	"log"
	"net"
	"os"
	"strings"

	"github.com/google/gopacket"
	"github.com/google/gopacket/layers"
	"github.com/google/gopacket/pcap"

	"ja4-analyzer/internal/config"
	"ja4-analyzer/internal/ja4"
	"ja4-analyzer/internal/logger"
)

var (
	configFile = flag.String("config", "config.yaml", "Fichier de configuration YAML")
	debug      = flag.Bool("debug", false, "Activer le mode debug pour afficher les paquets capturés")
)

func main() {
	flag.Parse()

	// Charger la configuration
	cfg, err := config.LoadFromFile(*configFile)
	if err != nil {
		// Si le fichier de config n'existe pas, utiliser la config par défaut
		if os.IsNotExist(err) {
			log.Printf("Fichier de configuration %s non trouvé, utilisation de la configuration par défaut", *configFile)
			cfg = config.NewDefaultConfig()
		} else {
			log.Fatal("Erreur lors du chargement de la configuration: ", err)
		}
	}

	// Définir le filtre BPF pour capturer les paquets TLS Client Hello sur le port configuré
	var bpfFilter string
	if cfg.Capture.BPFFilter != "" {
		bpfFilter = cfg.Capture.BPFFilter
	} else {
		// Utiliser le filtre par défaut basé sur le port configuré
		bpfFilter = fmt.Sprintf("tcp port %d and (tcp[((tcp[12] & 0xf0) >> 2)] = 0x16) and (tcp[((tcp[12] & 0xf0) >> 2)+5] = 0x01)", cfg.Capture.Port)
	}

	// Initialiser la capture sur l'interface spécifiée
	var handle *pcap.Handle

	// Si l'interface est "any", utiliser "any" dans pcap.OpenLive
	if strings.ToLower(cfg.Capture.Interface) == "any" {
		handle, err = pcap.OpenLive("any", int32(cfg.Advanced.BufferSize), true, pcap.BlockForever)
		if err != nil {
			log.Fatal("Erreur lors de l'ouverture de l'interface any: ", err)
		}
	} else {
		handle, err = pcap.OpenLive(cfg.Capture.Interface, int32(cfg.Advanced.BufferSize), true, pcap.BlockForever)
		if err != nil {
			log.Fatal("Erreur lors de l'ouverture de l'interface: ", err)
		}
	}
	defer handle.Close()

	// Appliquer le filtre BPF
	if err := handle.SetBPFFilter(bpfFilter); err != nil {
		log.Fatal("Erreur lors de l'application du filtre BPF: ", err)
	}

	fmt.Printf("Capture des paquets TLS Client Hello sur le port %d\n", cfg.Capture.Port)
	fmt.Printf("Filtre BPF: %s\n", bpfFilter)
	fmt.Printf("Interface: %s\n", cfg.Capture.Interface)
	fmt.Println("Appuyez sur Ctrl+C pour arrêter...")

	// Créer un paquet source pour lire les paquets
	packetSource := gopacket.NewPacketSource(handle, handle.LinkType())

	// Boucle principale de traitement des paquets
	for packet := range packetSource.Packets() {
		// Extraire les couches IP et TCP
		ipLayer := packet.Layer(layers.LayerTypeIPv4)
		if ipLayer == nil {
			continue
		}

		tcpLayer := packet.Layer(layers.LayerTypeTCP)
		if tcpLayer == nil {
			continue
		}

		ip, _ := ipLayer.(*layers.IPv4)
		tcp, _ := tcpLayer.(*layers.TCP)

		if *debug {
			fmt.Printf("Paquet capturé: %s:%d -> %s:%d | Taille: %d octets | Flags TCP: %s\n",
				ip.SrcIP.String(), tcp.SrcPort,
				ip.DstIP.String(), tcp.DstPort,
				len(packet.Data()),
				getTCPFlags(tcp))
		}

		// Capturer uniquement le trafic entrant (destiné à l'interface locale)
		// Vérifier si la destination du paquet est une adresse locale
		if !isLocalAddress(ip.DstIP.String(), cfg.Capture.Interface) {
			// Ce n'est pas un paquet entrant vers cette interface, le passer
			continue
		}

		// Vérifier que le paquet est un Client Hello TLS destiné au port configuré
		if tcp.DstPort == layers.TCPPort(cfg.Capture.Port) {
			// C'est un trafic entrant : client externe -> serveur local
			clientIP := ip.SrcIP.String()
			srcPort := uint16(tcp.SrcPort)
			dstPort := uint16(tcp.DstPort)

			// Extraire le payload brut TLS du paquet pour la bibliothèque go-ja4
			rawPayload, err := ja4.ExtractRawTLSData(packet)
			if err != nil {
				// Ce n'est probablement pas un paquet Client Hello valide, passer au suivant
				continue
			}

			// Générer la signature JA4 en utilisant la bibliothèque go-ja4
			ja4Signature, err := ja4.GenerateJA4FromRawPayload(rawPayload)
			if err != nil {
				if cfg.Processing.LogErrors {
					log.Printf("Erreur lors de la génération de la signature JA4: %v", err)
				}
				continue
			}

			// Formater et afficher le log
			logEntry := logger.FormatLogEntry(clientIP, srcPort, dstPort, ja4Signature)
			fmt.Println(logEntry)
		}
		// Ne pas traiter les autres paquets (le trafic sortant)
	}
}

// getTCPFlags converts TCP flags to a readable string representation
func getTCPFlags(tcp *layers.TCP) string {
	var flags []string
	if tcp.FIN {
		flags = append(flags, "FIN")
	}
	if tcp.SYN {
		flags = append(flags, "SYN")
	}
	if tcp.RST {
		flags = append(flags, "RST")
	}
	if tcp.PSH {
		flags = append(flags, "PSH")
	}
	if tcp.ACK {
		flags = append(flags, "ACK")
	}
	if tcp.URG {
		flags = append(flags, "URG")
	}
	if tcp.ECE {
		flags = append(flags, "ECE")
	}
	if tcp.CWR {
		flags = append(flags, "CWR")
	}
	if tcp.NS {
		flags = append(flags, "NS")
	}

	if len(flags) == 0 {
		return "NONE"
	}
	return strings.Join(flags, "|")
}

// isLocalAddress vérifie si une adresse IP est locale à l'interface spécifiée
func isLocalAddress(ipAddr, interfaceName string) bool {
	// Convertir l'adresse IP en objet net.IP
	ip := net.ParseIP(ipAddr)
	if ip == nil {
		return false
	}

	// Vérifier si c'est une adresse de bouclage
	if ip.IsLoopback() {
		return true
	}

	// Si l'interface est "any", on ne peut pas déterminer avec certitude
	// si l'adresse est locale, donc on accepte toutes les adresses
	if interfaceName == "any" {
		// Pour une vraie détection de trafic entrant avec "any",
		// on devrait vérifier si l'IP de destination est une IP locale
		addrs, err := net.InterfaceAddrs()
		if err != nil {
			// Si on ne peut pas obtenir les adresses, on suppose que c'est local
			return true
		}

		for _, addr := range addrs {
			if ipnet, ok := addr.(*net.IPNet); ok {
				if ipnet.Contains(ip) {
					return true
				}
			}
		}
		return false
	} else {
		// Vérifier si l'IP cible est configurée sur l'interface spécifiée
		iface, err := net.InterfaceByName(interfaceName)
		if err != nil {
			// Si l'interface n'existe pas, on ne peut pas déterminer
			// donc on accepte le paquet
			return true
		}

		addrs, err := iface.Addrs()
		if err != nil {
			// Si on ne peut pas obtenir les adresses de l'interface,
			// on accepte le paquet
			return true
		}

		for _, addr := range addrs {
			if ipnet, ok := addr.(*net.IPNet); ok {
				if ipnet.Contains(ip) {
					return true
				}
			}
		}
	}

	return false
}
