package api

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/JacksomGuilherme/Desafio-Multithreading/internal/dto"
	"github.com/JacksomGuilherme/Desafio-Multithreading/internal/entity"
)

func BrasilAPI(cep string) (*entity.CEP, error) {
	url := fmt.Sprintf("https://brasilapi.com.br/api/cep/v1/%s", cep)
	req, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer req.Body.Close()

	res, err := io.ReadAll(req.Body)
	if err != nil {
		return nil, err
	}

	var data dto.BrasilAPIOutput
	err = json.Unmarshal(res, &data)
	if err != nil {
		return nil, err
	}

	cepRetorno := entity.NewCEP(data.Cep, data.Street, data.Neighborhood, data.City, data.State)

	return cepRetorno, nil
}
