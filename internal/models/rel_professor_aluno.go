package models

type RelProfessorAluno struct {
	IDProfessor int `json:"id_professor" db:"id_professor"`
	IDAluno     int `json:"id_aluno" db:"id_aluno"`
}
