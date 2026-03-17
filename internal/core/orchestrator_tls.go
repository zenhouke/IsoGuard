//go:build linux

package core

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"fmt"
	"math/big"
	"net"
	"os"
	"path/filepath"
	"time"

	"isoguard/internal/pkg/utils"
)

// ensureTLSCert loads or auto-generates a TLS certificate.
// Returns (tls.Certificate, self-signed cert SHA-256 fingerprint, error).
func (o *Orchestrator) ensureTLSCert() (tls.Certificate, string, error) {
	if o.cfg.Server.TLSCert != "" && o.cfg.Server.TLSKey != "" {
		cert, err := tls.LoadX509KeyPair(o.cfg.Server.TLSCert, o.cfg.Server.TLSKey)
		if err != nil {
			return tls.Certificate{}, "", fmt.Errorf("load TLS keypair: %w", err)
		}
		o.logger.Info("TLS: using configured certificate", "cert", o.cfg.Server.TLSCert)
		return cert, "", nil
	}

	autoDir := o.cfg.Server.TLSAutoDir
	certPath := filepath.Join(autoDir, "server.crt")
	keyPath := filepath.Join(autoDir, "server.key")

	if cert, err := tls.LoadX509KeyPair(certPath, keyPath); err == nil {
		fingerprint, _ := utils.CertFingerprint(certPath)
		o.logger.Info("TLS: loaded existing self-signed certificate", "cert", certPath)
		return cert, fingerprint, nil
	}

	o.logger.Info("TLS: generating self-signed certificate", "dir", autoDir)
	if err := os.MkdirAll(autoDir, 0700); err != nil {
		return tls.Certificate{}, "", fmt.Errorf("create TLS dir: %w", err)
	}

	privKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return tls.Certificate{}, "", fmt.Errorf("generate ECDSA key: %w", err)
	}

	serial, _ := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 128))
	tmpl := &x509.Certificate{
		SerialNumber: serial,
		Subject: pkix.Name{
			Organization: []string{"IsoGuard"},
			CommonName:   "IsoGuard Server",
		},
		NotBefore:             time.Now().Add(-time.Minute),
		NotAfter:              time.Now().Add(10 * 365 * 24 * time.Hour),
		KeyUsage:              x509.KeyUsageKeyEncipherment | x509.KeyUsageDigitalSignature,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		BasicConstraintsValid: true,
	}
	if ip := net.ParseIP(o.publicIP); ip != nil {
		tmpl.IPAddresses = []net.IP{ip}
	}

	certDER, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &privKey.PublicKey, privKey)
	if err != nil {
		return tls.Certificate{}, "", fmt.Errorf("create certificate: %w", err)
	}

	certFile, err := os.OpenFile(certPath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0644)
	if err != nil {
		return tls.Certificate{}, "", err
	}
	if err := pem.Encode(certFile, &pem.Block{Type: "CERTIFICATE", Bytes: certDER}); err != nil {
		_ = certFile.Close()
		return tls.Certificate{}, "", fmt.Errorf("encode certificate PEM: %w", err)
	}
	if err := certFile.Close(); err != nil {
		return tls.Certificate{}, "", fmt.Errorf("close certificate file: %w", err)
	}

	keyDER, err := x509.MarshalECPrivateKey(privKey)
	if err != nil {
		return tls.Certificate{}, "", err
	}
	keyFile, err := os.OpenFile(keyPath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0600)
	if err != nil {
		return tls.Certificate{}, "", err
	}
	if err := pem.Encode(keyFile, &pem.Block{Type: "EC PRIVATE KEY", Bytes: keyDER}); err != nil {
		_ = keyFile.Close()
		return tls.Certificate{}, "", fmt.Errorf("encode private key PEM: %w", err)
	}
	if err := keyFile.Close(); err != nil {
		return tls.Certificate{}, "", fmt.Errorf("close private key file: %w", err)
	}

	sum := sha256.Sum256(certDER)
	fingerprint := utils.FingerprintFromBytes(sum[:])

	cert, err := tls.LoadX509KeyPair(certPath, keyPath)
	if err != nil {
		return tls.Certificate{}, "", err
	}

	o.logger.Info("TLS: self-signed certificate generated", "cert", certPath, "fingerprint", fingerprint)
	return cert, fingerprint, nil
}

// resolvePublicIP returns the server public IP.
// Uses config if set; otherwise detects via public APIs.
func (o *Orchestrator) resolvePublicIP() (string, error) {
	if o.cfg.Server.PublicIP != "" {
		if net.ParseIP(o.cfg.Server.PublicIP) == nil {
			return "", fmt.Errorf("invalid configured server.public_ip: %s", o.cfg.Server.PublicIP)
		}
		return o.cfg.Server.PublicIP, nil
	}

	ip := utils.DetectPublicIP(5 * time.Second)
	if net.ParseIP(ip) == nil {
		return "", fmt.Errorf("public IP detection failed; set server.public_ip in config")
	}
	return ip, nil
}
