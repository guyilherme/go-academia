package handlers

import (
	"database/sql"
	"go-academia-api/internal/models"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// PlanoAlunoDetalhado representa a visão detalhada de um plano atribuído a um aluno.
type PlanoAlunoDetalhado struct {
	IDAtribuicao   int            `json:"id_atribuicao"`
	DataInicio     string         `json:"data_inicio"`
	Status         string         `json:"status"`
	IDPlanoTreino  int            `json:"id_plano_treino"`
	NomePlano      string         `json:"nome_plano"`
	DescricaoPlano sql.NullString `json:"descricao_plano"`
	NomeProfessor  string         `json:"nome_professor"`
}

// GetPlanosDoAluno busca os planos de treino ativos de um aluno com detalhes.
// @Summary Lista planos detalhados de um aluno
// @Description Retorna uma lista de planos de treino atribuídos a um aluno, incluindo detalhes do plano e nome do professor.
// @Tags Alunos
// @Accept  json
// @Produce  json
// @Param   id   path      int  true  "ID do Aluno"
// @Success 200 {object} []PlanoAlunoDetalhado
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Failure 403 {object} map[string]string
// @Failure 500 {object} map[string]string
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
	temPermissao := false
	if userRole == "super_admin" || userID.(int) == alunoID {
		temPermissao = true
	}

	// Se for professor, verificar se o aluno é seu aluno
	if userRole == "professor" {
		var count int
		err := h.DB.QueryRow("SELECT COUNT(1) FROM rel_professor_aluno WHERE id_professor = ? AND id_aluno = ?", userID, alunoID).Scan(&count)
		if err == nil && count > 0 {
			temPermissao = true
		}
	}

	// Se for admin de academia, verificar se o aluno pertence à mesma academia
	if userRole == "admin_academia" {
		var count int
		// Descobrir a academia do admin
		var idAcademiaAdmin int
		err := h.DB.QueryRow("SELECT id_academia FROM usuario_academias WHERE id_usuario = ? AND funcao = 'admin_academia'", userID).Scan(&idAcademiaAdmin)
		if err == nil {
			// Verificar se o aluno está na mesma academia
			err = h.DB.QueryRow("SELECT COUNT(1) FROM usuario_academias WHERE id_usuario = ? AND id_academia = ?", alunoID, idAcademiaAdmin).Scan(&count)
			if err == nil && count > 0 {
				temPermissao = true
			}
		}
	}

	if !temPermissao {
		c.JSON(http.StatusForbidden, gin.H{"error": "Você não tem permissão para ver os planos deste aluno"})
		return
	}

	// Buscar planos no banco de dados
	query := `
		SELECT
			apa.id_atribuicao,
			apa.data_inicio,
			apa.status,
			pt.id_plano_treino,
			pt.nome_plano,
			pt.descricao,
			u.nome_completo AS nome_professor
		FROM
			atribuicoes_plano_aluno apa
		JOIN
			planos_treino pt ON apa.id_plano_treino = pt.id_plano_treino
		JOIN
			usuarios u ON apa.id_professor_atribuiu = u.id_usuario
		WHERE
			apa.id_aluno = ? AND apa.status = 'ativo'`

	rows, err := h.DB.Query(query, alunoID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao buscar planos de treino"})
		return
	}
	defer rows.Close()

	planos := []PlanoAlunoDetalhado{}
	for rows.Next() {
		var plano PlanoAlunoDetalhado
		if err := rows.Scan(
			&plano.IDAtribuicao,
			&plano.DataInicio,
			&plano.Status,
			&plano.IDPlanoTreino,
			&plano.NomePlano,
			&plano.DescricaoPlano,
			&plano.NomeProfessor,
		); err != nil {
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
	temPermissao := false
	if userRole == "super_admin" || userID.(int) == alunoID {
		temPermissao = true
	}

	// Se for professor, verificar se o aluno é seu aluno
	if userRole == "professor" {
		var count int
		err := h.DB.QueryRow("SELECT COUNT(1) FROM rel_professor_aluno WHERE id_professor = ? AND id_aluno = ?", userID, alunoID).Scan(&count)
		if err == nil && count > 0 {
			temPermissao = true
		}
	}

	// Se for admin de academia, verificar se o aluno pertence à mesma academia
	if userRole == "admin_academia" {
		var count int
		// Descobrir a academia do admin
		var idAcademiaAdmin int
		err := h.DB.QueryRow("SELECT id_academia FROM usuario_academias WHERE id_usuario = ? AND funcao = 'admin_academia'", userID).Scan(&idAcademiaAdmin)
		if err == nil {
			// Verificar se o aluno está na mesma academia
			err = h.DB.QueryRow("SELECT COUNT(1) FROM usuario_academias WHERE id_usuario = ? AND id_academia = ?", alunoID, idAcademiaAdmin).Scan(&count)
			if err == nil && count > 0 {
				temPermissao = true
			}
		}
	}

	if !temPermissao {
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
