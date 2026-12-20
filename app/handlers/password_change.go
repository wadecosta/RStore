package handlers

import (
	"context"
	"database/sql"
	"errors"
	"time"
	"log"
	"net/http"

	"golang.org/x/crypto/bcrypt"
)

var (
	Err_Invalid_Password = errors.New("Current password is incorrect.")
	Err_User_Not_Found = errors.New("User not found.")
)

func (h *Handler) UserPasswordChangeHandler(w http.ResponseWriter, r *http.Request) {
	if !h.Session_Manager.Exists(r.Context(), "user_id") {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	flash := h.Session_Manager.PopString(r.Context(), "flash")

	data := map[string]interface{} {
		"Flash" : flash,
	}

	err := h.Templates.ExecuteTemplate(w, "user_password_change.html", data)
	if err != nil {
		log.Print(err)
		http.Error(w, "Unable to load login page", http.StatusInternalServerError)
		return
	}
}

func (h *Handler) UserPasswordChangeSubmitHandler(w http.ResponseWriter, r *http.Request) {
	if !h.Session_Manager.Exists(r.Context(), "user_id") {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	if err := r.ParseForm(); err != nil {
		log.Println("Error parsing Password Change form:", err)
		return
	}

	user_id := h.Session_Manager.GetString(r.Context(), "user_id")

	password_current := r.FormValue("password-current")
	password_new := r.FormValue("password-new")

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	// 1. Fetch the user's existing password hash from the database
	var hash_current string
	err := h.DB.QueryRowContext(ctx, "SELECT password_hash FROM users WHERE user_id = ?", user_id).Scan(&hash_current)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			log.Println(Err_User_Not_Found)
			return
		}
		log.Println("Failed to fetch user: %w", err)
		return
	}

	// 2. Verify the current password matches the stored hash
	if err := bcrypt.CompareHashAndPassword([]byte(hash_current), []byte(password_current)); err != nil {
		log.Println(Err_Invalid_Password)
		h.Session_Manager.Put(r.Context(), "flash", "Current password is incorrect!")
		http.Redirect(w, r, "/account-edit-password", http.StatusSeeOther)
		return
	}

	// 3. Hash the new password (cost 12 is a good modern balance of security and speed)
	hash_new, err := bcrypt.GenerateFromPassword([]byte(password_new), 12)
	if err != nil {
		log.Println("Failed to hash new password: %w", err)
		return
	}

	// 4. Update the database with the new hash
	_, err = h.DB.ExecContext(ctx, "UPDATE users SET password_hash = ? WHERE user_id = ?", string(hash_new), user_id)
	if err != nil {
		log.Println("Failed to update password: %w", err)
	}

	err = h.Session_Manager.Destroy(r.Context())
	if err != nil {
		log.Println("Session destruction error:", err)
	}

	http.Redirect(w, r, "/login", http.StatusSeeOther)
}
