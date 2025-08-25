package handlers

import (
	"database/sql"
	"github.com/gin-gonic/gin"
	"net/http"
)

// Handler é uma struct que detém a conexão com o banco de dados
// para que possa ser compartilhada entre os manipuladores de rotas.
type Handler struct {
	DB *sql.DB
}

// HealthCheck verifica a saúde da conexão com o banco de dados.
func (h *Handler) HealthCheck(c *gin.Context) {
	err := h.DB.Ping()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status": "unhealthy",
			"error":  err.Error(),
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"status": "healthy",
	})
}
