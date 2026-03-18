package api

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/JacksomGuilherme/Desafio-Multithreading/internal/dto"
	"github.com/JacksomGuilherme/Desafio-Multithreading/internal/entity"
)

func ViaCEP(cep string) (*entity.CEP, error) {
	url := fmt.Sprintf("http://viacep.com.br/ws/%s/json/", cep)
	req, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer req.Body.Close()

	res, err := io.ReadAll(req.Body)
	if err != nil {
		return nil, err
	}

	var data dto.ViaCEPOutput
	err = json.Unmarshal(res, &data)
	if err != nil {
		return nil, err
	}

	cepRetorno := entity.NewCEP(data.Cep, data.Logradouro, data.Bairro, data.Localidade, data.Uf)

	return cepRetorno, nil
}
