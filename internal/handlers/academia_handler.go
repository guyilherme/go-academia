package handlers

import (
	"database/sql"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"go-academia-api/internal/models"
)

// getRoleGlobal busca a role do usuário no banco de dados.
func (h *Handler) getRoleGlobal(userID int) (string, error) {
	var roleGlobal string
	err := h.DB.QueryRow("SELECT role_global FROM usuarios WHERE id_usuario = ?", userID).Scan(&roleGlobal)
	if err != nil {
		return "", err
	}
	return roleGlobal, nil
}

func (h *Handler) CreateAcademia(c *gin.Context) {
	userID, exists := c.Get("id_usuario")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Usuário não autenticado"})
		return
	}

	role, err := h.getRoleGlobal(userID.(int))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao verificar permissões"})
		return
	}

	if role != "super_admin" {
		c.JSON(http.StatusForbidden, gin.H{"error": "Apenas super_admins podem criar academias"})
		return
	}

	var academia models.Academia
	if err := c.ShouldBindJSON(&academia); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result, err := h.DB.Exec("INSERT INTO academias (nome_fantasia, endereco) VALUES (?, ?)", academia.NomeFantasia, academia.Endereco)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Falha ao criar academia"})
		return
	}

	id, _ := result.LastInsertId()
	academia.ID = int(id)

	c.JSON(http.StatusCreated, academia)
}

func (h *Handler) GetAcademias(c *gin.Context) {
	rows, err := h.DB.Query("SELECT id_academia, nome_fantasia, endereco, data_criacao FROM academias")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Falha ao buscar academias"})
		return
	}
	defer rows.Close()

	academias := []models.Academia{}
	for rows.Next() {
		var academia models.Academia
		if err := rows.Scan(&academia.ID, &academia.NomeFantasia, &academia.Endereco, &academia.DataCriacao); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Falha ao ler dados da academia"})
			return
		}
		academias = append(academias, academia)
	}

	c.JSON(http.StatusOK, academias)
}

func (h *Handler) GetAcademiaByID(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID inválido"})
		return
	}

	var academia models.Academia
	err = h.DB.QueryRow("SELECT id_academia, nome_fantasia, endereco, data_criacao FROM academias WHERE id_academia = ?", id).Scan(&academia.ID, &academia.NomeFantasia, &academia.Endereco, &academia.DataCriacao)
	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "Academia não encontrada"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Falha ao buscar academia"})
		return
	}

	c.JSON(http.StatusOK, academia)
}

// VincularUsuarioAcademia vincula um usuário a uma academia com uma função específica.
// @Summary Vincula usuário a uma academia
// @Description Vincula um usuário a uma academia. Requer permissão de super_admin ou admin da academia.
// @Tags Academias
// @Accept  json
// @Produce  json
// @Param   id   path      int  true  "ID da Academia"
// @Param   vinculo body models.UsuarioAcademia true "Dados do Vínculo (IDUsuario e Funcao)"
// @Success 201 {object} models.UsuarioAcademia
// @Failure 400 {object} map[string]string "Dados inválidos"
// @Failure 401 {object} map[string]string "Usuário não autenticado"
// @Failure 403 {object} map[string]string "Acesso negado"
// @Failure 404 {object} map[string]string "Academia ou usuário não encontrado"
// @Failure 409 {object} map[string]string "Vínculo já existente"
// @Failure 500 {object} map[string]string "Erro interno do servidor"
// @Router /academias/{id}/vincular [post]
func (h *Handler) VincularUsuarioAcademia(c *gin.Context) {
	// 1. Extrair ID da Academia da URL
	academiaID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID da academia inválido"})
		return
	}

	// 2. Extrair dados do corpo da requisição
	var vinculoRequest struct {
		IDUsuario int    `json:"id_usuario"`
		Funcao    string `json:"funcao"`
	}
	if err := c.ShouldBindJSON(&vinculoRequest); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Dados do vínculo inválidos: " + err.Error()})
		return
	}

	// 3. Extrair informações do usuário autenticado
	autenticadoID, _ := c.Get("userID")
	autenticadoRoleGlobal, _ := c.Get("userRole")

	// 4. Lógica de Autorização
	isSuperAdmin := autenticadoRoleGlobal == "super_admin"
	isAllowed := isSuperAdmin

	if !isSuperAdmin {
		var funcaoNaAcademia string
		query := "SELECT funcao FROM usuario_academias WHERE id_usuario = ? AND id_academia = ?"
		err := h.DB.QueryRow(query, autenticadoID, academiaID).Scan(&funcaoNaAcademia)
		if err == nil && funcaoNaAcademia == "admin_academia" {
			isAllowed = true
		}
	}

	if !isAllowed {
		c.JSON(http.StatusForbidden, gin.H{"error": "Acesso negado. Você não tem permissão para vincular usuários a esta academia."})
		return
	}

	// 5. Validação
	// Validar Função
	funcao := vinculoRequest.Funcao
	if funcao != "aluno" && funcao != "professor" && funcao != "admin_academia" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Função inválida. Use 'aluno', 'professor' ou 'admin_academia'."})
		return
	}

	// Validar se o usuário a ser vinculado existe
	var targetUserID int
	err = h.DB.QueryRow("SELECT id_usuario FROM usuarios WHERE id_usuario = ?", vinculoRequest.IDUsuario).Scan(&targetUserID)
	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "Usuário a ser vinculado não encontrado."})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao verificar usuário."})
		return
	}

	// Validar se o vínculo já existe
	var count int
	query := "SELECT COUNT(*) FROM usuario_academias WHERE id_usuario = ? AND id_academia = ? AND funcao = ?"
	err = h.DB.QueryRow(query, vinculoRequest.IDUsuario, academiaID, funcao).Scan(&count)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao verificar vínculo existente."})
		return
	}
	if count > 0 {
		c.JSON(http.StatusConflict, gin.H{"error": "Este usuário já possui esta função nesta academia."})
		return
	}

	// 6. Inserir no banco de dados
	insertQuery := "INSERT INTO usuario_academias (id_usuario, id_academia, funcao) VALUES (?, ?, ?)"
	_, err = h.DB.Exec(insertQuery, vinculoRequest.IDUsuario, academiaID, funcao)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Falha ao vincular usuário à academia: " + err.Error()})
		return
	}

	// 7. Retornar resposta de sucesso
	response := models.UsuarioAcademia{
		IDUsuario:  vinculoRequest.IDUsuario,
		IDAcademia: academiaID,
		Funcao:     funcao,
	}

	c.JSON(http.StatusCreated, response)
}
