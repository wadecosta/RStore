package handlers

import (
	"errors"
	"net/http"
	"log"
	"strings"

	"github.com/go-sql-driver/mysql"
	
	"rstore/utils"
)

func (h *Handler) UserEditHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	/* Get and normalize form values */
	username := strings.TrimSpace(r.FormValue("username"))
	email := strings.ToLower(strings.TrimSpace(r.FormValue("email")))

	/* Validate username */
	if err := utils.ValidateUsername(username); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	/* Validate email */
	if err := utils.ValidateEmail(email); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	/*
		Get the public ULID from the session.

		This is users.user_id (CHAR(26)),
		not the internal numeric users.id.
	*/
	userID := h.Session_Manager.GetString(r.Context(), "user_id")

	if userID == "" {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	const stmt = `
		UPDATE users
		SET
			username = ?,
			email = ?
		WHERE
			user_id = ?
	`

	_, err := h.DB.Exec(
		stmt,
		username,
		email,
		userID,
	)

	if err != nil {
		var mysqlErr *mysql.MySQLError

		if errors.As(err, &mysqlErr) && mysqlErr.Number == 1062 {

			/* Identify which unique constraint was violated */
			switch {
			case strings.Contains(mysqlErr.Message, "uq_users_username"):
				http.Error(
					w,
					"Username is already taken",
					http.StatusConflict,
				)
				return

			case strings.Contains(mysqlErr.Message, "uq_users_email"):
				http.Error(
					w,
					"Email is already registered",
					http.StatusConflict,
				)
				return

			default:
				http.Error(
					w,
					"Username or email is already in use",
					http.StatusConflict,
				)
				return
			}
		}

		log.Println("Error updating user details:", err)

		http.Error(
			w,
			"Unable to update user details",
			http.StatusInternalServerError,
		)
		return
	}
	http.Redirect(w, r, "/profile", http.StatusSeeOther)
}
