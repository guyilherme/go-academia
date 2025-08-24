package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"go-academia-api/internal/database"
	"go-academia-api/internal/models"
)

func GetMe(c *gin.Context) {
	userID, exists := c.Get("id_usuario")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User ID not found in context"})
		return
	}

	db, err := database.Connect()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to connect to database"})
		return
	}
	defer db.Close()

	var user models.Usuario
	err = db.QueryRow("SELECT id_usuario, nome_completo, email, data_criacao, role_global FROM usuarios WHERE id_usuario = ?", userID).Scan(&user.ID, &user.NomeCompleto, &user.Email, &user.DataCriacao, &user.RoleGlobal)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	c.JSON(http.StatusOK, user)
}
