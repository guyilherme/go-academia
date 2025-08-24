package models

type Exercicio struct {
	ID            int    `json:"id_exercicio" db:"id_exercicio"`
	NomeExercicio string `json:"nome_exercicio" db:"nome_exercicio"`
	Descricao     string `json:"descricao" db:"descricao"`
	GrupoMuscular string `json:"grupo_muscular" db:"grupo_muscular"`
}
