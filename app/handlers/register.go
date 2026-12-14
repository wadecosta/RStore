package handlers

import (
	"log"
	"strings"
	"errors"
	"net/http"

	"rstore/utils"

	"golang.org/x/crypto/bcrypt"
	"github.com/go-sql-driver/mysql"
	"github.com/oklog/ulid/v2"

)

func (h *Handler) RegisterHandler(w http.ResponseWriter, r *http.Request) {
	if h.Session_Manager.Exists(r.Context(), "user_id") {
		http.Redirect(w, r, "/profile", http.StatusSeeOther)
		return
	}

	err := h.Templates.ExecuteTemplate(w, "register.html", nil)
	if err != nil {
		log.Print(err)
	}
}

func (h *Handler) RegisterSubmitHandler(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		log.Println("Error parsing registration form:", err)
		h.Templates.ExecuteTemplate(
			w,
			"register.html",
			"There was a problem registering this account",
		)
		return
	}

	/* Get and normalize form values */
	username := strings.TrimSpace(r.FormValue("username"))
	email := strings.ToLower(strings.TrimSpace(r.FormValue("email")))
	password := r.FormValue("password")

	/* Validate username */
	if err := utils.ValidateUsername(username); err != nil {
		h.Templates.ExecuteTemplate(w, "register.html", err.Error())
		return
	}

	/* Validate email */
	if err := utils.ValidateEmail(email); err != nil {
		h.Templates.ExecuteTemplate(w, "register.html", err.Error())
		return
	}

	/* Check whether username already exists */
	var exists bool

	err := h.DB.QueryRow(
		"SELECT EXISTS(SELECT 1 FROM users WHERE username = ?)",
		username,
	).Scan(&exists)

	if err != nil {
		log.Println("Error checking username:", err)
		h.Templates.ExecuteTemplate(
			w,
			"register.html",
			"There was a problem registering this account",
		)
		return
	}

	if exists {
		h.Templates.ExecuteTemplate(
			w,
			"register.html",
			"Username is already taken",
		)
		return
	}

	/* Check whether email already exists */
	err = h.DB.QueryRow(
		"SELECT EXISTS(SELECT 1 FROM users WHERE email = ?)",
		email,
	).Scan(&exists)

	if err != nil {
		log.Println("Error checking email:", err)
		h.Templates.ExecuteTemplate(
			w,
			"register.html",
			"There was a problem registering this account",
		)
		return
	}

	if exists {
		h.Templates.ExecuteTemplate(
			w,
			"register.html",
			"Email is already registered",
		)
		return
	}

	/* Create password hash */
	passwordHash, err := bcrypt.GenerateFromPassword(
		[]byte(password),
		bcrypt.DefaultCost,
	)

	if err != nil {
		log.Println("bcrypt error:", err)
		h.Templates.ExecuteTemplate(
			w,
			"register.html",
			"There was a problem registering this account",
		)
		return
	}

	/* Generate public ULID */
	publicUserID := ulid.Make().String()

	/*
		Insert new user.

		id is generated automatically by MariaDB.
		user_id is the public ULID.
	*/
	const stmt = `
		INSERT INTO users (
			user_id,
			username,
			password_hash,
			email,
			is_admin
		)
		VALUES (?, ?, ?, ?, FALSE)
	`

	result, err := h.DB.Exec(
		stmt,
		publicUserID,
		username,
		passwordHash,
		email,
	)

	if err != nil {
		var mysqlErr *mysql.MySQLError

		if errors.As(err, &mysqlErr) && mysqlErr.Number == 1062 {
			switch {
			case strings.Contains(mysqlErr.Message, "uq_users_username"):
				h.Templates.ExecuteTemplate(
					w,
					"register.html",
					"Username is already taken",
				)
				return

			case strings.Contains(mysqlErr.Message, "uq_users_email"):
				h.Templates.ExecuteTemplate(
					w,
					"register.html",
					"Email is already registered",
				)
				return

			case strings.Contains(mysqlErr.Message, "uq_users_user_id"):
				/*
					Extremely unlikely with ULIDs, but retrying would
					be another reasonable strategy here.
				*/
				log.Println("ULID collision:", err)

				h.Templates.ExecuteTemplate(
					w,
					"register.html",
					"There was a problem registering this account. Please try again.",
				)
				return
			}
		}

		log.Println("Error inserting new user:", err)

		h.Templates.ExecuteTemplate(
			w,
			"register.html",
			"There was a problem registering this account",
		)
		return
	}

	/* Get internal database ID */
	internal_user_ID, err := result.LastInsertId()
	if err != nil {
		log.Println("Error getting new user ID:", err)
		h.Templates.ExecuteTemplate(
			w,
			"register.html",
			"There was a problem registering this account",
		)
		return
	}

	/* Create authenticated session */
	if err := h.Session_Manager.RenewToken(r.Context()); err != nil {
		log.Println("Session token renewal failed:", err)
		h.Templates.ExecuteTemplate(
			w,
			"register.html",
			"There was a problem creating your session",
		)
		return
	}

	var user_id string
	err = h.DB.QueryRow("SELECT user_id FROM users WHERE id = ?", internal_user_ID).Scan(&user_id)
	if err != nil {
		log.Fatal(err)
	}

	h.Session_Manager.Put(
		r.Context(),
		"user_id",
		user_id,
	)

	http.Redirect(w, r, "/", http.StatusSeeOther)
}
