package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

func GetDataDir() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", fmt.Errorf("%w: %v", ErrDirectoryRead, err)
	}

	dataDir := filepath.Join(dir, "data")
	_, err = os.Stat(dataDir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return "", os.ErrNotExist
		}
		return "", fmt.Errorf("%w: %v", ErrPathStat, err)
	}

	return dataDir, nil
}

// 1 - Mensagem
// 2 - Datadir
func GetMessageContent() (Message, string, error) {
	dataDir, err := GetDataDir()
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return Message{}, "", ErrDataDirectoryMissing
		}
		return Message{}, "", fmt.Errorf("Erro ao adquirir pasta de dados: %w", err)
	}

	messageDir := filepath.Join(dataDir, "message.json")

	_, err = os.Stat(messageDir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return Message{}, "", ErrNoMessageSent
		} else {
			return Message{}, "", fmt.Errorf("%w: %v", ErrPathStat, err)
		}
	}

	data, err := os.ReadFile(messageDir)
	if err != nil {
		return Message{}, "", fmt.Errorf("Erro ao ler JSON de mensagem: %w", nil)
	}

	var message Message
	if err := json.Unmarshal(data, &message); err != nil {
		return Message{}, "", fmt.Errorf("Erro ao desserializar json, arquivo provavelmente corrompido ou inválido")
	}

	return message, dataDir, nil
}
