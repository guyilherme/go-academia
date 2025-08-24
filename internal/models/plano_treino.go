package models

import "time"

type PlanoTreino struct {
	ID                int       `json:"id_plano_treino" db:"id_plano_treino"`
	IDProfessorCriador int       `json:"id_professor_criador" db:"id_professor_criador"`
	NomePlano         string    `json:"nome_plano" db:"nome_plano"`
	Descricao         string    `json:"descricao" db:"descricao"`
	DataCriacao       time.Time `json:"data_criacao" db:"data_criacao"`
}
