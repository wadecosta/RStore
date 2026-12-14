package handlers

import (
	"log"
	"net/http"
)

func (h *Handler) LogoutHandler(w http.ResponseWriter, r *http.Request) {
	err := h.Session_Manager.Destroy(r.Context())
	if (err != nil) {
		log.Println("Session destruction error:", err)
	}
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}
