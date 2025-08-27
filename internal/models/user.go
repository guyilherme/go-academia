package models

import "time"

type Usuario struct {
	ID           int       `json:"id_usuario" db:"id_usuario"`
	NomeCompleto string    `json:"nome_completo" db:"nome_completo"`
	Email        string    `json:"email" db:"email"`
	HashSenha    string    `json:"senha" db:"hash_senha"`
	DataCriacao  time.Time `json:"data_criacao" db:"data_criacao"`
	RoleGlobal   string    `json:"role_global" db:"role_global"`
}
