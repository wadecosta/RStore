package middleware

import (
	"database/sql"
)

func FlagCheck(db *sql.DB, flag_name string) (bool, error) {
	var exists bool
	
	stmt := `SELECT EXISTS( SELECT 1 FROM system_flags WHERE name = ?);`
	
	err := db.QueryRow(stmt, flag_name).Scan(&exists)
	if err != nil {
		return false, err
	}
	return exists, nil
}

func Initialize() error {
	return nil
}
