package main

import (
    "database/sql"
    "fmt"
    "log"
    "net/http"
    "html/template"
    "os"
    "time"
    _ "embed"

    "rstore/database"
    "rstore/handlers"
    "rstore/middleware"

    "github.com/alexedwards/scs/v2"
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

	// Check to see if initialization is needed
	has_initalize, err := middleware.FlagCheck(db, "initialize")
	if err != nil {
		log.Fatal("Error during initalization check: ", err)
	}
	if has_initalize == false {
		err = middleware.Initialize()
		if err != nil {
			log.Fatal("Error: ", err)
		}
	} else {
		log.Println("Initalization complete... skipping set-up.")
	}

	/* Home */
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
	mux.HandleFunc("GET /profile", h.ProfileHandler)

	/* Dashboard Page */
	mux.HandleFunc("GET /dashboard", h.DashboardHandler)

	/* Tools Page */
	mux.HandleFunc("GET /tools", h.ToolsHandler)

	/* User */
	mux.HandleFunc("POST /account-edit", h.UserEditHandler)
	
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
	mux.HandleFunc("POST /vendor-add", h.VendorAddHandler)
	mux.HandleFunc("POST /vendor-edit", h.VendorEditHandler)
	mux.HandleFunc("POST /vendor-delete", h.VendorDeleteHandler)

	/* Shipper */
	mux.HandleFunc("POST /shipper-add", h.ShipperAddHandler)
	mux.HandleFunc("POST /shipper-edit", h.ShipperEditHandler)
	mux.HandleFunc("POST /shipper-delete", h.ShipperDeleteHandler)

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
