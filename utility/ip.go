package utility

import (
	"fmt"
	"io"
	"io/ioutil"
	"net"
	"net/http"
	"strings"
)

func DetectLocalIP() string {
	interfaces, err := net.Interfaces()
	if err != nil {
		fmt.Println("Error:", err)
		return ""
	}
	for _, iface := range interfaces {
		if iface.Flags&net.FlagLoopback == 0 {
			addrs, err := iface.Addrs()
			if err != nil {
				fmt.Println("Error:", err)
				continue
			}

			for _, addr := range addrs {
				ip, _, err := net.ParseCIDR(addr.String())
				if err != nil {
					fmt.Println("Error:", err)
					continue
				}

				if ip.To4() != nil {
					fmt.Printf("Detect IPv4 Address: %s\n", ip)
					return ip.String()
				}
			}
		}
	}
	return ""
}

var publicIP = ""

func GetPublicIP() string {
	if len(publicIP) > 0 {
		return publicIP
	}
	url := "https://api.ipify.org" // or "https://api.ipify.org?format=text"
	resp, err := http.Get(url)
	if err != nil {
		fmt.Printf("GetPublicIP Error:%s", err.Error())
		return ""
	}
	defer func(Body io.ReadCloser) {
		err := Body.Close()
		if err != nil {
			fmt.Printf("GetPublicIP Error:%s", err.Error())
		}
	}(resp.Body)
	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		fmt.Printf("GetPublicIP Error:%s", err.Error())
		return ""
	}
	publicIP = string(body)
	return publicIP
}

func ExtractFirstIPAddresses(text string) string {
	text = strings.TrimSpace(text)
	if i := strings.IndexByte(text, '_'); i >= 0 {
		text = text[:i]
	}
	if net.ParseIP(text) == nil {
		return ""
	}
	return text
}

func IsPublicIP(ipStr string) bool {
	if len(ipStr) == 0 {
		return false
	}

	ip := net.ParseIP(ipStr)
	if ip == nil {
		return false
	}

	// Handle IPv4
	if ip4 := ip.To4(); ip4 != nil {
		// Check private IP ranges
		// 10.0.0.0/8
		if ip4[0] == 10 {
			return false
		}
		// 172.16.0.0/12
		if ip4[0] == 172 && ip4[1] >= 16 && ip4[1] <= 31 {
			return false
		}
		// 192.168.0.0/16
		if ip4[0] == 192 && ip4[1] == 168 {
			return false
		}
		// 127.0.0.0/8 (loopback)
		if ip4[0] == 127 {
			return false
		}
		// 169.254.0.0/16 (link-local)
		if ip4[0] == 169 && ip4[1] == 254 {
			return false
		}
		// All other IPv4 addresses are considered public
		return true
	}

	// Handle IPv6
	if ip6 := ip.To16(); ip6 != nil {
		// ::1/128 (loopback)
		if ip.IsLoopback() {
			return false
		}
		// fc00::/7 (unique local address)
		if ip6[0] == 0xfc || ip6[0] == 0xfd {
			return false
		}
		// fe80::/10 (link-local)
		if ip6[0] == 0xfe && (ip6[1]&0xc0) == 0x80 {
			return false
		}
		// All other IPv6 addresses are considered public
		return true
	}

	return false
}
