package handlers

import (
	"net/http"
)

func (h *Handler) HomeHandler(w http.ResponseWriter, r *http.Request){
	/* If the path isn't exactly "/", return a 404 instead of the home page */
	if (r.URL.Path != "/") {
		http.NotFound(w,r)
		return
	}

	if h.Session_Manager.Exists(r.Context(), "user_id"){
		http.Redirect(w, r, "/dashboard", http.StatusSeeOther)
		return
	}

	http.Redirect(w, r, "/login", http.StatusSeeOther)
}
