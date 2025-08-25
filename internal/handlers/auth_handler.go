package handlers

import (
	"database/sql"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"go-academia-api/internal/auth"
	"go-academia-api/internal/models"
)

// Register cria um novo usuário no sistema.
// @Summary Registra um novo usuário
// @Description Cria um novo usuário com nome, e-mail e senha.
// @Tags Autenticação
// @Accept  json
// @Produce  json
// @Param   usuario body models.Usuario true "Dados do Usuário para Registro"
// @Success 201 {object} models.Usuario "Usuário criado com sucesso (sem a senha)"
// @Failure 400 {object} map[string]string "Dados de entrada inválidos"
// @Failure 409 {object} map[string]string "E-mail já cadastrado"
// @Failure 500 {object} map[string]string "Erro interno do servidor"
// @Router /auth/register [post]
func (h *Handler) Register(c *gin.Context) {
	var user models.Usuario
	if err := c.ShouldBindJSON(&user); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Dados de entrada inválidos: " + err.Error()})
		return
	}

	// 1. Validação de campos
	if strings.TrimSpace(user.NomeCompleto) == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "O campo 'nome_completo' é obrigatório."})
		return
	}
	if strings.TrimSpace(user.Email) == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "O campo 'email' é obrigatório."})
		return
	}
	if strings.TrimSpace(user.HashSenha) == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "O campo 'hash_senha' (senha) é obrigatório."})
		return
	}
	// Simplistic email validation
	if !strings.Contains(user.Email, "@") {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Formato de e-mail inválido."})
		return
	}

	// 2. Verificar se o e-mail já existe
	var existingID int
	err := h.DB.QueryRow("SELECT id_usuario FROM usuarios WHERE email = ?", user.Email).Scan(&existingID)
	if err != nil && err != sql.ErrNoRows {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao verificar e-mail existente."})
		return
	}
	if existingID > 0 {
		c.JSON(http.StatusConflict, gin.H{"error": "Este e-mail já está cadastrado."})
		return
	}

	// 3. Hash da senha
	hashedPassword, err := auth.HashPassword(user.HashSenha)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao processar a senha."})
		return
	}
	user.HashSenha = hashedPassword

	// 4. Inserir no banco de dados
	result, err := h.DB.Exec("INSERT INTO usuarios (nome_completo, email, hash_senha) VALUES (?, ?, ?)", user.NomeCompleto, user.Email, user.HashSenha)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao criar usuário."})
		return
	}

	id, err := result.LastInsertId()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao obter o ID do novo usuário."})
		return
	}
	user.ID = int(id)

	// 5. Remover senha do retorno
	user.HashSenha = ""

	c.JSON(http.StatusCreated, user)
}

// Login autentica um usuário e retorna um token JWT.
// @Summary Autentica um usuário
// @Description Autentica um usuário com e-mail e senha e retorna um token JWT com o ID e o Role do usuário.
// @Tags Autenticação
// @Accept  json
// @Produce  json
// @Param   credenciais body models.Usuario true "Credenciais de Login (email e hash_senha/senha)"
// @Success 200 {object} map[string]string "Token JWT"
// @Failure 400 {object} map[string]string "Dados de entrada inválidos"
// @Failure 401 {object} map[string]string "Credenciais inválidas"
// @Failure 500 {object} map[string]string "Erro interno do servidor"
// @Router /auth/login [post]
func (h *Handler) Login(c *gin.Context) {
	var loginRequest struct {
		Email     string `json:"email"`
		HashSenha string `json:"hash_senha"`
	}
	if err := c.ShouldBindJSON(&loginRequest); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Dados de entrada inválidos: " + err.Error()})
		return
	}

	// Validação de campos
	if strings.TrimSpace(loginRequest.Email) == "" || strings.TrimSpace(loginRequest.HashSenha) == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "E-mail e senha são obrigatórios."})
		return
	}

	var storedUser models.Usuario
	query := "SELECT id_usuario, hash_senha, role_global FROM usuarios WHERE email = ?"
	err := h.DB.QueryRow(query, loginRequest.Email).Scan(&storedUser.ID, &storedUser.HashSenha, &storedUser.RoleGlobal)
	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Credenciais inválidas"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao verificar usuário."})
		return
	}

	if !auth.CheckPasswordHash(loginRequest.HashSenha, storedUser.HashSenha) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Credenciais inválidas"})
		return
	}

	token, err := auth.GenerateJWT(storedUser.ID, storedUser.RoleGlobal)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao gerar token de autenticação."})
		return
	}

	c.JSON(http.StatusOK, gin.H{"token": token})
}
