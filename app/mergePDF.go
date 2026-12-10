package main

import (
	"bytes"
	"io"
	"log"
	"mime/multipart"
	"net/http"
	"strings"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
)

type MergePDF struct {
	User User
}

func MergePDFSubmitHandler(w http.ResponseWriter, r *http.Request) {

	const maxUploadSize = 100 << 20 // 100 MB

	// Enforce maximum request size.
	r.Body = http.MaxBytesReader(w, r.Body, maxUploadSize)

	err := r.ParseMultipartForm(maxUploadSize)
	if err != nil {
		http.Error(w, "Invalid upload or file size exceeded", http.StatusBadRequest)
		return
	}

	if r.MultipartForm != nil {
		defer r.MultipartForm.RemoveAll()
	}

	order := strings.Split(r.FormValue("pdf_order"), ",")

	files := r.MultipartForm.File["pdfs"]
	ids := r.MultipartForm.Value["pdf_ids"]

	if len(files) < 2 {
		http.Error(w, "Please upload at least 2 PDFs", http.StatusBadRequest)
		return
	}

	if len(files) != len(ids) {
		http.Error(w, "Invalid upload data", http.StatusBadRequest)
		return
	}

	fileMap := make(map[string]*multipart.FileHeader)

	for i, id := range ids {

		id = strings.TrimSpace(id)

		if id == "" {
			http.Error(w, "Invalid PDF ID", http.StatusBadRequest)
			return
		}

		if _, exists := fileMap[id]; exists {
			http.Error(w, "Duplicate PDF ID", http.StatusBadRequest)
			return
		}

		fileMap[id] = files[i]
	}

	if len(order) != len(files) {
		http.Error(w, "Invalid PDF order", http.StatusBadRequest)
		return
	}

	var readers []io.ReadSeeker

	seen := make(map[string]bool)

	conf := model.NewDefaultConfiguration()

	for _, id := range order {

		id = strings.TrimSpace(id)

		header := fileMap[id]

		if header == nil || seen[id] {
			http.Error(w, "Invalid PDF order", http.StatusBadRequest)
			return
		}

		seen[id] = true

		file, err := header.Open()
		if err != nil {
			http.Error(w, "Failed to read PDF", http.StatusInternalServerError)
			return
		}

		data, err := io.ReadAll(file)
		file.Close()

		if err != nil {
			http.Error(w, "Failed to read PDF", http.StatusInternalServerError)
			return
		}

		// Check PDF signature.
		if len(data) < 5 || string(data[:5]) != "%PDF-" {
			http.Error(w, "Invalid PDF uploaded", http.StatusBadRequest)
			return
		}

		// Validate PDF structure using pdfcpu.
		err = api.Validate(
			r.Context(),
			bytes.NewReader(data),
			conf,
			nil,
		)
		if err != nil {
			log.Println("PDF validation error:", err)
			http.Error(w, "Invalid or corrupted PDF uploaded", http.StatusBadRequest)
			return
		}

		readers = append(readers, bytes.NewReader(data))
	}

	if len(readers) != len(files) {
		http.Error(w, "Invalid PDF order", http.StatusBadRequest)
		return
	}

	// Merge PDFs.
	var merged bytes.Buffer

	err = api.MergeRaw(
		r.Context(),
		readers,
		&merged,
		false,
		conf,
	)

	if err != nil {
		log.Println("PDF merge error:", err)
		http.Error(w, "Failed to merge PDFs", http.StatusInternalServerError)
		return
	}

	// Send merged PDF to browser.
	w.Header().Set("Content-Type", "application/pdf")

	w.Header().Set(
		"Content-Disposition",
		`attachment; filename="merged.pdf"`,
	)

	_, _ = w.Write(merged.Bytes())
}

func MergePDFHandler(w http.ResponseWriter, r *http.Request) {
	if (!RequireLogin(w, r)) {
		return
	}

	user_id := session_manager.GetString(r.Context(), "user_id")

	user, err := UserLookup(user_id)
	if err != nil {
		log.Println(err)
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}

	user.IsLoggedIn = session_manager.Exists(r.Context(), "user_id")

        var mergePDF MergePDF

        mergePDF.User = user
	
	tpl.ExecuteTemplate(w, "mergepdf.html", mergePDF)
	if err != nil {
                log.Println(err)
                http.Error(w, "Template error", http.StatusInternalServerError)
        }
}
