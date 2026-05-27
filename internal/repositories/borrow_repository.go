package repository

import (
	"context"
	model "p3-gc02/internal/models"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

type BorrowRepository struct {
	Collection *mongo.Collection
}

func NewBorrowRepository(db *mongo.Database) *BorrowRepository {
	return &BorrowRepository{
		Collection: db.Collection("borrowed_books"),
	}
}

func (r *BorrowRepository) Create(borrow model.BorrowedBook) error {
	_, err := r.Collection.InsertOne(context.Background(), borrow)
	return err
}

func (r *BorrowRepository) FindActiveByBookID(bookID string) (*model.BorrowedBook, error) {
	var borrow model.BorrowedBook

	err := r.Collection.FindOne(context.Background(), bson.M{
		"book_id":     bookID,
		"return_date": bson.M{"$exists": false},
	}).Decode(&borrow)

	if err != nil {
		return nil, err
	}

	return &borrow, nil
}

func (r *BorrowRepository) ReturnBook(bookID string, returnDate time.Time) error {
	_, err := r.Collection.UpdateOne(
		context.Background(),
		bson.M{
			"book_id":     bookID,
			"return_date": bson.M{"$exists": false},
		},
		bson.M{
			"$set": bson.M{
				"return_date": returnDate,
			},
		},
	)

	return err
}

func (r *BorrowRepository) FindAll() ([]model.BorrowedBook, error) {
	cursor, err := r.Collection.Find(context.Background(), bson.M{})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(context.Background())

	var borrowedBooks []model.BorrowedBook
	err = cursor.All(context.Background(), &borrowedBooks)
	if err != nil {
		return nil, err
	}

	return borrowedBooks, nil
}
