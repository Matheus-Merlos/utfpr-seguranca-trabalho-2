package cli

import (
	"bytes"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/Matheus-Merlos/utfpr-seguranca-trabalho-2/internal/crypto"
)

func Receive() error {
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

	_, err = os.Stat(filepath.Join(dataFolder, "message.json"))
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("O arquivo 'message.json' não existe, envie uma mensagem antes.")
		} else {
			return fmt.Errorf("Erro ao verificar caminho: %w", err)
		}
	}

	data, err := os.ReadFile(filepath.Join(dataFolder, "message.json"))
	if err != nil {
		return fmt.Errorf("Erro ao ler JSON de mensagem: %w", nil)
	}

	var message Message
	if err := json.Unmarshal(data, &message); err != nil {
		return fmt.Errorf("Erro ao desserializar json, arquivo provavelmente corrompido ou inválido")
	}

	senderCert, err := crypto.ParseCertPEM(message.SenderCertificate)
	if err != nil {
		return fmt.Errorf("%w", err)
	}
	fmt.Println(FormatStatusLine("Remetente", senderCert.Subject.CommonName, 56))

	caCertBytes, err := crypto.LoadCertificate(filepath.Join(dataFolder, "ac", "certificate.pem"))
	if err != nil {
		return fmt.Errorf("Erro ao ler certificado da ac: %w", err)
	}
	caCert, err := crypto.ParseCertPEM(caCertBytes)
	if err != nil {
		return fmt.Errorf("%w", err)
	}
	fmt.Println(FormatStatusLine("CA", senderCert.Issuer.CommonName, 56))

	if err := senderCert.CheckSignatureFrom(caCert); err != nil {
		return fmt.Errorf("Assinatura da AC inválida: %w, certificado provavelmente auto-assinado ou adulterado.", err)
	}

	now := time.Now()
	if now.Before(senderCert.NotBefore) {
		return fmt.Errorf("Certificado ainda não é valido (só começa a valer apartir de %s)", senderCert.NotBefore.Local().Format("02/01/2006 15:04"))
	}
	if now.After(senderCert.NotAfter) {
		return fmt.Errorf("Certificado expirado (venceu em %s)", senderCert.NotAfter.Local().Format("02/01/2006 15:04"))
	}

	receiverPrivateKey, err := crypto.LoadPrivateKey(filepath.Join(dataFolder, "bob", "private.pem"))
	if err != nil {
		return fmt.Errorf("Erro ao ler chave privada do Bob: %w", err)
	}

	aes256Key, err := crypto.DecryptWithPrivateKey(receiverPrivateKey, message.EncriptedAESKey)
	if err != nil {
		return fmt.Errorf("Erro ao descriptografar chave AES, chave corrompida ou não destinada ao Bob.")
	}
	hexKey := hex.EncodeToString(aes256Key)
	fmt.Println(FormatStatusLine("Chave AES", fmt.Sprintf("%s...%s", hexKey[:5], hexKey[len(hexKey)-5:]), 56))

	decryptedMessage, err := crypto.DecryptMessage(aes256Key, message.IV, message.Message)
	if err != nil {
		return fmt.Errorf("Erro ao descriptografar mensagem, padding inválido ou mensagem adulterada.")
	}

	senderPubKey, ok := senderCert.PublicKey.(*rsa.PublicKey)
	if !ok {
		return fmt.Errorf("Chave pública do certificado do remetente não é RSA")
	}

	decryptedMessageHash := sha256.Sum256([]byte(decryptedMessage))
	if !bytes.Equal(message.Hash, decryptedMessageHash[:]) {
		return fmt.Errorf("Hash não bateu, mensagem provavelmente alduterada.")
	}
	fmt.Println(FormatStatusLine("Hash", "Válido", 56))

	if err := crypto.VerifyMessage(senderPubKey, string(decryptedMessage), message.Signature); err != nil {
		return fmt.Errorf("Assinatura inválida, remitente não autenticado.")
	}
	fmt.Println(FormatStatusLine("Assinatura", "Válida", 56))

	fmt.Println("Mensagem:")
	fmt.Println(string(decryptedMessage))

	return nil
}
