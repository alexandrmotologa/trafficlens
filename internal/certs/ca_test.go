package certs

import (
	"crypto/x509"
	"net"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestGenerateAndLoadCA(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "trafficlens-test-ca-*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	certPath := filepath.Join(tempDir, "ca.crt")
	keyPath := filepath.Join(tempDir, "ca.key")

	ca, err := GenerateCA(certPath, keyPath)
	if err != nil {
		t.Fatalf("GenerateCA failed: %v", err)
	}

	if ca.Certificate == nil {
		t.Fatal("expected non-nil CA certificate")
	}
	if ca.Certificate.Subject.CommonName != RootCAName {
		t.Errorf("expected CN %q, got %q", RootCAName, ca.Certificate.Subject.CommonName)
	}
	if !ca.Certificate.IsCA {
		t.Error("expected IsCA to be true")
	}

	loadedCA, err := LoadCA(certPath, keyPath)
	if err != nil {
		t.Fatalf("LoadCA failed: %v", err)
	}
	if loadedCA.Certificate.SerialNumber.Cmp(ca.Certificate.SerialNumber) != 0 {
		t.Errorf("serial mismatch between generated and loaded cert")
	}
}

func TestCertificateManagerLeafMinting(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "trafficlens-test-leaf-*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	ca, err := LoadOrGenerateCA(tempDir)
	if err != nil {
		t.Fatalf("LoadOrGenerateCA failed: %v", err)
	}

	cm, err := NewCertificateManager(ca)
	if err != nil {
		t.Fatalf("NewCertificateManager failed: %v", err)
	}

	testCases := []struct {
		host      string
		isIP      bool
		sanCheck  string
	}{
		{host: "api.stripe.com", isIP: false, sanCheck: "api.stripe.com"},
		{host: "sub.example.org:443", isIP: false, sanCheck: "sub.example.org"},
		{host: "127.0.0.1:8080", isIP: true, sanCheck: "127.0.0.1"},
		{host: "localhost", isIP: false, sanCheck: "localhost"},
	}

	pool := ca.CertPool()

	for _, tc := range testCases {
		start := time.Now()
		tlsCert, err := cm.GetOrCreateLeafCert(tc.host)
		duration := time.Since(start)
		if err != nil {
			t.Fatalf("failed to mint leaf cert for %s: %v", tc.host, err)
		}

		if len(tlsCert.Certificate) < 2 {
			t.Fatalf("expected cert chain to include leaf and CA, got %d certs", len(tlsCert.Certificate))
		}

		leaf, err := x509.ParseCertificate(tlsCert.Certificate[0])
		if err != nil {
			t.Fatalf("failed to parse leaf certificate: %v", err)
		}

		// Verify that leaf cert is signed by CA and trusted
		opts := x509.VerifyOptions{
			Roots:         pool,
			CurrentTime:   time.Now(),
			Intermediates: x509.NewCertPool(),
		}
		if tc.isIP {
			opts.DNSName = ""
		} else {
			opts.DNSName = CleanHost(tc.host)
		}

		chains, err := leaf.Verify(opts)
		if err != nil {
			t.Errorf("leaf cert verification failed for %s: %v", tc.host, err)
		}
		if len(chains) == 0 {
			t.Errorf("no verified chains for %s", tc.host)
		}

		if tc.isIP {
			if len(leaf.IPAddresses) == 0 || !leaf.IPAddresses[0].Equal(net.ParseIP(tc.sanCheck)) {
				t.Errorf("expected IP SAN %s, got %v", tc.sanCheck, leaf.IPAddresses)
			}
		} else {
			cleanExpected := CleanHost(tc.host)
			found := false
			for _, dns := range leaf.DNSNames {
				if dns == cleanExpected {
					found = true
					break
				}
			}
			if !found {
				t.Errorf("expected DNS SAN %s in %v", cleanExpected, leaf.DNSNames)
			}
		}

		// Verify caching: second call should be extremely fast (< 100 microseconds)
		startCached := time.Now()
		cachedCert, err := cm.GetOrCreateLeafCert(tc.host)
		cachedDuration := time.Since(startCached)
		if err != nil {
			t.Fatalf("cached fetch failed for %s: %v", tc.host, err)
		}
		if cachedCert != tlsCert {
			t.Errorf("expected identical pointer from cache for %s", tc.host)
		}
		t.Logf("Minted %s in %v, cache hit in %v", tc.host, duration, cachedDuration)
	}
}
