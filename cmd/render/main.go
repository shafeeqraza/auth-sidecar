package main

import (
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"pmf-auth-sidecar/internal/bootstrap"
	"time"
)

func main() {
	if len(os.Args) == 2 && os.Args[1] == "health" {
		client := http.Client{Timeout: 3 * time.Second, Transport: &http.Transport{DialContext: (&net.Dialer{Timeout: time.Second}).DialContext}}
		resp, err := client.Get("http://127.0.0.1:8001/health/live")
		if err != nil || resp.StatusCode != 200 {
			os.Exit(1)
		}
		resp.Body.Close()
		return
	}
	if err := bootstrap.Serve(); err != nil {
		log.Fatal(fmt.Errorf("sidecar startup: %w", err))
	}
}
