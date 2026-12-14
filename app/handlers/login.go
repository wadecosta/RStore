package handlers

import (
	"log"
	"errors"
	"strings"
	"net/http"
	"database/sql"

	"golang.org/x/crypto/bcrypt"
)

type LoginPageData struct {
	Error string
}

func (h *Handler) LoginHandler(w http.ResponseWriter, r *http.Request) {
	if h.Session_Manager.Exists(r.Context(), "user_id") {
		http.Redirect(w, r, "/profile", http.StatusSeeOther)
		return
        }

	err := h.Templates.ExecuteTemplate(w, "login.html", nil)
	if err != nil {
		log.Print(err)
		http.Error(w, "Unable to load login page", http.StatusInternalServerError)
		return
	}
}

func (h *Handler) LoginSubmitHandler(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		log.Println("error parsing login form:", err)
		h.Templates.ExecuteTemplate(w, "login.html", LoginPageData{
			Error: "Invalid username or password",
		})
		return
	}

	username := strings.TrimSpace(r.FormValue("username"))
	password := r.FormValue("password")

	var (
		id           string
		passwordHash string
		isActive     bool
	)

	const query = `SELECT
				user_id,
				password_hash,
				is_active
			FROM users
			WHERE username = ?
			LIMIT 1
		`

	err := h.DB.QueryRow(query, username).Scan(
		&id,
		&passwordHash,
		&isActive,
	)

	if errors.Is(err, sql.ErrNoRows) {
		h.Templates.ExecuteTemplate(w, "login.html", LoginPageData{
			Error: "Invalid username or password",
		})
		return
	}

	if err != nil {
		log.Println("Database error during login:", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError,)
		return
	}

	if !isActive {
		h.Templates.ExecuteTemplate(w, "login.html", LoginPageData{
			Error: "Invalid username or password",
		})
		return
	}

	err = bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte(password))

	if err != nil {
		h.Templates.ExecuteTemplate(w, "login.html", LoginPageData{
			Error: "Invalid username or password",
		})
		return
	}

	_, err = h.DB.Exec(
		"UPDATE users SET last_login_at = CURRENT_TIMESTAMP WHERE user_id = ?",
		id,
	)

	if err != nil {
		log.Printf("Unable to update last_login_at: %v", err)
	}

	if err := h.Session_Manager.RenewToken(r.Context()); err != nil {
		log.Println("Session token renewal failed:", err)

		h.Templates.ExecuteTemplate(w, "login.html", LoginPageData{
			Error: "There was a problem logging you in",
		})
		return
	}

	h.Session_Manager.Put(r.Context(), "user_id",id)
	log.Println("Successful login for user ID:", id)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}
