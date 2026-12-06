package crypto

import (
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"os"
)

func LoadPrivateKey(dir string) (*rsa.PrivateKey, error) {
	fileContent, err := os.ReadFile(dir)
	if err != nil {
		return nil, fmt.Errorf("Erro ao ler chave: %w", err)
	}

	block, _ := pem.Decode(fileContent)
	if block == nil {
		return nil, fmt.Errorf("Erro ao decodificar bloco PEM da chave: %w", err)
	}

	keyAny, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err == nil {
		privKey, ok := keyAny.(*rsa.PrivateKey)
		if !ok {
			return nil, fmt.Errorf("chave PKCS#8 não é RSA")
		}
		return privKey, nil
	}

	privKey, errPKCS1 := x509.ParsePKCS1PrivateKey(block.Bytes)
	if errPKCS1 != nil {
		return nil, fmt.Errorf("Erro ao parsear chave privada RSA (PKCS#8: %v; PKCS#1: %w)", err, errPKCS1)
	}

	return privKey, nil
}

func LoadPublicKey(dir string) (*rsa.PublicKey, error) {
	fileContent, err := os.ReadFile(dir)
	if err != nil {
		return nil, fmt.Errorf("Erro ao ler chave: %w", err)
	}

	block, _ := pem.Decode(fileContent)
	if block == nil {
		return nil, fmt.Errorf("Erro ao decodificar bloco PEM da chave: %w", err)
	}

	pubAny, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err == nil {
		pubKey, ok := pubAny.(*rsa.PublicKey)
		if !ok {
			return nil, fmt.Errorf("chave pública PKIX não é RSA")
		}
		return pubKey, nil
	}

	pubKey, errPKCS1 := x509.ParsePKCS1PublicKey(block.Bytes)
	if errPKCS1 != nil {
		return nil, fmt.Errorf("Erro ao parsear chave pública RSA (PKIX: %v; PKCS#1: %w)", err, errPKCS1)
	}

	return pubKey, nil
}

func LoadCertificate(dir string) ([]byte, error) {
	fileContent, err := os.ReadFile(dir)
	if err != nil {
		return nil, fmt.Errorf("Erro ao ler certificado: %w", err)
	}

	return fileContent, nil
}
