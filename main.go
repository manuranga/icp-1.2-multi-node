package main

import (
	"bytes"
	"crypto/rand"
	"crypto/rsa"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"io"
	"log"
	"math/big"
	"net"
	"net/http"
	"os"
	"sync"
	"time"
)

var (
	icpHeadless = env("ICP_HEADLESS", "icp-headless")
	icpPort     = env("ICP_PORT", "9743")
	icpPath     = env("ICP_PATH", "/dashboard/api/heartbeat")
	listenAddr  = env("LISTEN_ADDR", ":8443")
	client      = &http.Client{
		Timeout:   4 * time.Second,
		Transport: &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}},
	}
)

func main() {
	http.HandleFunc(icpPath, fanout)
	http.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("ok")) })
	log.Printf("listening on %s; ICP targets: %s:%s", listenAddr, icpHeadless, icpPort)
	log.Fatal((&http.Server{Addr: listenAddr, TLSConfig: &tls.Config{Certificates: []tls.Certificate{serverCertificate()}}}).ListenAndServeTLS("", ""))
}

func fanout(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	defer r.Body.Close()
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "cannot read request", http.StatusBadRequest)
		return
	}
	targets, err := net.LookupHost(icpHeadless)
	if err != nil || len(targets) == 0 {
		log.Printf("cannot resolve ICP replicas at %s: %v", icpHeadless, err)
		http.Error(w, `{"status":"fail"}`, http.StatusServiceUnavailable)
		return
	}

	var wg sync.WaitGroup
	var mu sync.Mutex
	accepted := false
	for _, ip := range targets {
		wg.Add(1)
		go func(ip string) {
			defer wg.Done()
			if deliver(ip, r.Header, body) {
				mu.Lock()
				accepted = true
				mu.Unlock()
			}
		}(ip)
	}
	wg.Wait()
	if !accepted {
		http.Error(w, `{"status":"fail"}`, http.StatusBadGateway)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write([]byte(`{"status":"success"}`))
}

func deliver(ip string, headers http.Header, body []byte) bool {
	req, err := http.NewRequest(http.MethodPost, "https://"+net.JoinHostPort(ip, icpPort)+icpPath, bytes.NewReader(body))
	if err != nil {
		log.Printf("cannot create request for %s: %v", ip, err)
		return false
	}
	req.Header = headers.Clone()
	resp, err := client.Do(req)
	if err != nil {
		log.Printf("delivery to %s failed: %v", ip, err)
		return false
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, resp.Body)
	log.Printf("delivery to %s returned %d", ip, resp.StatusCode)
	return resp.StatusCode >= http.StatusOK && resp.StatusCode < http.StatusMultipleChoices
}

func serverCertificate() tls.Certificate {
	certFile, keyFile := os.Getenv("TLS_CERT_FILE"), os.Getenv("TLS_KEY_FILE")
	if certFile != "" || keyFile != "" {
		certificate, err := tls.LoadX509KeyPair(certFile, keyFile)
		if err != nil {
			log.Fatal(err)
		}
		return certificate
	}
	return selfSigned()
}

func selfSigned() tls.Certificate {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		log.Fatal(err)
	}
	certificate := x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: "heartbeat-broadcaster"},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().AddDate(1, 0, 0),
		DNSNames:     []string{"heartbeat-broadcaster"},
	}
	der, err := x509.CreateCertificate(rand.Reader, &certificate, &certificate, &key.PublicKey, key)
	if err != nil {
		log.Fatal(err)
	}
	return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key}
}

func env(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
