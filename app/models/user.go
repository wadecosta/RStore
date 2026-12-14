package models

import (
	"time"
	"database/sql"
)

type User struct {
	ID		string
	Username	string
	Email		string
	IsAdmin		bool
	CreatedAt	time.Time

	IsLoggedIn	bool
}

type UserInfo struct {
	User User
	IsLoggedIn bool
}

type TemplateData struct {
	IsLoggedIn bool
	Username string
}

func UserLookup(db *sql.DB, user_id string) (User, error) {
	var user User

	stmt := `SELECT
                        id,
                        username,
                        email,
                        is_admin,
                        created_at
                FROM users
                WHERE user_id = ?`

        err := db.QueryRow(stmt, user_id).Scan(
                &user.ID,
                &user.Username,
                &user.Email,
                &user.IsAdmin,
                &user.CreatedAt,
	)

	if err != nil {
		return User{}, err
	}

	return user, nil
}
