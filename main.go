package main

import (
	"errors"
	"fmt"
	"log"

	"charm.land/huh/v2"

	"github.com/Matheus-Merlos/utfpr-seguranca-trabalho-2/internal/cli"
)

var (
	option string
)

func main() {
	for {
		form := huh.NewForm(
			huh.NewGroup(
				huh.NewSelect[string]().
					Title("-----Comunicação Segura-----").
					Options(
						huh.NewOption("1. Inicializar Ambiente", "init"),
						huh.NewOption("2. Enviar mensagem", "send"),
						huh.NewOption("3. Bob: receber e verificar", "receive"),
						huh.NewOption("4. Adulterar pacote", "hack"),
						huh.NewOption("5. Sair", "exit"),
					).
					Value(&option),
			),
		)

		err := form.Run()
		if err != nil {
			fmt.Println("Saindo...")
			return
		}

		switch option {
		case "init":
			err := cli.Init()
			if err != nil {
				if errors.Is(err, cli.ErrUserAborted) {
					continue
				}
				log.Fatalf("Erro ao executar comando: %s", err)
			}
		case "send":
			err := cli.SendMessage()
			if err != nil {
				if errors.Is(err, cli.ErrUserAborted) {
					continue
				}
				msg := err.Error()
				if errors.Is(err, cli.ErrDataDirectoryMissing) {
					fmt.Println(msg)
					continue
				}
				log.Fatalf("Erro ao executar comando: %s", err)
			}
		case "receive":
			err := cli.Receive()
			if err != nil {
				if errors.Is(err, cli.ErrUserAborted) {
					continue
				}
				msg := err.Error()
				if errors.Is(err, cli.ErrHashMismatch) ||
					errors.Is(err, cli.ErrInvalidPadding) ||
					errors.Is(err, cli.ErrInvalidSignature) ||
					errors.Is(err, cli.ErrInvalidCertificate) ||
					errors.Is(err, cli.ErrInvalidKey) ||
					errors.Is(err, cli.ErrDataDirectoryMissing) ||
					errors.Is(err, cli.ErrNoMessageSent) {
					fmt.Println(msg)
					continue
				}
				log.Fatalf("Erro ao executar comando: %s", err)
			}
		case "hack":
			err := cli.Hack()
			if err != nil {
				if errors.Is(err, cli.ErrUserAborted) {
					continue
				}
				msg := err.Error()
				if errors.Is(err, cli.ErrDataDirectoryMissing) ||
					errors.Is(err, cli.ErrNoMessageSent) {
					fmt.Println(msg)
					continue
				}
				log.Fatalf("Erro ao executar comando: %s", err)
			}
		}

		if option == "exit" {
			fmt.Println("Saindo...")
			break
		}
	}
}
