package database

import (
	"database/sql"
	"log"
)

func InitSchema(db *sql.DB) error {

	system_flags_schema :=
			`CREATE TABLE IF NOT EXISTS system_flags (
				id INT UNSIGNED NOT NULL AUTO_INCREMENT,
				name VARCHAR(50) NOT NULL,
				set_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,

				PRIMARY KEY (id),
				UNIQUE KEY uq_system_flag_name (name)
			);`

	users_schema := `CREATE TABLE IF NOT EXISTS users (
				id INT UNSIGNED NOT NULL AUTO_INCREMENT,
				user_id CHAR(26) NOT NULL,

				username VARCHAR(50) NOT NULL,
				password_hash VARCHAR(255) NOT NULL,
				email VARCHAR(255) NOT NULL,

				is_admin BOOLEAN NOT NULL DEFAULT FALSE,
				is_active BOOLEAN NOT NULL DEFAULT TRUE,
				is_verified BOOLEAN NOT NULL DEFAULT FALSE,

				created_at TIMESTAMP NOT NULL
					DEFAULT CURRENT_TIMESTAMP,
				updated_at TIMESTAMP NOT NULL
					DEFAULT CURRENT_TIMESTAMP
					ON UPDATE CURRENT_TIMESTAMP,
				last_login_at TIMESTAMP NULL DEFAULT NULL,

				PRIMARY KEY (id),
				UNIQUE KEY uq_users_user_id (user_id),
				UNIQUE KEY uq_users_username (username),
				UNIQUE KEY uq_users_email (email)
			);`

	vendors_schema := `CREATE TABLE IF NOT EXISTS vendors (
				id INT PRIMARY KEY AUTO_INCREMENT,
				vendor_id CHAR(26) NOT NULL UNIQUE,
				name VARCHAR(50) NOT NULL UNIQUE,
				phone_number VARCHAR(25) NOT NULL,
				email VARCHAR(255) NOT NULL,
				auto_debit BOOLEAN NOT NULL DEFAULT FALSE,
				to_delete BOOLEAN NOT NULL DEFAULT FALSE
			);`	
	
	shippers_schema := `CREATE TABLE IF NOT EXISTS shippers (
				id INT PRIMARY KEY AUTO_INCREMENT,
				shipper_id CHAR(26) NOT NULL UNIQUE,
				name VARCHAR(50) NOT NULL UNIQUE,
				phone_number VARCHAR(25) NOT NULL,
				email VARCHAR(255) NOT NULL,
				to_delete BOOLEAN NOT NULL DEFAULT FALSE
			);`
	
	orders_schema := `CREATE TABLE IF NOT EXISTS orders (
				id INT PRIMARY KEY AUTO_INCREMENT,
				shipper_id INT NOT NULL,
				order_number VARCHAR(100) NOT NULL UNIQUE,
				tracking_number VARCHAR(100) NOT NULL UNIQUE,
				order_date DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
				estimated_arrival_date DATETIME NULL,
				is_received BOOLEAN NOT NULL DEFAULT FALSE,
				received_by VARCHAR(50) NULL,
				to_delete BOOLEAN NOT NULL DEFAULT FALSE,

				CONSTRAINT fk_orders_shippers
					FOREIGN KEY (shipper_id)
					REFERENCES shippers(id)
					ON UPDATE CASCADE
					ON DELETE RESTRICT
			);`
	
	notes_schema := `CREATE TABLE IF NOT EXISTS notes (
				id INT PRIMARY KEY AUTO_INCREMENT,
				user_id CHAR(26) NOT NULL,
				note VARCHAR(280) NOT NULL,
				time_created TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
				time_updated TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
				to_delete BOOLEAN NOT NULL DEFAULT FALSE,

				CONSTRAINT fk_notes_users
					FOREIGN KEY (user_id)
					REFERENCES users(user_id)
					ON UPDATE CASCADE
					ON DELETE CASCADE
				);`

	items_recommendations_schema := `CREATE TABLE IF NOT EXISTS items_recommendations (
						id INT PRIMARY KEY AUTO_INCREMENT,
						user_id CHAR(26) NOT NULL,
						item VARCHAR(280) NOT NULL,
						link VARCHAR(280),
						to_delete BOOLEAN NOT NULL DEFAULT FALSE,

						CONSTRAINT fk_items_recommendations_users
							FOREIGN KEY (user_id)
							REFERENCES users(user_id)
							ON UPDATE CASCADE
							ON DELETE CASCADE
						);`

	items_schema := `CREATE TABLE IF NOT EXISTS items (
				id INT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
				item_id CHAR(26) NOT NULL UNIQUE,
				name VARCHAR(50) NOT NULL UNIQUE,
				sku VARCHAR(64) NOT NULL UNIQUE,
				product_link VARCHAR(255),
				product_image VARCHAR(255),
				is_seasonal TINYINT(1) NOT NULL,
				is_sold TINYINT(1) NOT NULL,
				removed_at DATETIME DEFAULT NULL
			);`

	documents_schema := `CREATE TABLE IF NOT EXISTS documents (
				id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
				user_id CHAR(26) NOT NULL,
				vendor_id CHAR(26) NOT NULL,
				document_id CHAR(26) NOT NULL UNIQUE,
				original_filename VARCHAR(255) NOT NULL,
				storage_path VARCHAR(500) NOT NULL,
				file_size BIGINT UNSIGNED NOT NULL,
				encryption_version SMALLINT UNSIGNED NOT NULL DEFAULT 0,
				created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
				PRIMARY KEY (id),
				CONSTRAINT fk_documents_users
					FOREIGN KEY (user_id)
					REFERENCES users(user_id)
					ON UPDATE CASCADE
					ON DELETE CASCADE,
				CONSTRAINT fk_documents_vendors
				FOREIGN KEY (vendor_id)
				REFERENCES vendors(vendor_id)
				ON UPDATE CASCADE
				ON DELETE CASCADE
			) ENGINE=InnoDB;`

	_, err := db.Exec(system_flags_schema)
	if err != nil {
		log.Fatal("System flag table err: ", err)
	}

        _, err = db.Exec(users_schema)
        if err != nil {
                log.Fatal("Users table err: ", err)
        }

	_, err = db.Exec(vendors_schema)
	if err != nil {
		log.Fatal("Vendors table err: ", err)
	}

	_, err = db.Exec(shippers_schema)
	if err != nil {
		log.Fatal("Shippers table err: ", err)
	}

	_, err = db.Exec(orders_schema)
	if err != nil {
		log.Fatal("Orders table err: ", err)
	}

	_, err = db.Exec(notes_schema)
	if err != nil {
		log.Fatal("Notes table err: ", err)
	}

	_, err = db.Exec(items_schema)
	if err != nil {
		log.Fatal("Items table err: ", err)
	}

	_, err = db.Exec(items_recommendations_schema)
	if err != nil {
		log.Fatal("Items Recommendations table err: ", err)
	}

	_, err = db.Exec(documents_schema)
	if err != nil {
		log.Fatal("Documents table err: ", err)
	}

        log.Println("Schemas applied")
        return nil
}
