package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"charm.land/huh/v2"
	"github.com/Matheus-Merlos/utfpr-seguranca-trabalho-2/internal/crypto"
)

func SendMessage() error {
	fmt.Println("---Enviar Mensagem---")
	var sender string
	var message string

	dir, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("Erro ao obter diretório atual: %w", err)
	}

	dataFolder := filepath.Join(dir, "data")
	_, err = os.Stat(dataFolder)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("A pasta 'data' não existe, rode 'Inicializar Ambiente' antes.")
		} else {
			return fmt.Errorf("Erro ao verificar caminho: %w", err)
		}
	}

	form := huh.NewForm(
		huh.NewGroup(
			huh.NewSelect[string]().
				Title("Remetente").
				Options(
					huh.NewOption("Alice", "alice"),
					huh.NewOption("Mallory", "mallory"),
				).
				Value(&sender),
			huh.NewText().
				Title("Mensagem").
				CharLimit(4000).
				Value(&message),
		),
	)

	err = form.Run()
	if err != nil {
		return fmt.Errorf("Erro ao inicializar formulário: %w", err)
	}

	senderPrivateKey, err := crypto.LoadPrivateKey(filepath.Join(dataFolder, sender, "private.pem"))
	if err != nil {
		return fmt.Errorf("Erro ao ler chave privada do remetente: %w", err)
	}

	senderCertificate, err := crypto.LoadCertificate(filepath.Join(dataFolder, sender, "certificate.pem"))
	if err != nil {
		return fmt.Errorf("Erro ao ler certificado do remetente: %w", err)
	}

	receiverPublicKey, err := crypto.LoadPublicKey(filepath.Join(dataFolder, "bob", "public.pem"))
	if err != nil {
		return fmt.Errorf("Erro ao ler chave pública do destinatário: %w", err)
	}

	// Hash e assinatura
	messageHash, signedMessageHash, err := crypto.HashAndSignMessage(senderPrivateKey, message)
	if err != nil {
		return fmt.Errorf("Erro ao criptografar mensagem: %w", err)
	}
	fmt.Println(FormatStatusLine("HASH-256 Assinado", "OK", 34))

	aes256Key, iv, err := crypto.GenerateAES256KeyAndIV()
	if err != nil {
		return fmt.Errorf("Erro ao gerar chave AES-256: %w", err)
	}
	fmt.Println(FormatStatusLine("Chave AES-256", "OK", 34))

	encriptedMessage, err := crypto.EncryptMessage(aes256Key, iv, []byte(message))
	if err != nil {
		return fmt.Errorf("Erro ao criptografar mensagem: %w", err)
	}
	fmt.Println(FormatStatusLine("Mensagem Criptografada", "OK", 34))

	encriptedKey, err := crypto.EncryptWithPublicKey(receiverPublicKey, aes256Key)
	if err != nil {
		return fmt.Errorf("Erro ao criptografar chave AES: %w", err)
	}
	fmt.Println(FormatStatusLine("Chave AES Criptografada", "OK", 34))

	payload := Message{
		SenderCertificate: senderCertificate,
		Signature:         signedMessageHash,
		IV:                iv,
		Message:           encriptedMessage,
		EncriptedAESKey:   encriptedKey,
		Hash:              messageHash,
	}

	data, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return fmt.Errorf("Erro ao serializar JSON de mensagem: %w", err)
	}

	if err := os.WriteFile(filepath.Join(dataFolder, "message.json"), data, 0o775); err != nil {
		return fmt.Errorf("Erro ao escrever arquivo JSON: %w", err)
	}
	// Escreve a mensagem original num arquivo de backup (caso queira restaurar depois de adulterar)
	if err := os.WriteFile(filepath.Join(dataFolder, "original_message.json"), data, 0o775); err != nil {
		return fmt.Errorf("Erro ao escrever arquivo JSON: %w", err)
	}
	fmt.Println("Mensagem enviada sucesso")

	return nil
}
