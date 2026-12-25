package domain

import "time"

type UploadRecord struct {
	ID      string    `json:"id"`
	Author  string    `json:"author"`
	Login   string    `json:"login"`
	Title   string    `json:"title"`
	Created time.Time `json:"created"`
	Bytes   int64     `json:"bytes"`
	Seconds int       `json:"seconds"`
	Blocked bool      `json:"blocked"`
	Owner   bool      `json:"owner"`
	Code    string    `json:"code"`
}
