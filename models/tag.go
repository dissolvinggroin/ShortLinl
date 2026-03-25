package models

type Tag struct {
	ID     int    `json:"id"`
	Name   string `json:"name"`
	LinkID int    `json:"link_id"`
}
