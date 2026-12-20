package main

import (
    "bytes"
    "database/sql"
    "fmt"
    "log"
    "net/http"
    "html/template"
    "os"
    "time"
    "strings"
    "errors"
    _ "embed"

    "rstore/database"
    "rstore/handlers"
    "rstore/models"
    "rstore/middleware"
    "rstore/utils"

    "github.com/alexedwards/scs/v2"
    "github.com/go-sql-driver/mysql"

    "github.com/oklog/ulid/v2"
)

var tpl *template.Template
var db *sql.DB
var session_manager *scs.SessionManager

func main() {
	dbHost := os.Getenv("DB_HOST")
	dbPort := os.Getenv("DB_PORT")
	dbName := os.Getenv("DB_NAME")
	dbUser := os.Getenv("DB_USER")
	dbPassword := os.Getenv("DB_PASSWORD")

	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true",
		dbUser,
		dbPassword,
		dbHost,
		dbPort,
		dbName,
	)

	var err error

	for i := 0; i < 10; i++ {
		db, err = sql.Open("mysql", dsn)
		if err == nil {
			err = db.Ping()
		}

		if (err == nil) {
			break
		}

		log.Println("Waiting for MariaDB...")
		time.Sleep(3 * time.Second)
	}

	if err != nil {
		log.Fatal(err)
	}

	defer db.Close()

	if err := database.InitSchema(db); err != nil {
		log.Fatal("Schema init err:", err)
	}

	funcMap := template.FuncMap {
		"formatTime": func(t time.Time) string {
			loc, err := time.LoadLocation("America/Los_Angeles")
			if err != nil {
				return t.Format("2006-01-02 15:04:05")
			}
			return t.In(loc).Format("01/02/2006")
		},
	}

	tpl, err = template.New("").Funcs(funcMap).ParseGlob("templates/*.html")
	if (err != nil) {
		log.Fatal("Error loading templates: ", err)
	}

	session_manager = scs.New()
	session_manager.Lifetime = 24 *  time.Hour
	session_manager.Cookie.HttpOnly = true
	session_manager.Cookie.SameSite = http.SameSiteLaxMode

	/* TODO CHANGE VALUE IF OUTSIDE OF LOCAL NETWORK */
	session_manager.Cookie.Secure = false

	mux := http.NewServeMux()
	
	// Using Go standard library ServeMux
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))
	mux.Handle("GET /uploads/", http.StripPrefix("/uploads/", http.FileServer(http.Dir("uploads"))))

	h := &handlers.Handler{
		DB: db,
		Session_Manager: session_manager,
		Templates: tpl,
	}

	mux.HandleFunc("GET /", h.HomeHandler)
	
	/* Login */
	mux.HandleFunc("GET /login", h.LoginHandler)
	mux.HandleFunc("POST /login", h.LoginSubmitHandler)

	/* Logout */
	mux.HandleFunc("POST /logout", h.LogoutHandler)

	/* Register */
	mux.HandleFunc("GET /register", h.RegisterHandler)
	mux.HandleFunc("POST /register", h.RegisterSubmitHandler)

	/* Profile Page */
	mux.HandleFunc("GET /profile", ProfileHandler)

	/* Dashboard Page */
	mux.HandleFunc("GET /dashboard", DashboardHandler)

	/* Tools Page */
	mux.HandleFunc("GET /tools", h.ToolsHandler)

	/* User */
	mux.HandleFunc("POST /account-edit", UserEditHandler)
	
	/* User Password Change */
	mux.HandleFunc("GET /account-edit-password", h.UserPasswordChangeHandler)
	mux.HandleFunc("POST /account-edit-password", h.UserPasswordChangeSubmitHandler)

	/* CSV */
	mux.HandleFunc("POST /csv-export", h.CSVExportHandler)
	mux.HandleFunc("POST /csv-import", h.CSVImportHandler)

	/* Item */
	mux.HandleFunc("POST /item-add", h.ItemAddHandler)
	mux.HandleFunc("POST /item-edit", h.ItemEditHandler)

	/* Item Recommendations */
	mux.HandleFunc("POST /recommendation-add", h.RecommendationAddHandler)
	mux.HandleFunc("POST /recommendation-edit", h.RecommendationEditHandler)

	/* Vendor */
	mux.HandleFunc("POST /vendor-add", AddVendorHandler)
	mux.HandleFunc("POST /vendor-edit", EditVendorHandler)
	mux.HandleFunc("POST /vendor-delete", DeleteVendorHandler)

	/* Shipper */
	mux.HandleFunc("POST /shipper-add", AddShipperHandler)
	mux.HandleFunc("POST /shipper-edit", EditShipperHandler)
	mux.HandleFunc("POST /shipper-delete", DeleteShipperHandler)

	/* Notes */
	mux.HandleFunc("POST /note-add", h.NoteAddHandler)
	mux.HandleFunc("POST /note-edit", h.NoteEditHandler)
	mux.HandleFunc("POST /note-delete", h.NoteDeleteHandler)

	/* Combine PDFs */
	mux.HandleFunc("GET /merge-pdf", h.MergePDFHandler)
	mux.HandleFunc("POST /merge-pdf", handlers.MergePDFSubmitHandler)

	log.Println("Server listening on :8080")

	err = http.ListenAndServe(":8080", session_manager.LoadAndSave(mux))
	if err != nil {
		log.Fatal(err)
	}
}

func DashboardHandler(w http.ResponseWriter, r *http.Request) {
	if (!middleware.RequireLogin(w, r, session_manager)) {
		return
	}

	user_id := session_manager.GetString(r.Context(), "user_id")

	user, err := models.UserLookup(db, user_id)
	if err != nil {
		log.Println(err)
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}

	user.IsLoggedIn = session_manager.Exists(r.Context(), "user_id")

	var dash models.Dash

	dash.User = user
	
	dash.Vendors = []models.Vendor{}
	func() {
		stmt := `SELECT vendor_id, name, phone_number, email, auto_debit FROM vendors WHERE to_delete=0`
		rows, err := db.Query(stmt)
		if err != nil {
			log.Print("Error loading vendors:", err)
			return
		}
		defer rows.Close()

		idx := 0

		for rows.Next() {
			var v models.Vendor
			if err := rows.Scan(&v.ID, &v.Name, &v.Phone_Number, &v.Email, &v.Auto_Debit); err != nil {
				log.Print("Error scanning vendor:", err)
				continue
			}
			v.Dash_ID = idx
			dash.Vendors = append(dash.Vendors, v)
			idx++
		}
	}()

	dash.Shippers = []models.Shipper{}
	func() {
		stmt := `SELECT shipper_id, name, phone_number, email FROM shippers WHERE to_delete=0`
		rows, err := db.Query(stmt)
		if err != nil {
			log.Println("Error loading shippers:", err)
			return
		}
		defer rows.Close()

		idx := 0

		for rows.Next() {
			var s models.Shipper
			if err := rows.Scan(&s.ID, &s.Name, &s.Phone_Number, &s.Email); err != nil {
				log.Println("Error scanning shipper:", err)
				continue
			}
			s.Dash_ID = idx
			dash.Shippers = append(dash.Shippers, s)
			idx++
		}
	}()

	dash.Items = []models.Item{}
	func() {
		stmt := `SELECT item_id, name, sku, product_link, product_image, is_seasonal, is_sold FROM items WHERE removed_at is NULL`
		rows, err := db.Query(stmt)
		if err != nil {
			log.Println("Error loading items:", err)
			return
		}

		idx := 1

		for rows.Next() {
			var temp models.Item
			if err := rows.Scan(&temp.ID, &temp.Name, &temp.SKU, &temp.Link, &temp.Image, &temp.Is_Seasonal, &temp.Is_Sold); err != nil {
				log.Println("Error scanning item:", err)
				continue
			}
			temp.Dash_ID = idx
			dash.Items = append(dash.Items, temp)
			idx++
		}
	}()

	dash.ItemRecommendations = []models.ItemRecommendation{}
	func() {
		stmt := `SELECT items_recommendations.id, users.username, items_recommendations.item, items_recommendations.link
			FROM items_recommendations
			INNER JOIN users ON items_recommendations.user_id=users.user_id
				WHERE items_recommendations.to_delete = 0;`
		rows, err := db.Query(stmt)
		if err != nil {
			log.Println("Error loading item_recommendations:", err)
			return
		}
		defer rows.Close()

		idx := 1

		for rows.Next() {
			var r models.ItemRecommendation
			if err := rows.Scan(&r.ID, &r.Asked_By, &r.Item, &r.Link); err != nil {
				log.Println("Error scanning items recommendations:", err)
				continue
			}
			r.Dash_ID = idx
			dash.ItemRecommendations = append(dash.ItemRecommendations, r)
			idx++
		}
	}()

	var buf bytes.Buffer

	if err := tpl.ExecuteTemplate(&buf, "dashboard.html", dash); err != nil {
		log.Printf("Dashboard template error: %v", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	if _, err := w.Write(buf.Bytes()); err != nil {
		log.Printf("Error writing dashboard response: %v", err)
	}
}

func ProfileHandler(w http.ResponseWriter, r *http.Request) {
	if (!middleware.RequireLogin(w, r, session_manager)) {
		return
	}

	user_id := session_manager.GetString(r.Context(), "user_id")

	user, err := models.UserLookup(db, user_id)
	if err != nil {
		log.Println(err)
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}

	user.IsLoggedIn = session_manager.Exists(r.Context(), "user_id")

	var profile models.Profile

	profile.User = user

	profile.Notes = []models.Note{}
	func() {
		stmt := `SELECT id, note, time_updated FROM notes WHERE (user_id=? AND to_delete=0)`
		rows, err := db.Query(stmt, user_id)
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

	err = tpl.ExecuteTemplate(w, "profile.html", profile)
	if err != nil {
		log.Println(err)
		http.Error(w, "Template error", http.StatusInternalServerError)
	}
}

func UserEditHandler(w http.ResponseWriter, r *http.Request) {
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
		Get the internal database user ID from the session.

		This is users.id, not the public ULID.
	*/
	userID := session_manager.GetInt(r.Context(), "user_id")

	if userID == 0 {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	const stmt = `
		UPDATE users
		SET
			username = ?,
			email = ?
		WHERE
			id = ?
	`

	_, err := db.Exec(
		stmt,
		username,
		email,
		userID,
	)

	if err != nil {
		var mysqlErr *mysql.MySQLError

		if errors.As(err, &mysqlErr) && mysqlErr.Number == 1062 {
			/*
				Distinguish between duplicate username and
				duplicate email using the named constraints.
			*/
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

func AddShipperHandler(w http.ResponseWriter, r *http.Request) {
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
	_, err := db.Exec(stmt, shipper_id, name, phone, email)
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

func EditShipperHandler(w http.ResponseWriter, r *http.Request) {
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

        _, err := db.Exec(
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

func DeleteShipperHandler(w http.ResponseWriter, r *http.Request) {

    if r.Method != http.MethodPost {
        http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
        return
    }

    id := r.FormValue("id")

    if id == "" {
        http.Error(w, "Missing vendor ID", http.StatusBadRequest)
        return
    }

    _, err := db.Exec(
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


func AddVendorHandler(w http.ResponseWriter, r *http.Request) {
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
	
	_, err := db.Exec(stmt, vendor_ID, name, phone, email, auto_debit)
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

func EditVendorHandler(w http.ResponseWriter, r *http.Request) {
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
	
	_, err := db.Exec(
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

func DeleteVendorHandler(w http.ResponseWriter, r *http.Request) {

    if r.Method != http.MethodPost {
        http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
        return
    }

    id := r.FormValue("id")

    if id == "" {
        http.Error(w, "Missing vendor ID", http.StatusBadRequest)
        return
    }

    _, err := db.Exec(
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
