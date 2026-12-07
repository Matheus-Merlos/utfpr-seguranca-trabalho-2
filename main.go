package main

import (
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
					Title("--Comunicação Segura--").
					Options(
						huh.NewOption("1. Inicializar Ambiente", "init"),
						huh.NewOption("2. Enviar mensagem", "send"),
						huh.NewOption("3. Bob: receber e verificar", "receive"),
						huh.NewOption("4. Sair", "exit"),
					).
					Value(&option),
			),
		)

		err := form.Run()
		if err != nil {
			log.Fatal(err)
		}

		switch option {
		case "init":
			err := cli.Init()
			if err != nil {
				log.Fatalf("Erro ao executar comando: %s", err)
			}
		case "send":
			err := cli.SendMessage()
			if err != nil {
				log.Fatalf("Erro ao executar comando: %s", err)
			}
		case "receive":
			err := cli.Receive()
			if err != nil {
				log.Fatalf("Erro ao executar comando: %s", err)
			}
		}

		if option == "exit" {
			fmt.Println("Saindo...")
			break
		}
	}
}
