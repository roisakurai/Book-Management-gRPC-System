package repository

import (
	"context"
	model "p3-gc02/internal/models"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

type UserRepository struct {
	Collection *mongo.Collection
}

func NewUserRepository(db *mongo.Database) *UserRepository {
	return &UserRepository{
		Collection: db.Collection("users"),
	}
}

func (r *UserRepository) Create(user model.User) error {
	_, err := r.Collection.InsertOne(context.Background(), user)
	return err
}

func (r *UserRepository) FindByUsername(username string) (*model.User, error) {
	var user model.User

	err := r.Collection.FindOne(context.Background(), bson.M{
		"username": username,
	}).Decode(&user)

	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (r *UserRepository) FindByID(id string) (*model.User, error) {
	var user model.User

	err := r.Collection.FindOne(context.Background(), bson.M{
		"_id": id,
	}).Decode(&user)

	if err != nil {
		return nil, err
	}

	return &user, nil
}
