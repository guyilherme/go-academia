package handlers

import (
	"database/sql"
	"go-academia-api/internal/models"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// CreateExecucao registra a execução de um exercício.
// @Summary Registrar execução de exercício
// @Description Um aluno registra a execução de um exercício de seu plano.
// @Tags Execuções
// @Accept  json
// @Produce  json
// @Param   execucao body models.ExecucaoLog true "Dados da Execução"
// @Success 201 {object} models.ExecucaoLog
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Failure 403 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /execucoes [post]
func (h *Handler) CreateExecucao(c *gin.Context) {
	var execucao models.ExecucaoLog
	if err := c.ShouldBindJSON(&execucao); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Dados de entrada inválidos: " + err.Error()})
		return
	}

	// Extrair ID do usuário do token
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Usuário não autenticado"})
		return
	}

	// Validação: um aluno só pode registrar execuções para si mesmo.
	if execucao.IDAluno != userID.(int) {
		c.JSON(http.StatusForbidden, gin.H{"error": "Você só pode registrar execuções para si mesmo"})
		return
	}

	// Validação: verificar se o exercício existe
	var exercicioID int
	err := h.DB.QueryRow("SELECT id_exercicio FROM exercicios WHERE id_exercicio = ?", execucao.IDExercicio).Scan(&exercicioID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Exercício com o ID fornecido não existe"})
		return
	}

	// Seta a data de execução para o momento atual, caso não seja fornecida
	if execucao.DataExecucao.IsZero() {
		execucao.DataExecucao = time.Now()
	}

	// Inserir no banco de dados
	query := `INSERT INTO execucoes_log (id_aluno, id_exercicio, id_plano_treino, data_execucao, peso_realizado, repeticoes_realizadas, series_realizadas, observacao)
			  VALUES (?, ?, ?, ?, ?, ?, ?, ?)`

	result, err := h.DB.Exec(query,
		execucao.IDAluno,
		execucao.IDExercicio,
		execucao.IDPlanoTreino,
		execucao.DataExecucao,
		execucao.PesoRealizado,
		execucao.RepeticoesRealizadas,
		execucao.SeriesRealizadas,
		execucao.Observacao,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao registrar execução: " + err.Error()})
		return
	}

	// Retornar o objeto criado com o ID
	id, err := result.LastInsertId()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao obter ID da execução registrada"})
		return
	}
	execucao.IDExecucao = int(id)

	c.JSON(http.StatusCreated, execucao)
}

// GetExecucoes lista todas as execuções de exercícios com base em filtros.
// @Summary Listar execuções de exercícios
// @Description Retorna uma lista de execuções de exercícios, com possibilidade de filtro por aluno, exercício ou plano de treino.
// @Tags Execuções
// @Produce  json
// @Param   id_aluno query int false "Filtrar por ID do Aluno"
// @Param   id_exercicio query int false "Filtrar por ID do Exercício"
// @Param   id_plano_treino query int false "Filtrar por ID do Plano de Treino"
// @Success 200 {array} models.ExecucaoLog
// @Failure 500 {object} map[string]string
// @Router /execucoes [get]
func (h *Handler) GetExecucoes(c *gin.Context) {
	// Base da query
	query := "SELECT id_execucao, id_aluno, id_exercicio, id_plano_treino, data_execucao, peso_realizado, repeticoes_realizadas, series_realizadas, observacao FROM execucoes_log WHERE 1=1"
	args := []interface{}{}

	// Filtro por id_aluno
	if idAlunoStr := c.Query("id_aluno"); idAlunoStr != "" {
		query += " AND id_aluno = ?"
		args = append(args, idAlunoStr)
	}

	// Filtro por id_exercicio
	if idExercicioStr := c.Query("id_exercicio"); idExercicioStr != "" {
		query += " AND id_exercicio = ?"
		args = append(args, idExercicioStr)
	}

	// Filtro por id_plano_treino
	if idPlanoTreinoStr := c.Query("id_plano_treino"); idPlanoTreinoStr != "" {
		query += " AND id_plano_treino = ?"
		args = append(args, idPlanoTreinoStr)
	}

	rows, err := h.DB.Query(query, args...)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao buscar execuções: " + err.Error()})
		return
	}
	defer rows.Close()

	execucoes := []models.ExecucaoLog{}
	for rows.Next() {
		var execucao models.ExecucaoLog
		// Cuidado com o scan de valores nulos (como id_plano_treino)
		var idPlanoTreino sql.NullInt64
		var observacao sql.NullString

		err := rows.Scan(
			&execucao.IDExecucao,
			&execucao.IDAluno,
			&execucao.IDExercicio,
			&idPlanoTreino,
			&execucao.DataExecucao,
			&execucao.PesoRealizado,
			&execucao.RepeticoesRealizadas,
			&execucao.SeriesRealizadas,
			&observacao,
		)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao ler dados da execução: " + err.Error()})
			return
		}

		// Atribui os valores nulos se eles forem válidos
		if idPlanoTreino.Valid {
			idPlanoTreinoInt := int(idPlanoTreino.Int64)
			execucao.IDPlanoTreino = &idPlanoTreinoInt
		}
		if observacao.Valid {
			observacaoStr := observacao.String
			execucao.Observacao = &observacaoStr
		}


		execucoes = append(execucoes, execucao)
	}

	if err = rows.Err(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro após a iteração das execuções: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, execucoes)
}
