package repository

import (
	"context"
	model "p3-gc02/internal/models"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

type BookRepository struct {
	Collection *mongo.Collection
}

func NewBookRepository(db *mongo.Database) *BookRepository {
	return &BookRepository{
		Collection: db.Collection("books"),
	}
}

func (r *BookRepository) Create(book model.Book) error {
	_, err := r.Collection.InsertOne(context.Background(), book)
	return err
}

func (r *BookRepository) FindAll() ([]model.Book, error) {
	cursor, err := r.Collection.Find(context.Background(), bson.M{})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(context.Background())

	var books []model.Book
	err = cursor.All(context.Background(), &books)
	if err != nil {
		return nil, err
	}

	return books, nil
}

func (r *BookRepository) FindByID(id string) (*model.Book, error) {
	var book model.Book

	err := r.Collection.FindOne(context.Background(), bson.M{
		"_id": id,
	}).Decode(&book)

	if err != nil {
		return nil, err
	}

	return &book, nil
}

func (r *BookRepository) Update(book model.Book) error {
	_, err := r.Collection.UpdateOne(
		context.Background(),
		bson.M{"_id": book.ID},
		bson.M{
			"$set": bson.M{
				"title":          book.Title,
				"author":         book.Author,
				"published_date": book.PublishedDate,
				"status":         book.Status,
				"user_id":        book.UserID,
			},
		},
	)

	return err
}

func (r *BookRepository) Delete(id string) error {
	_, err := r.Collection.DeleteOne(context.Background(), bson.M{
		"_id": id,
	})

	return err
}

func (r *BookRepository) UpdateStatusAndUser(bookID string, status string, userID string) error {
	_, err := r.Collection.UpdateOne(
		context.Background(),
		bson.M{"_id": bookID},
		bson.M{
			"$set": bson.M{
				"status":  status,
				"user_id": userID,
			},
		},
	)

	return err
}
