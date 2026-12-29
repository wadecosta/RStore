package handlers

import (
	"bytes"
	"net/http"
	"log"

	"rstore/models"
	"rstore/middleware"
)

func (h *Handler) DashboardHandler(w http.ResponseWriter, r *http.Request) {
	if (!middleware.RequireLogin(w, r, h.Session_Manager)) {
		return
	}

	user_id := h.Session_Manager.GetString(r.Context(), "user_id")

	user, err := models.UserLookup(h.DB, user_id)
	if err != nil {
		log.Println(err)
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}

	user.IsLoggedIn = h.Session_Manager.Exists(r.Context(), "user_id")

	var dash models.Dash

	dash.User = user
	
	dash.Vendors = []models.Vendor{}
	func() {
		stmt := `SELECT vendor_id, name, phone_number, email, auto_debit FROM vendors WHERE to_delete=0`
		rows, err := h.DB.Query(stmt)
		if err != nil {
			log.Print("Error loading vendors:", err)
			return
		}
		defer rows.Close()

		idx := 0

		for rows.Next() {
			var v models.Vendor
			if err := rows.Scan(&v.ID, &v.Name, &v.Phone_Number, &v.Email, &v.Auto_Debit); err != nil {
				log.Print("Error scanning vendor:", err)
				continue
			}
			v.Dash_ID = idx
			dash.Vendors = append(dash.Vendors, v)
			idx++
		}
	}()

	dash.Shippers = []models.Shipper{}
	func() {
		stmt := `SELECT shipper_id, name, phone_number, email FROM shippers WHERE to_delete=0`
		rows, err := h.DB.Query(stmt)
		if err != nil {
			log.Println("Error loading shippers:", err)
			return
		}
		defer rows.Close()

		idx := 0

		for rows.Next() {
			var s models.Shipper
			if err := rows.Scan(&s.ID, &s.Name, &s.Phone_Number, &s.Email); err != nil {
				log.Println("Error scanning shipper:", err)
				continue
			}
			s.Dash_ID = idx
			dash.Shippers = append(dash.Shippers, s)
			idx++
		}
	}()

	dash.Items = []models.Item{}
	func() {
		stmt := `SELECT item_id, name, sku, product_link, product_image, is_seasonal, is_sold FROM items WHERE removed_at is NULL`
		rows, err := h.DB.Query(stmt)
		if err != nil {
			log.Println("Error loading items:", err)
			return
		}

		idx := 1

		for rows.Next() {
			var temp models.Item
			if err := rows.Scan(&temp.ID, &temp.Name, &temp.SKU, &temp.Link, &temp.Image, &temp.Is_Seasonal, &temp.Is_Sold); err != nil {
				log.Println("Error scanning item:", err)
				continue
			}
			temp.Dash_ID = idx
			dash.Items = append(dash.Items, temp)
			idx++
		}
	}()

	dash.ItemRecommendations = []models.ItemRecommendation{}
	func() {
		stmt := `SELECT items_recommendations.id, users.username, items_recommendations.item, items_recommendations.link
			FROM items_recommendations
			INNER JOIN users ON items_recommendations.user_id=users.user_id
				WHERE items_recommendations.to_delete = 0;`
		rows, err := h.DB.Query(stmt)
		if err != nil {
			log.Println("Error loading item_recommendations:", err)
			return
		}
		defer rows.Close()

		idx := 1

		for rows.Next() {
			var r models.ItemRecommendation
			if err := rows.Scan(&r.ID, &r.Asked_By, &r.Item, &r.Link); err != nil {
				log.Println("Error scanning items recommendations:", err)
				continue
			}
			r.Dash_ID = idx
			dash.ItemRecommendations = append(dash.ItemRecommendations, r)
			idx++
		}
	}()

	var buf bytes.Buffer

	if err := h.Templates.ExecuteTemplate(&buf, "dashboard.html", dash); err != nil {
		log.Printf("Dashboard template error: %v", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	if _, err := w.Write(buf.Bytes()); err != nil {
		log.Printf("Error writing dashboard response: %v", err)
	}
}
