package cli

import (
	"crypto/rsa"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"charm.land/huh/v2"

	"github.com/Matheus-Merlos/utfpr-seguranca-trabalho-2/internal/crypto"
)

type Keys struct {
	public  *rsa.PublicKey
	private *rsa.PrivateKey
}

type User struct {
	name string
	keys Keys
}

func Init() error {
	PrintHeader("Inicializar Ambiente")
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
			return fmt.Errorf("%w", ErrUserAborted)
		}
	}

	if !dataExists || override {
		// Gera as chaves e certificados de cada "usuário"
		var users []User
		names := []string{"ac", "alice", "bob", "mallory"}

		// Primeiro, as chaves
		for _, name := range names {
			privKey, err := crypto.GenerateKeyPair(2048)
			if err != nil {
				return fmt.Errorf("Erro ao gerar chave para o usuario %s: %w", name, err)
			}
			err = crypto.SaveKeyPairPEM(filepath.Join(target, name), privKey)
			if err != nil {
				return fmt.Errorf("Erro ao salvar chave para o usuario %s: %w", name, err)
			}

			user := User{
				name: name,
				keys: Keys{
					public:  &privKey.PublicKey,
					private: privKey,
				},
			}
			users = append(users, user)
			fmt.Println(FormatStatusLine(fmt.Sprintf("Chave de %s", name), "OK", 34))
		}

		//Depois, os certificados.
		// AC se auto-assina
		//Alice é assinada pela AC
		//Mallory é self-signed, mas com o mesmo subject e issuer.

		// Deixei desse jeito para ser mais fácil de explicar na apresentação
		//CA é o índice 0
		caCert, err := crypto.CreateCertificateTemplate(users[0].keys.private, "UTFPR Root CA", true, 365*24*time.Hour)
		if err != nil {
			return fmt.Errorf("Erro ao gerar certificado da CA: %w", err)
		}
		caCertPEM, err := crypto.SignCertificate(caCert, caCert, users[0].keys.public, users[0].keys.private)
		if err != nil {
			return fmt.Errorf("Erro ao assinar certificado da CA: %w", err)
		}
		err = crypto.SaveCertPEM(filepath.Join(target, "ac"), caCertPEM)
		if err != nil {
			return fmt.Errorf("Erro ao salvar certificado da CA: %w", err)
		}
		fmt.Println(FormatStatusLine("Certificado da AC", "OK", 34))

		//Alice é o indice 1
		aliceCert, err := crypto.CreateCertificateTemplate(users[1].keys.private, "Alice", false, 365*24*time.Hour)
		if err != nil {
			return fmt.Errorf("Erro ao gerar certificado da Alice: %w", err)
		}
		aliceCertPEM, err := crypto.SignCertificate(aliceCert, caCert, users[1].keys.public, users[0].keys.private)
		if err != nil {
			return fmt.Errorf("Erro ao assinar certificado da Alice: %w", err)
		}
		err = crypto.SaveCertPEM(filepath.Join(target, "alice"), aliceCertPEM)
		if err != nil {
			return fmt.Errorf("Erro ao salvar certificado da Alice: %w", err)
		}
		fmt.Println(FormatStatusLine("Certificado da Alice", "OK", 34))

		//Mallory é o indice 3
		malloryCert, err := crypto.CreateCertificateTemplate(users[3].keys.private, "Alice", false, 365*24*time.Hour)
		if err != nil {
			return fmt.Errorf("Erro ao gerar certificado da Mallory: %w", err)
		}
		malloryCertPEM, err := crypto.SignCertificate(malloryCert, caCert, users[3].keys.public, users[3].keys.private)
		if err != nil {
			return fmt.Errorf("Erro ao assinar certificado da Mallory: %w", err)
		}
		err = crypto.SaveCertPEM(filepath.Join(target, "mallory"), malloryCertPEM)
		if err != nil {
			return fmt.Errorf("Erro ao salvar certificado da Mallory: %w", err)
		}
		fmt.Println(FormatStatusLine("Certificado da Mallory", "OK", 34))

		PrintSuccess("Ambiente inicializado")
	}
	return nil
}
