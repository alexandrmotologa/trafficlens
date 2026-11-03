package certs

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"fmt"
	"math/big"
	"net"
	"strings"
	"sync"
	"time"
)

const (
	LeafValidityDays = 30
	MaxCachedCerts   = 1000
)

type cachedCert struct {
	cert      *tls.Certificate
	expiresAt time.Time
}

// CertificateManager creates and caches leaf certificates signed by the Root CA.
type CertificateManager struct {
	ca       *CA
	mu       sync.RWMutex
	cache    map[string]cachedCert
	leafKeys []*ecdsa.PrivateKey // Pool of pre-generated leaf private keys for speed
	keyIndex int
	keyMu    sync.Mutex
}

// NewCertificateManager creates a new CertificateManager backed by the provided CA.
func NewCertificateManager(ca *CA) (*CertificateManager, error) {
	if ca == nil || ca.Certificate == nil || ca.PrivateKey == nil {
		return nil, fmt.Errorf("invalid CA provided to CertificateManager")
	}

	cm := &CertificateManager{
		ca:       ca,
		cache:    make(map[string]cachedCert, 128),
		leafKeys: make([]*ecdsa.PrivateKey, 0, 10),
	}

	// Pre-generate a small pool of ECDSA keys to make leaf issuance ultra-fast
	for i := 0; i < 5; i++ {
		key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
		if err == nil {
			cm.leafKeys = append(cm.leafKeys, key)
		}
	}

	return cm, nil
}

func (cm *CertificateManager) getLeafKey() (*ecdsa.PrivateKey, error) {
	cm.keyMu.Lock()
	defer cm.keyMu.Unlock()

	if len(cm.leafKeys) > 0 {
		key := cm.leafKeys[cm.keyIndex%len(cm.leafKeys)]
		cm.keyIndex++
		return key, nil
	}

	return ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
}

// CleanHost normalizes a host string by stripping any port or trailing dot.
func CleanHost(host string) string {
	h := strings.TrimSpace(host)
	if strings.Contains(h, ":") {
		if hostPart, _, err := net.SplitHostPort(h); err == nil {
			h = hostPart
		}
	}
	return strings.TrimSuffix(strings.ToLower(h), ".")
}

// GetCertificate implements the tls.Config GetCertificate callback.
func (cm *CertificateManager) GetCertificate(hello *tls.ClientHelloInfo) (*tls.Certificate, error) {
	host := hello.ServerName
	if host == "" {
		host = "localhost"
	}
	return cm.GetOrCreateLeafCert(host)
}

// GetOrCreateLeafCert returns a cached leaf certificate for host or mints a new one.
func (cm *CertificateManager) GetOrCreateLeafCert(host string) (*tls.Certificate, error) {
	clean := CleanHost(host)
	if clean == "" {
		clean = "localhost"
	}

	now := time.Now()

	cm.mu.RLock()
	cached, found := cm.cache[clean]
	cm.mu.RUnlock()

	if found && now.Before(cached.expiresAt) {
		return cached.cert, nil
	}

	cm.mu.Lock()
	defer cm.mu.Unlock()

	// Double check under write lock
	if cached, found = cm.cache[clean]; found && now.Before(cached.expiresAt) {
		return cached.cert, nil
	}

	// Evict entries if cache capacity exceeded
	if len(cm.cache) >= MaxCachedCerts {
		for k, v := range cm.cache {
			if now.After(v.expiresAt) || len(cm.cache) >= MaxCachedCerts {
				delete(cm.cache, k)
			}
		}
	}

	cert, err := cm.mintLeafCert(clean)
	if err != nil {
		return nil, fmt.Errorf("failed to mint leaf certificate for %s: %w", clean, err)
	}

	cm.cache[clean] = cachedCert{
		cert:      cert,
		expiresAt: now.AddDate(0, 0, LeafValidityDays-1),
	}

	return cert, nil
}

func (cm *CertificateManager) mintLeafCert(host string) (*tls.Certificate, error) {
	privKey, err := cm.getLeafKey()
	if err != nil {
		return nil, fmt.Errorf("failed to generate key for leaf cert: %w", err)
	}

	serialNumberLimit := new(big.Int).Lsh(big.NewInt(1), 128)
	serialNumber, err := rand.Int(rand.Reader, serialNumberLimit)
	if err != nil {
		return nil, fmt.Errorf("failed to generate leaf serial number: %w", err)
	}

	template := x509.Certificate{
		SerialNumber: serialNumber,
		Subject: pkix.Name{
			CommonName:         host,
			Organization:       []string{"TrafficLens Intercepted"},
			OrganizationalUnit: []string{"MITM Proxy"},
		},
		NotBefore:             time.Now().Add(-1 * time.Hour),
		NotAfter:              time.Now().AddDate(0, 0, LeafValidityDays),
		KeyUsage:              x509.KeyUsageDigitalSignature | x509.KeyUsageKeyEncipherment,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth, x509.ExtKeyUsageClientAuth},
		BasicConstraintsValid: true,
	}

	if ip := net.ParseIP(host); ip != nil {
		template.IPAddresses = []net.IP{ip}
	} else {
		template.DNSNames = []string{host}
		if !strings.HasPrefix(host, "*.") && strings.Count(host, ".") > 0 {
			template.DNSNames = append(template.DNSNames, "*."+host)
		}
	}

	certDER, err := x509.CreateCertificate(rand.Reader, &template, cm.ca.Certificate, &privKey.PublicKey, cm.ca.PrivateKey)
	if err != nil {
		return nil, fmt.Errorf("failed to sign leaf certificate: %w", err)
	}

	tlsCert := &tls.Certificate{
		Certificate: [][]byte{certDER, cm.ca.Certificate.Raw},
		PrivateKey:  privKey,
	}

	return tlsCert, nil
}

// TLSConfig returns a pre-configured *tls.Config for TLS termination.
func (cm *CertificateManager) TLSConfig() *tls.Config {
	return &tls.Config{
		GetCertificate: cm.GetCertificate,
		MinVersion:     tls.VersionTLS12,
		NextProtos:     []string{"h2", "http/1.1"},
	}
}
