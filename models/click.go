package models

import "time"

type Click struct {
	ID        int       `json:"id"`
	LinkID    int       `json:"link_id"`
	Timestamp time.Time `json:"timestamp"`
	IPAddress string    `json:"ip_address"`
	UserAgent string    `json:"user_agent"`
}
