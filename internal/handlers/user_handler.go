package handlers

import (
	"database/sql"
	"net/http"

	"github.com/gin-gonic/gin"
	"go-academia-api/internal/models"
)

// GetMe retorna os detalhes do usuário autenticado.
// @Summary Detalhes do usuário logado
// @Description Retorna as informações do usuário correspondente ao token JWT enviado.
// @Tags Usuários
// @Produce  json
// @Success 200 {object} models.Usuario
// @Failure 401 {object} map[string]string "Usuário não autenticado"
// @Failure 404 {object} map[string]string "Usuário não encontrado"
// @Router /users/me [get]
func (h *Handler) GetMe(c *gin.Context) {
	userID, exists := c.Get("userID") // Corrigido de "id_usuario" para "userID"
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "ID do usuário não encontrado no contexto"})
		return
	}

	var user models.Usuario
	query := "SELECT id_usuario, nome_completo, email, data_criacao, role_global FROM usuarios WHERE id_usuario = ?"
	err := h.DB.QueryRow(query, userID).Scan(&user.ID, &user.NomeCompleto, &user.Email, &user.DataCriacao, &user.RoleGlobal)
	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "Usuário não encontrado"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao buscar usuário"})
		return
	}

	// Garante que a senha nunca seja enviada na resposta
	user.HashSenha = ""

	c.JSON(http.StatusOK, user)
}
