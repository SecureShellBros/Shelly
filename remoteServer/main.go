package main

import (
	"io"
	"log"
	"net/http"

	"http-ssh.rfc/receiver"
	//    "os"
)

func auth(username, password string) bool {
	if username != "travisscott" {
		return false
	}
	if password != "fein@123" {
		return false
	}
	return true
}

func getPublicIP() string {
	resp, err := http.Get("https://api.ipify.org")
	if err != nil {
		log.Println("Could not get public IP from ipify:", err)
		resp, err = http.Get("https://ifconfig.me/ip")
		if err != nil {
			log.Fatalf("Fatal: Could not get public IP from any service: %v", err)
		}
	}
	defer resp.Body.Close()

	ip, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Fatalf("Fatal: Could not read response body: %v", err)
	}

	return string(ip)
}

func main() {
	http.HandleFunc("/data", receiver.TerminalWS)
	publicIP := getPublicIP()
	port := "8080"
	log.Printf("Server running on public IP: %s:%s", publicIP, port)

	if err := http.ListenAndServe(":"+port, nil); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}
