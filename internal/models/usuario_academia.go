package models

type UsuarioAcademia struct {
	IDUsuario  int    `json:"id_usuario" db:"id_usuario"`
	IDAcademia int    `json:"id_academia" db:"id_academia"`
	Funcao     string `json:"funcao" db:"funcao"`
}
