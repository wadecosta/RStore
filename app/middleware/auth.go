package middleware

import (
	"net/http"

	"github.com/alexedwards/scs/v2"
)

func RequireLogin(w http.ResponseWriter, r *http.Request, sessionManager *scs.SessionManager) bool {
	if !sessionManager.Exists(r.Context(), "user_id") {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return false
	}
	return true
}
