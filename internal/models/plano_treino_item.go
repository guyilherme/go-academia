package models

type PlanoTreinoItem struct {
	IDPlanoTreinoItem      int    `json:"id_plano_treino_item" db:"id_plano_treino_item"`
	IDPlanoTreino          int    `json:"id_plano_treino" db:"id_plano_treino"`
	IDExercicio            int    `json:"id_exercicio" db:"id_exercicio"`
	Ordem                  int    `json:"ordem" db:"ordem"`
	SeriesSugeridas        int    `json:"series_sugeridas" db:"series_sugeridas"`
	RepeticoesSugeridas    string `json:"repeticoes_sugeridas" db:"repeticoes_sugeridas"`
	PesoSugerido           string `json:"peso_sugerido" db:"peso_sugerido"`
	DescansoSugeridoSegundos int    `json:"descanso_sugerido_segundos" db:"descanso_sugerido_segundos"`
}
