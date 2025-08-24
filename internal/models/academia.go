package models

import "time"

type Academia struct {
	ID          int       `json:"id_academia" db:"id_academia"`
	NomeFantasia string    `json:"nome_fantasia" db:"nome_fantasia"`
	Endereco    string    `json:"endereco" db:"endereco"`
	DataCriacao time.Time `json:"data_criacao" db:"data_criacao"`
}
