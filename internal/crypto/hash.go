package crypto

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"fmt"
)

// 1: Hash
// 2: Assinatura
func HashAndSignMessage(privKey *rsa.PrivateKey, message string) ([]byte, []byte, error) {
	if privKey == nil {
		return nil, nil, fmt.Errorf("chave privada não pode ser nula")
	}

	digest := sha256.Sum256([]byte(message))

	signature, err := rsa.SignPSS(rand.Reader, privKey, crypto.SHA256, digest[:], nil)
	if err != nil {
		return nil, nil, fmt.Errorf("Erro ao assinar mensagem com RSA-PSS: %w", err)
	}

	return digest[:], signature, nil
}

func VerifyMessage(pubKey *rsa.PublicKey, message string, signature []byte) error {
	if pubKey == nil {
		return fmt.Errorf("chave publica não pode ser nula")
	}

	digest := sha256.Sum256([]byte(message))

	if err := rsa.VerifyPSS(pubKey, crypto.SHA256, digest[:], signature, nil); err != nil {
		return fmt.Errorf("assinatura inválida: %w", err)
	}

	return nil
}
