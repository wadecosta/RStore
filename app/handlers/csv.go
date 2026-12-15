package handlers

import (
	"strings"
	"time"
	"fmt"
	"log"
	"io"
	"path/filepath"
	"net/http"
	"database/sql"
	"encoding/csv"

	"rstore/models"
	"rstore/middleware"

	"github.com/oklog/ulid/v2"
)

func (h *Handler) CSVExportHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	if (!middleware.RequireLogin(w, r, h.Session_Manager)) {
		return
	}

	user_id := h.Session_Manager.GetString(r.Context(), "user_id")
	user, err := models.UserLookup(h.DB, user_id)
        if err != nil {
            http.Error(w, "Unable to retrieve user", http.StatusInternalServerError)
            return
        }
	if !user.IsAdmin {
            http.Error(w, "Forbidden", http.StatusForbidden)
            return
        }

	table_name := strings.TrimSpace(r.FormValue("table_name"))
	
	file_name := strings.TrimSpace(r.FormValue("file_name"))
	if file_name == "" {
		now := time.Now().Format("2006-01-02_15-04-05")
		file_name = fmt.Sprintf("%s_%s", table_name, now)
	}

	if table_name == "" {
		fmt.Fprintf(w, "Error : Table name not provided!")
	} else {
		err := CSVExport(w, r, h.DB, table_name, file_name)
		if err != nil {
			log.Println("CSV export error:", err)
			http.Error(w, "Unable to export CSV", http.StatusInternalServerError)
		} else {
			now := time.Now().Format("2006-01-02_15-04-05")
			log.Printf("%s Successfully Exported Table [%s] to file [%s], on %s", user.Username, table_name, file_name, now)
		}
	}
}

func (h *Handler) CSVImportHandler(w http.ResponseWriter, r *http.Request) {
	/* Validate HTTP method */
	if r.Method != http.MethodPost {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	/* Require login */
	if !middleware.RequireLogin(w, r, h.Session_Manager) {
		return
	}

	/* Verify administrator status */
	user_id := h.Session_Manager.GetString(r.Context(), "user_id")

	user, err := models.UserLookup(h.DB, user_id)
	if err != nil {
		http.Error(w, "Unable to retrieve user", http.StatusInternalServerError)
		return
	}

	if !user.IsAdmin {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	/* Limit upload size to 10 MB */
	r.Body = http.MaxBytesReader(w, r.Body, 10<<20)

	/* Parse multipart form */
	if err := r.ParseMultipartForm(10 << 20); err != nil {
		http.Error(w, "Invalid upload", http.StatusBadRequest)
		return
	}

	/* Retrieve table name */
	table_name := strings.TrimSpace(r.FormValue("table_name"))

	if table_name == "" {
		http.Error(w, "Table name not provided", http.StatusBadRequest)
		return
	}

	/* Retrieve uploaded file name */
	_, header, err := r.FormFile("csv_file")
	if err != nil {
		http.Error(w, "Unable to retrieve CSV file", http.StatusBadRequest)
		return
	}

	file_name := filepath.Base(header.Filename)

	/* Close uploaded file */
	file, _, err := r.FormFile("csv_file")
	if err == nil {
		file.Close()
	}

	/* Import CSV */
	count, err := CSVImport(w, r, h.DB, table_name)
	if err != nil {
		log.Println("CSV import error:", err)
		http.Error(w, "Unable to import CSV", http.StatusBadRequest)
		return
	}

	/* Log successful import */
	now := time.Now().Format("2006-01-02_15-04-05")

	log.Printf(
		"%s Successfully Imported %d Records into Table [%s] from File [%s], on %s",
		user.Username,
		count,
		table_name,
		file_name,
		now,
	)
	http.Redirect(w, r, "/dashboard", http.StatusSeeOther)
}


func CSVExport(w http.ResponseWriter, r *http.Request, db *sql.DB, table_name string, file_name string) error {
	/* Validate table name */
	allowed_tables := map[string]bool{
		"items":                  true,
		"items_recommendations":  true,
		"shippers":               true,
		"vendors":                true,
	}

	if !allowed_tables[table_name] {
		return fmt.Errorf("invalid table name")
	}

	/* Validate filename */
	file_name = filepath.Base(file_name)
	file_name = strings.TrimSuffix(file_name, filepath.Ext(file_name))

	if file_name == "." || file_name == "" {
		return fmt.Errorf("invalid file name")
	}

	/* Query database */
	rows, err := db.Query("SELECT * FROM `" + table_name + "`")
	if err != nil {
		return fmt.Errorf("query failed: %w", err)
	}
	defer rows.Close()

	/* Get column names */
	columns, err := rows.Columns()
	if err != nil {
		return fmt.Errorf("could not retrieve columns: %w", err)
	}

	/* Set HTTP headers for browser download */
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf(
		`attachment; filename="%s.csv"`,
		file_name,
	))

	/* Create CSV writer */
	writer := csv.NewWriter(w)

	/* Write CSV headers */
	if err := writer.Write(columns); err != nil {
		return fmt.Errorf("could not write CSV headers: %w", err)
	}

	/* Prepare values for each database row */
	values := make([]sql.RawBytes, len(columns))
	scan_args := make([]any, len(columns))

	for i := range values {
		scan_args[i] = &values[i]
	}

	/* Write database rows */
	for rows.Next() {
		if err := rows.Scan(scan_args...); err != nil {
			return fmt.Errorf("could not scan database row: %w", err)
		}

		record := make([]string, len(columns))

		for i, value := range values {
			if value == nil {
				record[i] = ""
			} else {
				record[i] = string(value)
			}
		}

		if err := writer.Write(record); err != nil {
			return fmt.Errorf("could not write CSV row: %w", err)
		}
	}

	if err := rows.Err(); err != nil {
		return fmt.Errorf("database iteration failed: %w", err)
	}

	/* Flush CSV writer */
	writer.Flush()

	if err := writer.Error(); err != nil {
		return fmt.Errorf("CSV write failed: %w", err)
	}

	return nil
}


func CSVImport(w http.ResponseWriter, r *http.Request, db *sql.DB, table_name string) (int, error) {
	/* Validate table name */
	allowed_tables := map[string]bool{
		"items":   true,
		"vendors": true,
	}

	if !allowed_tables[table_name] {
		return 0, fmt.Errorf("invalid table name")
	}

	/* Retrieve uploaded file */
	file, header, err := r.FormFile("csv_file")
	if err != nil {
		return 0, fmt.Errorf("could not retrieve CSV file: %w", err)
	}
	defer file.Close()

	/* Validate file extension */
	if strings.ToLower(filepath.Ext(header.Filename)) != ".csv" {
		return 0, fmt.Errorf("invalid file extension")
	}

	/* Create CSV reader */
	reader := csv.NewReader(file)

	/* Retrieve database column metadata */
	rows, err := db.Query(`
		SELECT COLUMN_NAME, IS_NULLABLE
		FROM INFORMATION_SCHEMA.COLUMNS
		WHERE TABLE_SCHEMA = DATABASE()
		AND TABLE_NAME = ?
		ORDER BY ORDINAL_POSITION
	`, table_name)

	if err != nil {
		return 0, fmt.Errorf("could not retrieve database columns: %w", err)
	}

	var columns []string
	var nullable_columns []bool

	for rows.Next() {
		var column string
		var nullable string

		if err := rows.Scan(&column, &nullable); err != nil {
			rows.Close()
			return 0, fmt.Errorf("could not scan column metadata: %w", err)
		}

		columns = append(columns, column)
		nullable_columns = append(nullable_columns, nullable == "YES")
	}

	if err := rows.Err(); err != nil {
		rows.Close()
		return 0, fmt.Errorf("could not retrieve column metadata: %w", err)
	}

	rows.Close()

	if len(columns) == 0 {
		return 0, fmt.Errorf("no database columns found")
	}

	/* Read CSV headers */
	csv_headers, err := reader.Read()
	if err != nil {
		return 0, fmt.Errorf("could not read CSV headers: %w", err)
	}

	/* Validate CSV headers */
	if len(csv_headers) != len(columns) {
		return 0, fmt.Errorf("CSV column count does not match database table")
	}

	for i, column := range columns {
		if !strings.EqualFold(csv_headers[i], column) {
			return 0, fmt.Errorf("CSV column mismatch: expected %s, got %s", column, csv_headers[i])
		}
	}

	/* Prepare import columns and CSV indexes */
	var import_columns []string
	var csv_indexes []int

	for i, column := range columns {
		/* Exclude auto-increment ID */
		if strings.EqualFold(column, "id") {
			continue
		}

		/* Include item_id for generated ULIDs */
		import_columns = append(import_columns, column)

		if table_name == "items" && strings.EqualFold(column, "item_id") {
			csv_indexes = append(csv_indexes, -1)
			continue
		}

		csv_indexes = append(csv_indexes, i)
	}

	/* Prepare SQL INSERT statement */
	placeholders := make([]string, len(import_columns))
	quoted_columns := make([]string, len(import_columns))

	for i, column := range import_columns {
		placeholders[i] = "?"
		quoted_columns[i] = "`" + strings.ReplaceAll(column, "`", "``") + "`"
	}

	query := fmt.Sprintf(
		"INSERT INTO `%s` (%s) VALUES (%s)",
		table_name,
		strings.Join(quoted_columns, ", "),
		strings.Join(placeholders, ", "),
	)

	/* Begin database transaction */
	tx, err := db.Begin()
	if err != nil {
		return 0, fmt.Errorf("could not begin transaction: %w", err)
	}
	defer tx.Rollback()

	/* Prepare statement */
	stmt, err := tx.Prepare(query)
	if err != nil {
		return 0, fmt.Errorf("could not prepare insert statement: %w", err)
	}
	defer stmt.Close()

	/* Import CSV records */
	count := 0
	reader.FieldsPerRecord = len(columns)

	for {
		record, err := reader.Read()

		if err == io.EOF {
			break
		}

		if err != nil {
			return 0, fmt.Errorf("could not read CSV record %d: %w", count+1, err)
		}

		/* Prepare values */
		values := make([]any, len(import_columns))

		for i, index := range csv_indexes {
			/* Generate new ULID for items */
			if index == -1 {
				values[i] = ulid.Make().String()
				continue
			}

			value := record[index]

			/* Convert empty nullable values to SQL NULL */
			if value == "" && nullable_columns[index] {
				values[i] = nil
			} else {
				values[i] = value
			}
		}

		/* Insert record into database */
		if _, err := stmt.Exec(values...); err != nil {
			return 0, fmt.Errorf("could not insert CSV record %d: %w", count+1, err)
		}

		count++
	}

	/* Commit transaction */
	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("could not commit transaction: %w", err)
	}

	return count, nil
}
