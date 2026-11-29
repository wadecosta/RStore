package main

import (
	"io"
	"os"
	"log"
	"path"
	"path/filepath"
	"strings"
	"database/sql"
	"net/http"

	"github.com/oklog/ulid/v2"
)

type Item struct {
	ID		string
	Name		string
	SKU		string
	Link		string
	Image		sql.NullString
	Is_Seasonal	bool
	Is_Sold		bool
	Dash_ID		int
}


func ItemAddHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	item_id := ulid.Make().String()

	// Required fields
	name := strings.TrimSpace(r.FormValue("name"))
	if name == "" {
		http.Error(w, "Item name is required", http.StatusBadRequest)
		return
	}

	sku := strings.TrimSpace(r.FormValue("sku"))
	if sku == "" {
		http.Error(w, "Item SKU is required", http.StatusBadRequest)
		return
	}

	link := strings.TrimSpace(r.FormValue("link"))

	// Image upload is optional
	var public_url sql.NullString

	const max_upload_size = 10 << 20 // 10 MB
	r.Body = http.MaxBytesReader(w, r.Body, max_upload_size)

	if err := r.ParseMultipartForm(max_upload_size); err != nil {
		http.Error(w, "File too large (max 10MB)", http.StatusBadRequest)
		return
	}

	file, header, err := r.FormFile("image")

	// Only process an image if one was uploaded
	if err == nil {
		defer file.Close()

		// Read file header to determine content type
		buff := make([]byte, 512)
		if _, err := file.Read(buff); err != nil && err != io.EOF {
			http.Error(w, "Error reading file header", http.StatusInternalServerError)
			return
		}

		content_type := http.DetectContentType(buff)
		if !strings.HasPrefix(content_type, "image/") {
			http.Error(w, "Invalid file type. Only images are allowed.", http.StatusBadRequest)
			return
		}

		if _, err := file.Seek(0, io.SeekStart); err != nil {
			log.Println("Error resetting image file:", err)
			http.Error(w, "Unable to process image", http.StatusInternalServerError)
			return
		}

		upload_dir := "./uploads/item_pics"
		if err := os.MkdirAll(upload_dir, os.ModePerm); err != nil {
			http.Error(w, "Unable to create upload directory", http.StatusInternalServerError)
			return
		}

		ext := strings.ToLower(filepath.Ext(header.Filename))
		safe_filename := ulid.Make().String() + ext
		dst_path := filepath.Join(upload_dir, safe_filename)

		dst, err := os.Create(dst_path)
		if err != nil {
			http.Error(w, "Unable to save the file", http.StatusInternalServerError)
			return
		}
		defer dst.Close()

		if _, err := io.Copy(dst, file); err != nil {
			http.Error(w, "Error saving file data", http.StatusInternalServerError)
			return
		}

		public_url = sql.NullString{
			String: path.Join("/uploads/item_pics", safe_filename),
			Valid: true,
		}

	} else if err != http.ErrMissingFile {
		http.Error(w, "Error retrieving the file", http.StatusBadRequest)
		return
	}

	// Item options
	is_seasonal := r.FormValue("seasonal") == "on"
	is_sold := r.FormValue("sold") == "on"

	// Insert item into database
	stmt := `
		INSERT INTO items
			(item_id, name, sku, product_link, product_image, is_seasonal, is_sold, to_delete)
		VALUES
			(?, ?, ?, ?, ?, ?, ?, 0)
	`

	_, err = db.Exec(
		stmt,
		item_id,
		name,
		sku,
		link,
		public_url,
		is_seasonal,
		is_sold,
	)

	if err != nil {
		log.Println(err)
		http.Error(w, "Unable to add item. Please try later.", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/dashboard", http.StatusSeeOther)
}

func ItemEditHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	const max_upload_size = 10 << 20 // 10 MB
	r.Body = http.MaxBytesReader(w, r.Body, max_upload_size)

	if err := r.ParseMultipartForm(max_upload_size); err != nil {
		http.Error(w, "File too large (max 10MB)", http.StatusBadRequest)
		return
	}

	// Required fields
	id := strings.TrimSpace(r.FormValue("id"))
	name := strings.TrimSpace(r.FormValue("name"))
	sku := strings.TrimSpace(r.FormValue("sku"))
	link := strings.TrimSpace(r.FormValue("link"))

	if id == "" || name == "" || sku == "" {
		http.Error(w, "Missing required fields", http.StatusBadRequest)
		return
	}

	// Optional Boolean fields
	seasonal := r.FormValue("seasonal") == "on"
	sold := r.FormValue("sold") == "on"


	// Image
	var image_old sql.NullString

	err := db.QueryRow(
		"SELECT product_image FROM items WHERE item_id = ?",
		id,
	).Scan(&image_old)

	if err != nil {
		if err == sql.ErrNoRows {
			http.Error(w, "Item not found", http.StatusNotFound)
			return
		}

		log.Println(err)
		http.Error(w, "Unable to retrieve item", http.StatusInternalServerError)
		return
	}

	image := image_old.String

	file, header, err := r.FormFile("image")

	if err == nil {
		defer file.Close()

		buff := make([]byte, 512)

		if _, err := file.Read(buff); err != nil && err != io.EOF {
			http.Error(w, "Error reading image", http.StatusInternalServerError)
			return
		}

		content_type := http.DetectContentType(buff)

		if !strings.HasPrefix(content_type, "image/") {
			http.Error(w, "Invalid file type. Only images are allowed.", http.StatusBadRequest)
			return
		}

		if _, err := file.Seek(0, io.SeekStart); err != nil {
			log.Println("Error resetting image file:", err)
			http.Error(w, "Unable to process image", http.StatusInternalServerError)
			return
		}

		upload_dir := "./uploads/item_pics"

		if err := os.MkdirAll(upload_dir, os.ModePerm); err != nil {
			http.Error(w, "Unable to create upload directory", http.StatusInternalServerError)
			return
		}

		ext := strings.ToLower(filepath.Ext(header.Filename))
		safe_filename := ulid.Make().String() + ext
		dst_path := filepath.Join(upload_dir, safe_filename)

		dst, err := os.Create(dst_path)

		if err != nil {
			http.Error(w, "Unable to save image", http.StatusInternalServerError)
			return
		}

		if _, err := io.Copy(dst, file); err != nil {
			dst.Close()
			os.Remove(dst_path)

			http.Error(w, "Error saving image", http.StatusInternalServerError)
			return
		}

		if err := dst.Close(); err != nil {
			os.Remove(dst_path)
			http.Error(w, "Error saving image", http.StatusInternalServerError)
			return
		}

		image = path.Join("/uploads/item_pics", safe_filename)

	} else if err != http.ErrMissingFile {
		http.Error(w, "Error retrieving image", http.StatusBadRequest)
		return
	}

	stmt := `
		UPDATE items
		SET
			name=?,
			sku=?,
			product_link=?,
			product_image=?,
			is_seasonal=?,
			is_sold=?
		WHERE item_id=?
	`

	_, err = db.Exec(
		stmt,
		name,
		sku,
		link,
		image,
		seasonal,
		sold,
		id,
	)

	if err != nil {
		log.Println(err)
		http.Error(w, "Unable to update item", http.StatusInternalServerError)
		return
	}

	// Delete old image only after successful database upload
	if image_old.Valid && image_old.String != "" && image != image_old.String {
		filename_old := filepath.Base(image_old.String)
		path_old := filepath.Join("./uploads/item_pics", filename_old)

		if err := os.Remove(path_old); err != nil && !os.IsNotExist(err) {
			log.Println("Unable to remove old image:", err)
		}
	}

	http.Redirect(w, r, "/dashboard", http.StatusSeeOther)
}
