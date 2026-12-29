package handlers

import (
	"log"
	"strings"
	"net/http"

	"github.com/oklog/ulid/v2"
	"github.com/go-sql-driver/mysql"
)

func (h *Handler) VendorAddHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	/* read form values */
	name := strings.TrimSpace(r.FormValue("name"))
	phone := strings.TrimSpace(r.FormValue("phone_number"))
	email := strings.TrimSpace(r.FormValue("email"))

	/* checkbox returns "on" if checked, ""if unchecked */
	auto_debit := r.FormValue("auto_debit") == "on"

	/* basic validation */
	if name == "" {
		http.Error(w, "Vendor name is required", http.StatusBadRequest)
		return
	}

	if phone == "" {
		http.Error(w, "Phone number is required", http.StatusBadRequest)
		return
	}

	if email == "" {
		http.Error(w, "Email is required", http.StatusBadRequest)
		return
	}

	/* Generate public ULID */
	vendor_ID := ulid.Make().String()

	stmt := `
		INSERT INTO vendors
			(vendor_id, name, phone_number, email, auto_debit, to_delete)
		VALUES
			(?, ?, ?, ?, ?, 0)
		`
	
	_, err := h.DB.Exec(stmt, vendor_ID, name, phone, email, auto_debit)
	if err != nil {
		if mysqlErr, ok := err.(*mysql.MySQLError); ok && mysqlErr.Number == 1062 {
			http.Error(w, "Vendor already exists", http.StatusConflict)
			return
		}

		log.Println(err)
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/dashboard", http.StatusSeeOther)
}

func (h *Handler) VendorEditHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	id := r.FormValue("id")
	name := strings.TrimSpace(r.FormValue("name"))
	phone := strings.TrimSpace(r.FormValue("phone_number"))
	email := strings.TrimSpace(r.FormValue("email"))

	auto_debit := r.FormValue("auto_debit") == "on"

	if id == "" || name == "" || email == "" {
		http.Error(w, "Missing required fields", http.StatusBadRequest)
		return
	}

	stmt := `
		UPDATE vendors
		SET
			name=?,
			phone_number=?,
			email=?,
			auto_debit=?
		WHERE vendor_id=?
		`
	
	_, err := h.DB.Exec(
		stmt,
		name,
		phone,
		email,
		auto_debit,
		id,
	)

	if err != nil {
		log.Println(err)
		http.Error(w, "Unable to update vendor", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/dashboard", http.StatusSeeOther)
}

func (h *Handler) VendorDeleteHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	id := r.FormValue("id")

	if id == "" {
		http.Error(w, "Missing vendor ID", http.StatusBadRequest)
		return
	}
	
	_, err := h.DB.Exec(
		"UPDATE vendors SET to_delete=1 WHERE vendor_id=?",
		id,
	)

	if err != nil {
		log.Println(err)
		http.Error(w, "Unable to delete vendor", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/dashboard", http.StatusSeeOther)
}
