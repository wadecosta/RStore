package main

import (
	"fmt"
	"log"
	"time"
	"strings"
	"net/http"
	"encoding/csv"
	"database/sql"
)

func CSVExport(w http.ResponseWriter, r *http.Request, db *sql.DB, table_name string, file_name string) error {
	/* Validate table name */
	var allowed_tables = map[string]bool {
		"items":	true,
		"vendors":	true,
	}

	if !allowed_tables[table_name] {
		return fmt.Errorf("Invalid table name")
	}

	/* Query database */
	rows, err := db.Query("SELECT * FROM " + table_name)
	if err != nil {
		return fmt.Errorf("Query failed: %w", err)
	}
	defer rows.Close()

	/* Get Column Names */
	columns, err := rows.Columns()
	if err != nil {
		return fmt.Errorf("Could not retrieve columns: %w", err)
	}

	/* Set HTTP headers for browser download */
	w.Header().Set("Content-Type", "text/csv")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s.csv"`, file_name))

	/* Create CSV writer using HTTP response */
	writer := csv.NewWriter(w)
	defer writer.Flush()

	/* Write CSV headers */
	if err := writer.Write(columns); err != nil {
		return fmt.Errorf("Could not write CSV headers: %w", err)
	}

	/* Prepare values for each database row */
	values := make([]sql.RawBytes, len(columns))
	scan_args := make([]any, len(columns))

	for i := range values {
		scan_args[i] = &values[i]
	}

	/* Write database rows into CSV */
	for rows.Next() {
		if err := rows.Scan(scan_args...); err != nil {
			return fmt.Errorf("Could not scan database row: %w", err)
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
			return fmt.Errorf("Could not write CSV row: %w", err)
		}
	}

	if err := rows.Err(); err != nil {
		return fmt.Errorf("Database iteration failed: %w", err)
	}

	writer.Flush()
	
	if err := writer.Error(); err != nil {
		return fmt.Errorf("CSV write failed: %w", err)
	}
	return nil
}

func CSVExportHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	if (!RequireLogin(w, r)) {
		return
	}

	user_id := session_manager.GetString(r.Context(), "user_id")
	user, err := UserLookup(user_id)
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
		err := CSVExport(w, r, db, table_name, file_name)
		if err != nil {
			log.Println("CSV export error:", err)
			http.Error(w, "Unable to export CSV", http.StatusInternalServerError)
		} else {
			now := time.Now().Format("2006-01-02_15-04-05")
			log.Printf("%s Successfully Exported Table [%s] to file [%s], on %s", user.Username, table_name, file_name, now)
		}
	}
}
