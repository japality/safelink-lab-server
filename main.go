// safelink-lab — minimal Lab VPS for SafeLink Guardian probe validation.
//
// Endpoints mirror lab/vps/nginx configs so App + lab_regression.sh stay compatible.
package main

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"embed"
	"encoding/json"
	"encoding/pem"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"log"
	"math/big"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

//go:embed static/*
var staticFS embed.FS

const (
	modeHealthy = "healthy"
	modeCaptive = "captive"
	modeBadTLS  = "bad_tls"
)

type config struct {
	dataDir   string
	modeFile  string
	certDir   string
	publicURL string
	httpAddr  string
	tlsAddr   string
	mode      string
}

func main() {
	log.SetFlags(log.LstdFlags | log.Lmsgprefix)
	log.SetPrefix("safelink-lab: ")

	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "serve":
			runServe(os.Args[2:])
			return
		case "mode":
			runMode(os.Args[2:])
			return
		case "status":
			runStatus(os.Args[2:])
			return
		case "help", "-h", "--help":
			printUsage()
			return
		}
	}

	// Default: serve (backward compatible with direct flags).
	runServe(os.Args[1:])
}

func printUsage() {
	fmt.Print(`SafeLink Lab server — defensive probe endpoints for App validation.

Usage:
  safelink-lab serve [flags]
  safelink-lab mode <healthy|captive|bad_tls>
  safelink-lab status

Install from GitHub (on your VPS):
  curl -fsSL https://raw.githubusercontent.com/YOUR_ORG/safelink-guardian/main/lab/safelink-lab-server/scripts/install.sh | sudo bash

Environment:
  SAFELINK_LAB_DATA_DIR   State directory (default /var/lib/safelink-lab)
  SAFELINK_LAB_PUBLIC_URL Base URL shown in Capport JSON (default: auto from Host)
  SAFELINK_LAB_MODE       Initial mode if mode file missing

Serve flags:
  -http :8080
  -tls  :8443
  -data /var/lib/safelink-lab
  -public-url http://YOUR_VPS:8080
  -mode  healthy|captive|bad_tls
`)
}

func defaultDataDir() string {
	if v := os.Getenv("SAFELINK_LAB_DATA_DIR"); v != "" {
		return v
	}
	home, _ := os.UserHomeDir()
	if home != "" {
		return filepath.Join(home, ".local", "share", "safelink-lab")
	}
	return "/var/lib/safelink-lab"
}

func loadConfig(args []string) config {
	fs := flag.NewFlagSet("serve", flag.ExitOnError)
	dataDir := fs.String("data", defaultDataDir(), "state directory (mode file, TLS certs)")
	publicURL := fs.String("public-url", strings.TrimSpace(os.Getenv("SAFELINK_LAB_PUBLIC_URL")), "public base URL for Capport JSON")
	httpAddr := fs.String("http", ":8080", "HTTP listen address")
	tlsAddr := fs.String("tls", ":8443", "HTTPS listen address (bad_tls mode)")
	mode := fs.String("mode", envOr("SAFELINK_LAB_MODE", modeHealthy), "initial mode if no mode file")
	_ = fs.Parse(args)

	return config{
		dataDir:   *dataDir,
		modeFile:  filepath.Join(*dataDir, "mode"),
		certDir:   filepath.Join(*dataDir, "certs"),
		publicURL: strings.TrimSuffix(*publicURL, "/"),
		httpAddr:  *httpAddr,
		tlsAddr:   *tlsAddr,
		mode:      normalizeMode(*mode),
	}
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func normalizeMode(m string) string {
	switch strings.ToLower(strings.TrimSpace(m)) {
	case modeHealthy, "ok", "normal":
		return modeHealthy
	case modeCaptive, "portal":
		return modeCaptive
	case modeBadTLS, "badtls", "tls":
		return modeBadTLS
	default:
		return modeHealthy
	}
}

func readMode(cfg config) string {
	b, err := os.ReadFile(cfg.modeFile)
	if err == nil {
		if m := normalizeMode(string(b)); m != "" {
			return m
		}
	}
	return cfg.mode
}

func writeMode(cfg config, mode string) error {
	mode = normalizeMode(mode)
	if err := os.MkdirAll(cfg.dataDir, 0o755); err != nil {
		return err
	}
	return os.WriteFile(cfg.modeFile, []byte(mode+"\n"), 0o644)
}

func runMode(args []string) {
	cfg := loadConfig(nil)
	if len(args) == 0 {
		fmt.Fprintf(os.Stderr, "usage: safelink-lab mode <healthy|captive|bad_tls>\n")
		os.Exit(2)
	}
	mode := normalizeMode(args[0])
	if err := writeMode(cfg, mode); err != nil {
		log.Fatalf("write mode: %v", err)
	}
	fmt.Printf("mode set to %s (%s)\n", mode, cfg.modeFile)
	fmt.Println("Active immediately — no restart required.")
}

func runStatus(args []string) {
	cfg := loadConfig(args)
	mode := readMode(cfg)
	fmt.Printf("data_dir=%s\n", cfg.dataDir)
	fmt.Printf("mode=%s\n", mode)
	fmt.Printf("http=%s\n", cfg.httpAddr)
	fmt.Printf("tls=%s\n", cfg.tlsAddr)
	if cfg.publicURL != "" {
		fmt.Printf("public_url=%s\n", cfg.publicURL)
	}
}

func runServe(args []string) {
	cfg := loadConfig(args)
	if err := os.MkdirAll(cfg.dataDir, 0o755); err != nil {
		log.Fatalf("mkdir data: %v", err)
	}
	if _, err := os.Stat(cfg.modeFile); os.IsNotExist(err) {
		if err := writeMode(cfg, cfg.mode); err != nil {
			log.Fatalf("init mode: %v", err)
		}
	}

	static, err := fs.Sub(staticFS, "static")
	if err != nil {
		log.Fatalf("static fs: %v", err)
	}
	fileServer := http.FileServer(http.FS(static))

	mux := http.NewServeMux()
	mux.HandleFunc("/generate_204", func(w http.ResponseWriter, r *http.Request) {
		handleGenerate204(w, r, cfg)
	})
	mux.HandleFunc("/probe/https", func(w http.ResponseWriter, r *http.Request) {
		handleProbeHTTPS(w, r, cfg)
	})
	mux.HandleFunc("/lab/status", func(w http.ResponseWriter, r *http.Request) {
		handleLabStatus(w, r, cfg)
	})
	mux.HandleFunc("/api/captive-portal", func(w http.ResponseWriter, r *http.Request) {
		handleCapport(w, r, cfg)
	})
	mux.HandleFunc("/portal", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/portal.html", http.StatusFound)
	})
	mux.Handle("/portal.html", fileServer)
	mux.Handle("/", fileServer)

	httpSrv := &http.Server{
		Addr:              cfg.httpAddr,
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		log.Printf("HTTP listening on %s (data=%s)", cfg.httpAddr, cfg.dataDir)
		if err := httpSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("http: %v", err)
		}
	}()

	tlsMux := http.NewServeMux()
	tlsMux.HandleFunc("/lab/status", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"mode":"bad_tls","tls":"self-signed"}`+"\n")
	})
	tlsMux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = io.WriteString(w, "SafeLink lab self-signed TLS endpoint\n")
	})

	go runTlsLoop(cfg, tlsMux)

	log.Printf("current mode=%s (change: safelink-lab mode captive)", readMode(cfg))
	select {} // HTTP goroutine above runs forever
}

func runTlsLoop(cfg config, handler http.Handler) {
	var srv *http.Server
	for {
		mode := readMode(cfg)
		if mode == modeBadTLS {
			if srv == nil {
				certPath, keyPath, err := ensureLabCert(cfg.certDir, cfg.httpAddr)
				if err != nil {
					log.Printf("tls cert: %v", err)
					time.Sleep(3 * time.Second)
					continue
				}
				srv = &http.Server{
					Addr:              cfg.tlsAddr,
					Handler:           handler,
					ReadHeaderTimeout: 10 * time.Second,
				}
				log.Printf("TLS listening on %s (self-signed, mode=bad_tls)", cfg.tlsAddr)
				go func() {
					if err := srv.ListenAndServeTLS(certPath, keyPath); err != nil && err != http.ErrServerClosed {
						log.Printf("tls: %v", err)
					}
				}()
			}
		} else if srv != nil {
			_ = srv.Shutdown(context.Background())
			srv = nil
			log.Printf("TLS stopped (mode=%s)", mode)
		}
		time.Sleep(2 * time.Second)
	}
}

func runServeOldTlsBlockRemoved(cfg config) {
	_ = cfg
}

func publicBase(r *http.Request, cfg config) string {
	if cfg.publicURL != "" {
		return cfg.publicURL
	}
	scheme := "http"
	if r.TLS != nil || strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https") {
		scheme = "https"
	}
	host := r.Host
	if h := r.Header.Get("X-Forwarded-Host"); h != "" {
		host = h
	}
	if host == "" {
		host = "127.0.0.1:8080"
	}
	return scheme + "://" + host
}

func handleGenerate204(w http.ResponseWriter, r *http.Request, cfg config) {
	if readMode(cfg) == modeCaptive {
		http.Redirect(w, r, "/portal", http.StatusFound)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// handleProbeHTTPS — App HTTPS reachability probe (user-owned Lab URL only).
func handleProbeHTTPS(w http.ResponseWriter, r *http.Request, cfg config) {
	if readMode(cfg) == modeCaptive {
		http.Redirect(w, r, "/portal", http.StatusFound)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func handleLabStatus(w http.ResponseWriter, r *http.Request, cfg config) {
	w.Header().Set("Content-Type", "application/json")
	mode := readMode(cfg)
	var payload map[string]any
	switch mode {
	case modeCaptive:
		payload = map[string]any{
			"mode":               modeCaptive,
			"expect_captive":     true,
			"expect_tls_lab":     false,
			"generate_204":       302,
			"probe_https":        302,
			"probe_https_path":   "/probe/https",
		}
	case modeBadTLS:
		payload = map[string]any{
			"mode":               modeBadTLS,
			"expect_captive":     false,
			"expect_tls_lab":     true,
			"tls_port":           8443,
			"generate_204":       204,
			"probe_https":        204,
			"probe_https_path":   "/probe/https",
		}
	default:
		payload = map[string]any{
			"mode":               modeHealthy,
			"expect_captive":     false,
			"expect_tls_lab":     false,
			"generate_204":       204,
			"probe_https":        204,
			"probe_https_path":   "/probe/https",
		}
	}
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(payload)
}

func handleCapport(w http.ResponseWriter, r *http.Request, cfg config) {
	w.Header().Set("Content-Type", "application/capport+json")
	base := publicBase(r, cfg)
	mode := readMode(cfg)
	var payload map[string]any
	switch mode {
	case modeCaptive:
		payload = map[string]any{
			"captive":          true,
			"user-portal-url":  base + "/portal",
		}
	case modeBadTLS:
		payload = map[string]any{"captive": false}
	default:
		payload = map[string]any{
			"captive":       false,
			"venue-info-url": base + "/",
		}
	}
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(payload)
}

func ensureLabCert(dir, httpAddr string) (certPath, keyPath string, err error) {
	certPath = filepath.Join(dir, "lab.crt")
	keyPath = filepath.Join(dir, "lab.key")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", "", err
	}

	if _, err := os.Stat(certPath); err == nil {
		return certPath, keyPath, nil
	}

	host, port, _ := net.SplitHostPort(httpAddr)
	if host == "" {
		host = "0.0.0.0"
	}
	if port == "" {
		port = "8080"
	}

	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return "", "", err
	}

	serial, err := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 128))
	if err != nil {
		return "", "", err
	}

	template := &x509.Certificate{
		SerialNumber: serial,
		Subject: pkix.Name{
			CommonName:   "safelink-lab.local",
			Organization: []string{"SafeLink Lab"},
			Country:      []string{"HK"},
		},
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              time.Now().AddDate(10, 0, 0),
		KeyUsage:              x509.KeyUsageDigitalSignature | x509.KeyUsageKeyEncipherment,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		BasicConstraintsValid: true,
		DNSNames:              []string{"safelink-lab.local", "localhost"},
		IPAddresses:           []net.IP{net.ParseIP("127.0.0.1"), net.ParseIP("::1")},
	}

	if ip := net.ParseIP(host); ip != nil {
		template.IPAddresses = append(template.IPAddresses, ip)
	}

	der, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		return "", "", err
	}

	certPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	keyDER, err := x509.MarshalECPrivateKey(key)
	if err != nil {
		return "", "", err
	}
	keyPEM := pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: keyDER})

	if err := os.WriteFile(certPath, certPEM, 0o644); err != nil {
		return "", "", err
	}
	if err := os.WriteFile(keyPath, keyPEM, 0o600); err != nil {
		return "", "", err
	}

	return certPath, keyPath, nil
}
