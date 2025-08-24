package models

import "time"

type AtribuicaoPlanoAluno struct {
	IDAtribuicao        int       `json:"id_atribuicao" db:"id_atribuicao"`
	IDPlanoTreino       int       `json:"id_plano_treino" db:"id_plano_treino"`
	IDAluno             int       `json:"id_aluno" db:"id_aluno"`
	IDProfessorAtribuiu int       `json:"id_professor_atribuiu" db:"id_professor_atribuiu"`
	DataInicio          time.Time `json:"data_inicio" db:"data_inicio"`
	Status              string    `json:"status" db:"status"`
}
