package models

type Profile struct {
	DashID		int
	User		User
	Notes		[]Note
}
