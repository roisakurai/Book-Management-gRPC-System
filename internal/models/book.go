package model

import "time"

type Book struct {
	ID            string    `bson:"_id,omitempty" json:"id"`
	Title         string    `bson:"title" json:"title"`
	Author        string    `bson:"author" json:"author"`
	PublishedDate time.Time `bson:"published_date" json:"published_date"`
	Status        string    `bson:"status" json:"status"`
	UserID        string    `bson:"user_id,omitempty" json:"user_id,omitempty"`
}
