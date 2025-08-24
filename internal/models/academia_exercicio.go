package models

type AcademiaExercicio struct {
	IDAcademia  int `json:"id_academia" db:"id_academia"`
	IDExercicio int `json:"id_exercicio" db:"id_exercicio"`
}
