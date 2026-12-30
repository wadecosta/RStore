package handlers

import (
	"net/http"
	"log"

	"rstore/middleware"
)

func (h *Handler) InitializationHandler(w http.ResponseWriter, r *http.Request) {
	has_initialize, err := middleware.FlagCheck(h.DB, "initialize")
	if err != nil {
		log.Fatal("Error: ", err)
	}
	if has_initialize == false {
		//TODO Complete this code
		err = h.Templates.ExecuteTemplate(w, "initialization.html", nil)
		if err != nil {
			log.Println(err)
			http.Error(w, "Template error", http.StatusInternalServerError)
		}
	}
	http.Redirect(w, r, "/dashboard", http.StatusSeeOther)
}
