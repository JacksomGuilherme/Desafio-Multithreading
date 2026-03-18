package main

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/JacksomGuilherme/Desafio-Multithreading/internal/api"
	"github.com/JacksomGuilherme/Desafio-Multithreading/internal/entity"
)

func main() {
	for _, cep := range os.Args[1:] {
		cep = strings.ReplaceAll(cep, "-", "")
		cep = strings.TrimSpace(cep)

		chanBrasilAPI := make(chan *entity.CEP)
		chanViaCEP := make(chan *entity.CEP)

		go func() {
			cepRetorno, err := api.BrasilAPI(cep)
			if err != nil {
				fmt.Println(fmt.Sprintf("Erro na chamada BrasilAPI: %v\n", err))
				return
			}
			chanBrasilAPI <- cepRetorno
		}()

		go func() {
			cepRetorno, err := api.ViaCEP(cep)
			if err != nil {
				fmt.Println(fmt.Sprintf("Erro na chamada ViaCEP: %v\n", err))
				return
			}
			chanViaCEP <- cepRetorno
		}()

		select {
		case res := <-chanBrasilAPI:
			message := fmt.Sprintf("API: %s\nCEP: %s\nRua: %s\nBairro: %s \nCidade: %s\nUF: %s", "BrasilAPI", res.Cep, res.Logradouro, res.Bairro, res.Cidade, res.Uf)
			fmt.Println(message)

		case res := <-chanViaCEP:
			message := fmt.Sprintf("API: %s\nCEP: %s\nRua: %s\nBairro: %s \nCidade: %s\nUF: %s", "ViaCEP", res.Cep, res.Logradouro, res.Bairro, res.Cidade, res.Uf)
			fmt.Println(message)

		case <-time.After(time.Second * 1):
			fmt.Println("timeout")
		}

	}
}
