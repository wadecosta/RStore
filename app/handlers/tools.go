package handlers

import (
	"net/http"
	"log"

	"rstore/models"
	"rstore/middleware"
)

type Tools struct {
	User models.User
}

func (h *Handler) ToolsHandler(w http.ResponseWriter, r *http.Request) {
	if (!middleware.RequireLogin(w, r, h.Session_Manager)) {
		return
	}

	user_id := h.Session_Manager.GetString(r.Context(), "user_id")

	user, err := models.UserLookup(h.DB, user_id)
	if err != nil {
		log.Println(err)
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}

	user.IsLoggedIn = h.Session_Manager.Exists(r.Context(), "user_id")

	var tools Tools

	tools.User = user

	err = h.Templates.ExecuteTemplate(w, "tools.html", tools)
	if err != nil {
		log.Println(err)
		http.Error(w, "Template error", http.StatusInternalServerError)
	}
}
