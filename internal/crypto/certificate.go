package crypto

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"fmt"
	"math/big"
	"os"
	"path/filepath"
	"time"
)

func CreateCertificateTemplate(privKey *rsa.PrivateKey, commonName string, isCA bool, validForHours time.Duration) (*x509.Certificate, error) {
	if privKey == nil {
		return nil, fmt.Errorf("chave privada não pode ser nula.")
	}

	serialLimit := new(big.Int).Lsh(big.NewInt(1), 128)
	serialNumber, err := rand.Int(rand.Reader, serialLimit)
	if err != nil {
		return nil, fmt.Errorf("Erro ao gerar número de série: %w", err)
	}

	now := time.Now()
	keyUsage := x509.KeyUsageDigitalSignature | x509.KeyUsageKeyEncipherment
	if isCA {
		keyUsage |= x509.KeyUsageCertSign | x509.KeyUsageCRLSign
	}

	cert := &x509.Certificate{
		SerialNumber: serialNumber,
		Subject: pkix.Name{
			CommonName: commonName,
		},
		NotBefore:             now.Add(-5 * time.Minute),
		NotAfter:              now.Add(validForHours),
		KeyUsage:              keyUsage,
		BasicConstraintsValid: true,
		IsCA:                  isCA,
	}

	return cert, nil
}

func SignCertificate(cert *x509.Certificate, parent *x509.Certificate, subjectPub any, signerPriv *rsa.PrivateKey) ([]byte, error) {
	if cert == nil {
		return nil, fmt.Errorf("certificado não pode ser nulo")
	}
	if parent == nil {
		return nil, fmt.Errorf("certificado emissor (parent) não pode ser nulo")
	}
	if signerPriv == nil {
		return nil, fmt.Errorf("chave privada de assinatura não pode ser nula")
	}
	if subjectPub == nil {
		subjectPub = &signerPriv.PublicKey
	}

	derBytes, err := x509.CreateCertificate(rand.Reader, cert, parent, subjectPub, signerPriv)
	if err != nil {
		return nil, fmt.Errorf("Erro ao assinar certificado: %w", err)
	}

	certPEM := pem.EncodeToMemory(&pem.Block{
		Type:  "CERTIFICATE",
		Bytes: derBytes,
	})

	return certPEM, nil
}

func SaveCertPEM(dir string, certPEM []byte) error {
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return fmt.Errorf("Erro criar diretório de chaves: %w", err)
	}

	privPath := filepath.Join(dir, "certificate.pem")
	if err := os.WriteFile(privPath, certPEM, 0o600); err != nil {
		return fmt.Errorf("Erro ao salvar certificado: %w", err)
	}

	return nil
}

func ParseCertPEM(pemBytes []byte) (*x509.Certificate, error) {
	block, _ := pem.Decode(pemBytes)
	if block == nil {
		return nil, fmt.Errorf("Erro ao decodificar PEM do certificado")
	}
	if block.Type != "CERTIFICATE" {
		return nil, fmt.Errorf("bloco PEM inesperado: %q", block.Type)
	}

	cert, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("Erro ao parsear certificado X.509: %w", err)
	}

	return cert, nil
}
