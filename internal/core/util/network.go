package util

import (
	"fmt"
	"os/exec"
	"strings"
)

// detectLANIP intenta detectar la IP de la LAN local
// Esta función es un fallback simple - la IP real debe ser configurada vía HOST_IP
func detectLANIP() string {
	// Método simple: usar hostname para obtener la IP local
	if output, err := exec.Command("hostname", "-I").Output(); err == nil {
		ips := strings.Fields(strings.TrimSpace(string(output)))
		for _, ip := range ips {
			// Retornar la primera IP que no sea localhost
			if ip != "127.0.0.1" && !strings.HasPrefix(ip, "172.") {
				return ip
			}
		}
	}
	return ""
}

// DetectNetworkInfo obtiene información de red para mostrar en logs
func DetectNetworkInfo(port string, externalPort string, hostIP string) (containerIP, detectedHostIP, localURL, networkURL, healthURL string) {
	// Detect container IP
	containerIP = "unknown"
	if output, err := exec.Command("sh", "-c", "ip route get 8.8.8.8 2>/dev/null | awk '/src/ {print $7}' | head -1 || hostname -i | awk '{print $1}'").Output(); err == nil {
		containerIP = strings.TrimSpace(string(output))
	}

	// Use provided host IP or try to detect LAN IP
	detectedHostIP = hostIP
	if detectedHostIP == "" {
		if lanIP := detectLANIP(); lanIP != "" {
			detectedHostIP = lanIP
		} else {
			detectedHostIP = "localhost"
		}
	}

	// Use provided external port or default
	if externalPort == "" {
		externalPort = "8002"
	}

	localURL = fmt.Sprintf("http://localhost:%s", externalPort)
	networkURL = fmt.Sprintf("http://%s:%s", detectedHostIP, externalPort)
	healthURL = fmt.Sprintf("http://%s:%s/health", detectedHostIP, externalPort)

	return containerIP, detectedHostIP, localURL, networkURL, healthURL
}
