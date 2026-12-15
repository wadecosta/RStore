package models

import ( 
	"database/sql"
)

type Item struct {
	ID		string
	Name		string
	SKU		string
	Link		sql.NullString
	Image		sql.NullString
	Is_Seasonal	bool
	Is_Sold		bool
	Dash_ID		int
}

type ItemRecommendation struct {
	ID 		int
	Asked_By	string
	Item		string
	Link		string
	Dash_ID		int
}
