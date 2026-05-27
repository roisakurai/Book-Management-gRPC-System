package model

import "time"

type BorrowedBook struct {
	ID           string     `bson:"_id,omitempty" json:"id"`
	BookID       string     `bson:"book_id" json:"book_id"`
	UserID       string     `bson:"user_id" json:"user_id"`
	BorrowedDate time.Time  `bson:"borrowed_date" json:"borrowed_date"`
	ReturnDate   *time.Time `bson:"return_date,omitempty" json:"return_date,omitempty"`
}
