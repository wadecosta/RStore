package handlers

import (
	"log"
	"net/http"

	"rstore/middleware"
	"rstore/models"
)

func (h *Handler) ProfileHandler(w http.ResponseWriter, r *http.Request) {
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

	var profile models.Profile

	profile.User = user

	profile.Notes = []models.Note{}
	func() {
		stmt := `SELECT id, note, time_updated FROM notes WHERE (user_id=? AND to_delete=0)`
		rows, err := h.DB.Query(stmt, user_id)
		if err != nil {
			log.Println("Error loading notes:", err)
			return
		}
		defer rows.Close()

		idx := 0

		for rows.Next() {
			var n models.Note
			if err := rows.Scan(&n.ID, &n.Message, &n.Time_Updated); err != nil {
				log.Println("Error scanning note:", err)
				continue
			}
			n.Dash_ID = idx
			profile.Notes = append(profile.Notes, n)
			idx++
		}
	}()

	err = h.Templates.ExecuteTemplate(w, "profile.html", profile)
	if err != nil {
		log.Println(err)
		http.Error(w, "Template error", http.StatusInternalServerError)
	}
}
