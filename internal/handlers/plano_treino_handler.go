package handlers

import (
	"database/sql"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"go-academia-api/internal/models"
)

// PlanoTreinoResponse é a estrutura de resposta para um plano de treino completo com seus itens.
type PlanoTreinoResponse struct {
	models.PlanoTreino
	Itens []models.PlanoTreinoItem `json:"itens"`
}

// getUserRoles recupera as funções e academias de um usuário.
func (h *Handler) getUserRoles(userID int) (map[string][]int, error) {
	rows, err := h.DB.Query("SELECT id_academia, funcao FROM usuario_academias WHERE id_usuario = ?", userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	roles := make(map[string][]int)
	for rows.Next() {
		var academiaID int
		var funcao string
		if err := rows.Scan(&academiaID, &funcao); err != nil {
			return nil, err
		}
		roles[funcao] = append(roles[funcao], academiaID)
	}
	return roles, nil
}

// hasRole verifica se o usuário tem uma das funções especificadas.
func (h *Handler) hasRole(userID int, allowedRoles ...string) (bool, error) {
	roles, err := h.getUserRoles(userID)
	if err != nil {
		return false, err
	}

	for _, role := range allowedRoles {
		if _, ok := roles[role]; ok {
			return true, nil
		}
	}
	return false, nil
}

// CreatePlanoTreino cria um novo plano de treino.
func (h *Handler) CreatePlanoTreino(c *gin.Context) {
	userID, _ := c.Get("userID")

	canCreate, err := h.hasRole(userID.(int), "professor", "admin_academia")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao verificar permissões"})
		return
	}
	if !canCreate {
		c.JSON(http.StatusForbidden, gin.H{"error": "Apenas professores ou administradores de academia podem criar planos de treino"})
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

// GetPlanosTreino lista os planos de treino.
func (h *Handler) GetPlanosTreino(c *gin.Context) {
	userID, _ := c.Get("userID")
	userRole, _ := c.Get("userRole")

	// Lógica para super_admin
	if userRole == "super_admin" {
		query := "SELECT id_plano_treino, id_professor_criador, nome_plano, descricao, data_criacao FROM planos_treino"
		args := []interface{}{}

		if academiaIDStr := c.Query("id_academia"); academiaIDStr != "" {
			query = `
				SELECT DISTINCT pt.id_plano_treino, pt.id_professor_criador, pt.nome_plano, pt.descricao, pt.data_criacao
				FROM planos_treino pt
				JOIN usuario_academias ua ON pt.id_professor_criador = ua.id_usuario
				WHERE ua.id_academia = ?`
			args = append(args, academiaIDStr)
		}

		h.executeGetPlanosQuery(c, query, args...)
		return
	}

	// Lógica para professor e admin_academia
	roles, err := h.getUserRoles(userID.(int))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao buscar papéis do usuário"})
		return
	}

	var userAcademias []int
	if academias, ok := roles["professor"]; ok {
		userAcademias = append(userAcademias, academias...)
	}
	if academias, ok := roles["admin_academia"]; ok {
		userAcademias = append(userAcademias, academias...)
	}

	if len(userAcademias) == 0 {
		c.JSON(http.StatusOK, []models.PlanoTreino{})
		return
	}

	// Constrói a query para buscar planos de todas as academias do usuário
	query := `
		SELECT DISTINCT pt.id_plano_treino, pt.id_professor_criador, pt.nome_plano, pt.descricao, pt.data_criacao
		FROM planos_treino pt
		JOIN usuario_academias ua ON pt.id_professor_criador = ua.id_usuario
		WHERE ua.id_academia IN (?` + strings.Repeat(",?", len(userAcademias)-1) + `)`

	args := make([]interface{}, len(userAcademias))
	for i, id := range userAcademias {
		args[i] = id
	}

	h.executeGetPlanosQuery(c, query, args...)
}

// executeGetPlanosQuery executa a query de busca de planos e envia a resposta.
func (h *Handler) executeGetPlanosQuery(c *gin.Context, query string, args ...interface{}) {
	rows, err := h.DB.Query(query, args...)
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

	userID, _ := c.Get("userID")
	userRole, _ := c.Get("userRole")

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

	// Lógica de autorização
	if userRole != "super_admin" {
		roles, err := h.getUserRoles(userID.(int))
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao buscar papéis do usuário"})
			return
		}

		var userAcademias []int
		if academias, ok := roles["professor"]; ok {
			userAcademias = append(userAcademias, academias...)
		}
		if academias, ok := roles["admin_academia"]; ok {
			userAcademias = append(userAcademias, academias...)
		}

		// Verifica se o criador do plano pertence a alguma das academias do usuário
		var criadorAcademiaID int
		err = h.DB.QueryRow("SELECT id_academia FROM usuario_academias WHERE id_usuario = ? LIMIT 1", plano.IDProfessorCriador).Scan(&criadorAcademiaID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao verificar academia do plano"})
			return
		}

		isAllowed := false
		for _, academiaID := range userAcademias {
			if academiaID == criadorAcademiaID {
				isAllowed = true
				break
			}
		}

		if !isAllowed {
			c.JSON(http.StatusForbidden, gin.H{"error": "Você não tem permissão para ver este plano"})
			return
		}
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
	userID, _ := c.Get("userID")
	userRole, _ := c.Get("userRole")

	var atribuicao models.AtribuicaoPlanoAluno
	if err := c.ShouldBindJSON(&atribuicao); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	atribuicao.IDProfessorAtribuiu = userID.(int)

	// Lógica de autorização
	if userRole != "super_admin" {
		roles, err := h.getUserRoles(userID.(int))
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao buscar papéis do usuário"})
			return
		}

		var userAcademias []int
		if academias, ok := roles["professor"]; ok {
			userAcademias = append(userAcademias, academias...)
		}
		if academias, ok := roles["admin_academia"]; ok {
			userAcademias = append(userAcademias, academias...)
		}

		// Verifica a academia do plano que está sendo atribuído
		var planoCreatorID int
		err = h.DB.QueryRow("SELECT id_professor_criador FROM planos_treino WHERE id_plano_treino = ?", atribuicao.IDPlanoTreino).Scan(&planoCreatorID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao verificar o criador do plano"})
			return
		}

		var criadorAcademiaID int
		err = h.DB.QueryRow("SELECT id_academia FROM usuario_academias WHERE id_usuario = ? LIMIT 1", planoCreatorID).Scan(&criadorAcademiaID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao verificar academia do plano"})
			return
		}

		isAllowed := false
		for _, academiaID := range userAcademias {
			if academiaID == criadorAcademiaID {
				isAllowed = true
				break
			}
		}

		if !isAllowed {
			c.JSON(http.StatusForbidden, gin.H{"error": "Você não tem permissão para atribuir este plano"})
			return
		}
	}


	// TODO: Adicionar lógica para verificar se o professor pode atribuir plano a este aluno (rel_professor_aluno)

	_, err := h.DB.Exec("INSERT INTO atribuicoes_plano_aluno (id_plano_treino, id_aluno, id_professor_atribuiu, data_inicio, status) VALUES (?, ?, ?, ?, ?)", atribuicao.IDPlanoTreino, atribuicao.IDAluno, atribuicao.IDProfessorAtribuiu, atribuicao.DataInicio, "ativo")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Falha ao atribuir plano ao aluno"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Plano atribuído com sucesso"})
}
