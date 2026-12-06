package crypto

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"os"
	"path/filepath"
)

func GenerateKeyPair(bits int) (*rsa.PrivateKey, error) {
	if bits < 2048 {
		return nil, fmt.Errorf("Tamanho de chaves inseguro (%d), use pelo menos 2048 bits.", bits)
	}

	privKey, err := rsa.GenerateKey(rand.Reader, bits)
	if err != nil {
		return nil, fmt.Errorf("Erro ao gerar chave RSA: %w", err)
	}

	return privKey, nil
}

func SaveKeyPairPEM(dir string, privKey *rsa.PrivateKey) error {
	privBytes, err := x509.MarshalPKCS8PrivateKey(privKey)
	if err != nil {
		return fmt.Errorf("Erro ao serializar chave privada: %w", err)
	}
	privPEM := pem.EncodeToMemory(&pem.Block{
		Type:  "PRIVATE KEY",
		Bytes: privBytes,
	})

	if err := os.MkdirAll(dir, 0o750); err != nil {
		return fmt.Errorf("Erro criar diretório de chaves: %w", err)
	}

	privPath := filepath.Join(dir, "private.pem")
	if err := os.WriteFile(privPath, privPEM, 0o600); err != nil {
		return fmt.Errorf("Erro ao salvar chave privada: %w", err)
	}

	pubBytes, err := x509.MarshalPKIXPublicKey(&privKey.PublicKey)
	if err != nil {
		return fmt.Errorf("Erro ao serializar chave pública: %w", err)
	}
	pubPEM := pem.EncodeToMemory(&pem.Block{
		Type:  "PUBLIC KEY",
		Bytes: pubBytes,
	})

	pubPath := filepath.Join(dir, "public.pem")
	if err := os.WriteFile(pubPath, pubPEM, 0o644); err != nil {
		return fmt.Errorf("Erro ao salvar chave pública: %w", err)
	}

	return nil
}

func EncryptWithPublicKey(pubKey *rsa.PublicKey, text []byte) ([]byte, error) {
	if pubKey == nil {
		return nil, fmt.Errorf("chave publica não pode ser nula")
	}

	if len(text) == 0 {
		return nil, fmt.Errorf("dados para crifrar estão vaziaos.")
	}

	encryptedText, err := rsa.EncryptOAEP(sha256.New(), rand.Reader, pubKey, text, nil)
	if err != nil {
		return nil, fmt.Errorf("Erro ao cifrar com chave pública: %w", err)
	}

	return encryptedText, nil
}

func DecryptWithPrivateKey(privKey *rsa.PrivateKey, encryptedText []byte) ([]byte, error) {
	if privKey == nil {
		return nil, fmt.Errorf("chave privada não pode ser nula")
	}
	if len(encryptedText) == 0 {
		return nil, fmt.Errorf("dados para descriptografar não podem ser nulos")
	}

	text, err := rsa.DecryptOAEP(sha256.New(), rand.Reader, privKey, encryptedText, nil)
	if err != nil {
		return nil, fmt.Errorf("Erro ao descriptografar com chave pública: %w", err)
	}

	return text, nil
}
