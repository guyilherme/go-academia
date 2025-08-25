package handlers

import (
	"database/sql"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"go-academia-api/internal/models"
)

// PlanoTreinoResponse é a estrutura de resposta para um plano de treino completo com seus itens.
type PlanoTreinoResponse struct {
	models.PlanoTreino
	Itens []models.PlanoTreinoItem `json:"itens"`
}

// isProfessor verifica se o usuário tem a função de "professor" em qualquer academia.
func (h *Handler) isProfessor(userID int) (bool, error) {
	var count int
	err := h.DB.QueryRow("SELECT COUNT(*) FROM usuario_academias WHERE id_usuario = ? AND funcao = 'professor'", userID).Scan(&count)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

// CreatePlanoTreino cria um novo plano de treino.
func (h *Handler) CreatePlanoTreino(c *gin.Context) {
	userID, _ := c.Get("id_usuario")

	isProf, err := h.isProfessor(userID.(int))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao verificar permissões"})
		return
	}
	if !isProf {
		c.JSON(http.StatusForbidden, gin.H{"error": "Apenas professores podem criar planos de treino"})
		return
	}

	var plano models.PlanoTreino
	if err := c.ShouldBindJSON(&plano); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	plano.IDProfessorCriador = userID.(int)

	result, err := h.DB.Exec("INSERT INTO planos_treino (id_professor_criador, nome_plano, descricao) VALUES (?, ?, ?)", plano.IDProfessorCriador, plano.NomePlano, plano.Descricao)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Falha ao criar plano de treino"})
		return
	}

	id, _ := result.LastInsertId()
	plano.ID = int(id)

	c.JSON(http.StatusCreated, plano)
}

// GetPlanosTreino lista os planos de treino do professor logado.
func (h *Handler) GetPlanosTreino(c *gin.Context) {
	userID, _ := c.Get("id_usuario")

	rows, err := h.DB.Query("SELECT id_plano_treino, id_professor_criador, nome_plano, descricao, data_criacao FROM planos_treino WHERE id_professor_criador = ?", userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Falha ao buscar planos de treino"})
		return
	}
	defer rows.Close()

	planos := []models.PlanoTreino{}
	for rows.Next() {
		var plano models.PlanoTreino
		if err := rows.Scan(&plano.ID, &plano.IDProfessorCriador, &plano.NomePlano, &plano.Descricao, &plano.DataCriacao); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Falha ao ler dados do plano"})
			return
		}
		planos = append(planos, plano)
	}

	c.JSON(http.StatusOK, planos)
}

// GetPlanoTreinoByID busca um plano de treino específico e seus itens.
func (h *Handler) GetPlanoTreinoByID(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID inválido"})
		return
	}

	// Busca os dados do plano de treino
	var plano models.PlanoTreino
	err = h.DB.QueryRow("SELECT id_plano_treino, id_professor_criador, nome_plano, descricao, data_criacao FROM planos_treino WHERE id_plano_treino = ?", id).Scan(&plano.ID, &plano.IDProfessorCriador, &plano.NomePlano, &plano.Descricao, &plano.DataCriacao)
	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "Plano de treino não encontrado"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Falha ao buscar plano de treino"})
		return
	}

	// Busca os itens (exercícios) do plano de treino
	rows, err := h.DB.Query("SELECT id_plano_treino_item, id_plano_treino, id_exercicio, ordem, series_sugeridas, repeticoes_sugeridas, peso_sugerido, descanso_sugerido_segundos FROM plano_treino_itens WHERE id_plano_treino = ? ORDER BY ordem ASC", id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Falha ao buscar itens do plano de treino"})
		return
	}
	defer rows.Close()

	var itens []models.PlanoTreinoItem
	for rows.Next() {
		var item models.PlanoTreinoItem
		if err := rows.Scan(&item.IDPlanoTreinoItem, &item.IDPlanoTreino, &item.IDExercicio, &item.Ordem, &item.SeriesSugeridas, &item.RepeticoesSugeridas, &item.PesoSugerido, &item.DescansoSugeridoSegundos); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Falha ao ler item do plano de treino"})
			return
		}
		itens = append(itens, item)
	}

	// Monta a resposta completa
	resposta := PlanoTreinoResponse{
		PlanoTreino: plano,
		Itens:       itens,
	}

	c.JSON(http.StatusOK, resposta)
}

// AtribuirPlanoAluno atribui um plano de treino a um aluno.
func (h *Handler) AtribuirPlanoAluno(c *gin.Context) {
	userID, _ := c.Get("id_usuario")

	isProf, err := h.isProfessor(userID.(int))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao verificar permissões"})
		return
	}
	if !isProf {
		c.JSON(http.StatusForbidden, gin.H{"error": "Apenas professores podem atribuir planos"})
		return
	}

	var atribuicao models.AtribuicaoPlanoAluno
	if err := c.ShouldBindJSON(&atribuicao); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	atribuicao.IDProfessorAtribuiu = userID.(int)

	// TODO: Adicionar lógica para verificar se o professor pode atribuir plano a este aluno (rel_professor_aluno)

	_, err = h.DB.Exec("INSERT INTO atribuicoes_plano_aluno (id_plano_treino, id_aluno, id_professor_atribuiu, data_inicio, status) VALUES (?, ?, ?, ?, ?)", atribuicao.IDPlanoTreino, atribuicao.IDAluno, atribuicao.IDProfessorAtribuiu, atribuicao.DataInicio, "ativo")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Falha ao atribuir plano ao aluno"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Plano atribuído com sucesso"})
}
