package middleware

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"golang.org/x/crypto/bcrypt"
)

func UserPasswordUpdate(ctx context.Context, db *sql.DB, user_id string, password_old string, password_new string) error {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	// 1. Fetch the user's current password hash from the database
	var hash_current string
	err := db.QueryRowContext(ctx, "SELECT password_hash FROM users WHERE user_id = ?").Scan(&hash_current)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return errors.New("user not found")
		}
		return fmt.Errorf("fetching user: %w", err)
	}

	// 2. Verify the old password matches the stored hash
	if err := bcrypt.CompareHashAndPassword([]byte(hash_current), []byte(password_old)); err != nil {
		return errors.New("Incorrect current password")
	}

	// 3. Hash the new password
	hash_new, err := bcrypt.GenerateFromPassword([]byte(password_new), 12)
	if err != nil {
		return fmt.Errorf("Hashing new password: %w", err)
	}

	// 4. Update the password hash in the database
	res, err := db.ExecContext(ctx, "UPDATE users SET password_hash = ? WHERE user_id = ?", string(hash_new), user_id)
	if err != nil {
		return fmt.Errorf("Updating password: %w", err)
	}

	rows_affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("Checking rows affected: %w", err)
	}
	if rows_affected == 0 {
		return errors.New("No user record updated")
	}

	return nil
}
