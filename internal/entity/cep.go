package entity

import "strings"

type CEP struct {
	Cep        string
	Logradouro string
	Bairro     string
	Cidade     string
	Uf         string
	API        string
}

func formatCEP(cep string) string {
	cep = strings.ReplaceAll(cep, "-", "")
	cep = strings.TrimSpace(cep)

	if len(cep) != 8 {
		return cep
	}

	return cep[:5] + "-" + cep[5:]
}

func NewCEP(cep, logradouro, bairro, cidade, uf string) *CEP {
	return &CEP{
		Cep:        formatCEP(cep),
		Logradouro: logradouro,
		Bairro:     bairro,
		Cidade:     cidade,
		Uf:         uf,
	}
}
