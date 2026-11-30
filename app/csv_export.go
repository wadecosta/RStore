package main

import (
	"fmt"
	"log"
	"strings"
	"net/http"
)

func CSVExportHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	table_name := strings.TrimSpace(r.FormValue("table_name"))
	file_name := strings.TrimSpace(r.FormValue("file_name"))

	log.Println(table_name)
	log.Println(file_name)

	fmt.Fprintf(w, "Table = %s	File Name = %s", table_name, file_name)
}
