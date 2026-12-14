package handlers

import (
	"database/sql"
	"html/template"

	"github.com/alexedwards/scs/v2"
)

type Handler struct {
	DB		*sql.DB
	Session_Manager	*scs.SessionManager
	Templates	*template.Template
}
