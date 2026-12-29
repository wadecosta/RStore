package handlers

import (
	"log"
	"strings"
	"net/http"

	"github.com/go-sql-driver/mysql"
	"github.com/oklog/ulid/v2"
)

func (h *Handler) ShipperAddHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	/* read form values */
	name := strings.TrimSpace(r.FormValue("name"))
	phone := strings.TrimSpace(r.FormValue("phone_number"))
	email := strings.TrimSpace(r.FormValue("email"))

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

	/* Generate public UUID */
	shipper_id := ulid.Make().String()

	stmt := `
		INSERT INTO shippers
			(shipper_id, name, phone_number, email, to_delete)
		VALUES
			(?, ?, ?, ?, 0)
		`
	_, err := h.DB.Exec(stmt, shipper_id, name, phone, email)
	if err != nil {
		if mysqlErr, ok := err.(*mysql.MySQLError); ok && mysqlErr.Number == 1062 {
			http.Error(w, "Shipper already exists", http.StatusConflict)
			return
		}

		log.Println(err)
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/dashboard", http.StatusSeeOther)
}

func (h *Handler) ShipperEditHandler(w http.ResponseWriter, r *http.Request) {
        if r.Method != http.MethodPost {
                http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
                return
        }

        id := r.FormValue("id")
        name := strings.TrimSpace(r.FormValue("name"))
        phone := strings.TrimSpace(r.FormValue("phone_number"))
        email := strings.TrimSpace(r.FormValue("email"))

        if id == "" || name == "" || email == "" {
                http.Error(w, "Missing required fields", http.StatusBadRequest)
                return
        }

        stmt := `
                UPDATE shippers
                SET
                        name=?,
                        phone_number=?,
                        email=?
                WHERE shipper_id=?
                `

        _, err := h.DB.Exec(
                stmt,
                name,
                phone,
                email,
                id,
        )

        if err != nil {
                log.Println(err)
                http.Error(w, "Unable to update vendor", http.StatusInternalServerError)
                return
        }
        http.Redirect(w, r, "/dashboard", http.StatusSeeOther)
}

func (h *Handler) ShipperDeleteHandler(w http.ResponseWriter, r *http.Request) {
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
		"UPDATE shippers SET to_delete=1 WHERE shipper_id=?",
		id,
	)

	if err != nil {
		log.Println(err)
		http.Error(w, "Unable to delete shipper", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/dashboard", http.StatusSeeOther)
}
