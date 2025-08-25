package handlers

import (
	"go-academia-api/internal/models"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// GetPlanosDoAluno busca os planos de treino ativos de um aluno.
// @Summary Lista planos de um aluno
// @Description Retorna uma lista de planos de treino atribuídos a um aluno específico.
// @Tags Alunos
// @Accept  json
// @Produce  json
// @Param   id   path      int  true  "ID do Aluno"
// @Success 200 {object} []models.AtribuicaoPlanoAluno
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Failure 403 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Router /alunos/{id}/planos [get]
func (h *Handler) GetPlanosDoAluno(c *gin.Context) {
	alunoID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID de aluno inválido"})
		return
	}

	// Extrair informações do usuário autenticado (do middleware)
	userID, _ := c.Get("userID")
	userRole, _ := c.Get("userRole")

	// Lógica de Autorização
	// Um aluno só pode ver seus próprios planos, a menos que seja um super_admin.
	if userRole != "super_admin" && userID.(int) != alunoID {
		// TODO: Adicionar lógica para professores e admins de academia
		c.JSON(http.StatusForbidden, gin.H{"error": "Você não tem permissão para ver os planos deste aluno"})
		return
	}

	// Buscar planos no banco de dados
	query := `SELECT id_atribuicao, id_plano_treino, id_aluno, id_professor_atribuiu, data_inicio, status 
			 FROM atribuicoes_plano_aluno WHERE id_aluno = ? AND status = 'ativo'`

	rows, err := h.DB.Query(query, alunoID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao buscar planos de treino"})
		return
	}
	defer rows.Close()

	planos := []models.AtribuicaoPlanoAluno{}
	for rows.Next() {
		var plano models.AtribuicaoPlanoAluno
		if err := rows.Scan(&plano.IDAtribuicao, &plano.IDPlanoTreino, &plano.IDAluno, &plano.IDProfessorAtribuiu, &plano.DataInicio, &plano.Status); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao ler dados do plano de treino"})
			return
		}
		planos = append(planos, plano)
	}

	if err = rows.Err(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro nas linhas da consulta de planos"})
		return
	}

	c.JSON(http.StatusOK, planos)
}

// GetExecucoesDoAluno busca o histórico de execuções de um aluno.
// @Summary Histórico de execuções
// @Description Retorna o histórico de treinos executados por um aluno.
// @Tags Alunos
// @Accept  json
// @Produce  json
// @Param   id   path      int  true  "ID do Aluno"
// @Success 200 {object} []models.ExecucaoLog
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Failure 403 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /alunos/{id}/execucoes [get]
func (h *Handler) GetExecucoesDoAluno(c *gin.Context) {
	alunoID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID de aluno inválido"})
		return
	}

	// Extrair informações do usuário autenticado (do middleware)
	userID, _ := c.Get("userID")
	userRole, _ := c.Get("userRole")

	// Lógica de Autorização
	// Um aluno só pode ver seu próprio histórico, a menos que seja um super_admin.
	if userRole != "super_admin" && userID.(int) != alunoID {
		// TODO: Adicionar lógica para professores e admins de academia
		c.JSON(http.StatusForbidden, gin.H{"error": "Você não tem permissão para ver o histórico deste aluno"})
		return
	}

	// Buscar execuções no banco de dados
	query := `SELECT id_execucao, id_aluno, id_exercicio, id_plano_treino, data_execucao, 
					 peso_realizado, repeticoes_realizadas, series_realizadas, observacao
			  FROM execucoes_log WHERE id_aluno = ? ORDER BY data_execucao DESC`

	rows, err := h.DB.Query(query, alunoID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao buscar histórico de execuções"})
		return
	}
	defer rows.Close()

	execucoes := []models.ExecucaoLog{}
	for rows.Next() {
		var execucao models.ExecucaoLog
		if err := rows.Scan(
			&execucao.IDExecucao,
			&execucao.IDAluno,
			&execucao.IDExercicio,
			&execucao.IDPlanoTreino,
			&execucao.DataExecucao,
			&execucao.PesoRealizado,
			&execucao.RepeticoesRealizadas,
			&execucao.SeriesRealizadas,
			&execucao.Observacao,
		); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao ler dados de execução"})
			return
		}
		execucoes = append(execucoes, execucao)
	}

	if err = rows.Err(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro nas linhas da consulta de execuções"})
		return
	}

	c.JSON(http.StatusOK, execucoes)
}
