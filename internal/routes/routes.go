package routes

import (
	"database/sql"
	"github.com/gin-gonic/gin"
	"go-academia-api/internal/handlers"
	"go-academia-api/internal/middleware"
)

func ConfigureRoutes(router *gin.Engine, db *sql.DB) {
	// Crie um handler que compartilha a conexão com o banco de dados
	h := &handlers.Handler{DB: db}

	// Rotas de Autenticação (não protegidas)
	authRoutes := router.Group("/auth")
	{
		authRoutes.POST("/register", h.Register)
		authRoutes.POST("/login", h.Login)
	}

	// Rotas da API (protegidas por JWT)
	api := router.Group("/api")
	api.Use(middleware.AuthMiddleware())
	{
		// Rotas de Usuários
		userRoutes := api.Group("/users")
		{
			userRoutes.GET("/me", h.GetMe)
		}

		// Rotas de Academias
		academiaRoutes := api.Group("/academias")
		{
			academiaRoutes.POST("", h.CreateAcademia)
			academiaRoutes.GET("", h.GetAcademias)
			academiaRoutes.GET("/:id", h.GetAcademiaByID)
			academiaRoutes.POST("/:id/vincular", h.VincularUsuarioAcademia)
		}

		// Rotas de Planos de Treino
		planoRoutes := api.Group("/planos")
		{
			planoRoutes.POST("", h.CreatePlanoTreino)
			planoRoutes.GET("", h.GetPlanosTreino)
			planoRoutes.GET("/:id", h.GetPlanoTreinoByID)
			planoRoutes.POST("/:id/atribuir", h.AtribuirPlanoAluno)
		}

		// Rotas de Alunos
		alunoRoutes := api.Group("/alunos")
		{
			alunoRoutes.GET("/:id/planos", h.GetPlanosDoAluno)
			alunoRoutes.GET("/:id/execucoes", h.GetExecucoesDoAluno)
		}

		// Rotas de Execuções
		execucaoRoutes := api.Group("/execucoes")
		{
			execucaoRoutes.POST("", h.CreateExecucao)
			execucaoRoutes.GET("", h.GetExecucoes)
		}
	}

	// Rota de Health Check
	router.GET("/health", h.HealthCheck)

	// Rota Raiz
	router.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "GoGym API",
		})
	})
}
