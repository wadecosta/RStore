package models

type Dash struct {
	DashID				int
	User				User
	Vendors				[]Vendor
	Shippers			[]Shipper
	Items				[]Item
	ItemRecommendations 		[]ItemRecommendation
}
