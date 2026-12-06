package cli

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"charm.land/huh/v2"

	"github.com/Matheus-Merlos/utfpr-seguranca-trabalho-2/internal/crypto"
)

func Init() error {
	var dataExists bool = true
	var override bool

	dir, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("Erro ao obter diretório atual: %w", err)
	}

	target := filepath.Join(dir, "data")
	_, err = os.Stat(target)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			dataExists = false
		} else {
			return fmt.Errorf("Erro ao verificar caminho: %w", err)
		}
	}

	form := huh.NewForm(
		huh.NewGroup(
			huh.NewConfirm().
				Title("Já existe um ambiente configurado. Inicializar novamente irá apagar todas as chaves, certificados e o pacote atual. Continuar?").
				Value(&override),
		),
	)

	if dataExists {
		err = form.Run()
		if err != nil {
			return fmt.Errorf("Erro ao inicializar formulário: %w", err)
		}
	}

	if !dataExists || override {
		// Gera as chaves de cada "usuário"
		names := []string{"ac", "alice", "bob", "mallory"}
		for _, name := range names {
			privKey, err := crypto.GenerateKeyPair(2048)
			if err != nil {
				return fmt.Errorf("Erro ao gerar chave para o usuario %s: %w", name, err)
			}
			err = crypto.SaveKeyPairPEM(filepath.Join(target, name), privKey)
			if err != nil {
				return fmt.Errorf("Erro ao salvar chave para o usuario %s: %w", name, err)
			}
		}
	}
	return nil
}
