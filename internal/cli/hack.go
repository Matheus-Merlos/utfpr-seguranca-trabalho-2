package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"charm.land/huh/v2"
)

func Hack() error {
	fmt.Println("---Adulterar Mensagem---")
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

	var option string

	for {
		form := huh.NewForm(
			huh.NewGroup(
				huh.NewSelect[string]().
					Title("---Interceptar Mensagem---").
					Options(
						huh.NewOption("Alterar o início da mensagem criptografada", "start"),
						huh.NewOption("Alterar o final da mensagem criptografada", "finish"),
						huh.NewOption("Manipular o IV", "iv"),
						huh.NewOption("Corromper chave AES criptografada", "aes"),
						huh.NewOption("Trocar o hash", "hash"),
						huh.NewOption("Trocar assinatura", "signature"),
						huh.NewOption("Trocar chave pública no certificado", "publickey"),
						huh.NewOption("Restaurar original", "restart"),
						huh.NewOption("<-- Retornar", "return"),
					).
					Value(&option),
			),
		)

		err := form.Run()
		if err != nil {
			return fmt.Errorf("Erro ao rodar formulário: %d", err)
		}

		if option == "return" {
			break
		}

		msgLenght := len(message.Message)

		switch option {
		case "start":
			if msgLenght > 0 {
				message.Message[0] ^= 0x01
			}
		case "finish":
			if msgLenght > 0 {
				message.Message[msgLenght-1] ^= 0x01
			}
		case "iv":
			message.IV[0] ^= 0x01
		case "aes":
			message.EncriptedAESKey[42] ^= 0x01
		case "signature":
			message.Signature[0] ^= 0x01
		case "publickey":
			message.SenderCertificate[42] ^= 0x01
		case "restart":
			if err := restart(dataFolder); err != nil {
				fmt.Println("Erro ao restaurar mensagem: %w", err)
				continue
			}
			fmt.Println("Mensagem original restaurada com sucesso")
			continue
		}

		//Salva a mensagem com a alteração
		data, err := json.MarshalIndent(message, "", "  ")
		if err != nil {
			return fmt.Errorf("Erro ao serializar JSON de mensagem: %w", err)
		}

		if err := os.WriteFile(filepath.Join(dataFolder, "message.json"), data, 0o775); err != nil {
			return fmt.Errorf("Erro ao escrever arquivo JSON: %w", err)
		}
		fmt.Println("Mensagem adulterada com sucesso")
		continue
	}

	return nil
}

func restart(dataFolder string) error {
	originalMessage, err := os.ReadFile(filepath.Join(dataFolder, "original_message.json"))
	if err != nil {
		return fmt.Errorf("Erro ao ler JSON de mensagem: %w", nil)
	}

	if err := os.WriteFile(filepath.Join(dataFolder, "message.json"), originalMessage, 0o775); err != nil {
		return fmt.Errorf("Erro ao escrever arquivo JSON: %w", err)
	}

	return nil
}
