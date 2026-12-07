package crypto

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"fmt"
	"io"
)

// Parâmetro 1: Chave AES
// Parâmetro 2: IV para CBC
func GenerateAES256KeyAndIV() ([]byte, []byte, error) {
	key := make([]byte, 32)
	if _, err := io.ReadFull(rand.Reader, key); err != nil {
		return nil, nil, fmt.Errorf("Erro ao gerar chave AES-256: %w", err)
	}

	iv := make([]byte, aes.BlockSize)
	if _, err := io.ReadFull(rand.Reader, iv); err != nil {
		return nil, nil, fmt.Errorf("Erro ao gerar IV: %w", err)
	}

	return key, iv, nil
}

func applyPadding(data []byte, blockSize int) []byte {
	padding := blockSize - (len(data) % blockSize)
	padText := bytes.Repeat([]byte{byte(padding)}, padding)
	return append(data, padText...)
}

func removePadding(data []byte, blockSize int) ([]byte, error) {
	if len(data) == 0 || len(data)%blockSize != 0 {
		return nil, fmt.Errorf("tamanho inválido de dados com padding: %d", len(data))
	}

	padding := int(data[len(data)-1])
	if padding == 0 || padding > blockSize || padding > len(data) {
		return nil, fmt.Errorf("valor de padding inválido: %d", padding)
	}

	padStart := len(data) - padding
	for i := padStart; i < len(data); i++ {
		if data[i] != byte(padding) {
			return nil, fmt.Errorf("bytes de padding inconsistentes")
		}
	}

	return data[:padStart], nil
}

func EncryptMessage(key []byte, iv []byte, plaintext []byte) ([]byte, error) {
	if len(key) != 32 {
		return nil, fmt.Errorf("chave AES-256 deve ter 32 bytes, recebeu %d", len(key))
	}
	if len(iv) != aes.BlockSize {
		return nil, fmt.Errorf("IV para CBC deve ter %d bytes, recebeu %d", aes.BlockSize, len(iv))
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("Erro ao criar criptografador: %w", err)
	}

	padded := applyPadding(plaintext, aes.BlockSize)
	ciphertext := make([]byte, len(padded))

	mode := cipher.NewCBCEncrypter(block, iv)
	mode.CryptBlocks(ciphertext, padded)

	return ciphertext, nil
}

func DecryptMessage(key, iv, encriptedText []byte) ([]byte, error) {
	if len(key) != 32 {
		return nil, fmt.Errorf("chave AES-256 deve ter 32 bytes, recebeu %d", len(key))
	}
	if len(iv) != aes.BlockSize {
		return nil, fmt.Errorf("IV para CBC deve ter %d bytes, recebeu %d", aes.BlockSize, len(iv))
	}
	if len(encriptedText) == 0 || len(encriptedText)%aes.BlockSize != 0 {
		return nil, fmt.Errorf("encriptedText inválido para CBC (tamanho %d)", len(encriptedText))
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("criar cifra AES: %w", err)
	}

	paddedPlaintext := make([]byte, len(encriptedText))
	mode := cipher.NewCBCDecrypter(block, iv)
	mode.CryptBlocks(paddedPlaintext, encriptedText)

	plaintext, err := removePadding(paddedPlaintext, aes.BlockSize)
	if err != nil {
		return nil, fmt.Errorf("Erro ao remover padding: %w", err)
	}

	return plaintext, nil
}
