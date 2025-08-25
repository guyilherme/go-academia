package models

import "time"

type ExecucaoLog struct {
	IDExecucao           int       `json:"id_execucao" db:"id_execucao"`
	IDAluno              int       `json:"id_aluno" db:"id_aluno"`
	IDExercicio          int       `json:"id_exercicio" db:"id_exercicio"`
	IDPlanoTreino        *int      `json:"id_plano_treino,omitempty" db:"id_plano_treino"`
	DataExecucao         time.Time `json:"data_execucao" db:"data_execucao"`
	PesoRealizado        *float64  `json:"peso_realizado,omitempty" db:"peso_realizado"`
	RepeticoesRealizadas *int      `json:"repeticoes_realizadas,omitempty" db:"repeticoes_realizadas"`
	SeriesRealizadas     *int      `json:"series_realizadas,omitempty" db:"series_realizadas"`
	Observacao           *string   `json:"observacao,omitempty" db:"observacao"`
}
