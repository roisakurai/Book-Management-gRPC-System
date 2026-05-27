package scheduler

import (
	"context"
	"log"
	model "p3-gc02/internal/models"
	"time"

	"github.com/robfig/cron/v3"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

func StartOverdueScheduler(db *mongo.Database) {
	c := cron.New()

	_, err := c.AddFunc("@hourly", func() {
		log.Println("Running overdue book scheduler...")

		deadline := time.Now().AddDate(0, 0, -7)

		borrowCollection := db.Collection("borrowed_books")
		bookCollection := db.Collection("books")

		cursor, err := borrowCollection.Find(context.Background(), bson.M{
			"return_date":   bson.M{"$exists": false},
			"borrowed_date": bson.M{"$lt": deadline},
		})
		if err != nil {
			log.Println("Failed to find overdue borrowed books:", err)
			return
		}
		defer cursor.Close(context.Background())

		var borrowedBooks []model.BorrowedBook
		err = cursor.All(context.Background(), &borrowedBooks)
		if err != nil {
			log.Println("Failed to decode overdue borrowed books:", err)
			return
		}

		for _, borrow := range borrowedBooks {
			_, err := bookCollection.UpdateOne(
				context.Background(),
				bson.M{"_id": borrow.BookID},
				bson.M{
					"$set": bson.M{
						"status": model.BookStatusOverdue,
					},
				},
			)

			if err != nil {
				log.Println("Failed to update overdue book:", err)
				continue
			}

			log.Println("Book marked as overdue:", borrow.BookID)
		}
	})

	if err != nil {
		log.Println("Failed to start overdue scheduler:", err)
		return
	}

	c.Start()

	log.Println("Overdue scheduler started")
}
