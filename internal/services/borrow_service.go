package service

import (
	"errors"
	model "p3-gc02/internal/models"
	repository "p3-gc02/internal/repositories"
	"time"

	"github.com/google/uuid"
)

type BorrowService struct {
	BookRepo   *repository.BookRepository
	BorrowRepo *repository.BorrowRepository
}

func NewBorrowService(bookRepo *repository.BookRepository, borrowRepo *repository.BorrowRepository) *BorrowService {
	return &BorrowService{
		BookRepo:   bookRepo,
		BorrowRepo: borrowRepo,
	}
}

func (s *BorrowService) BorrowBook(bookID string, userID string) error {
	if bookID == "" {
		return errors.New("book_id is required")
	}

	book, err := s.BookRepo.FindByID(bookID)
	if err != nil {
		return err
	}

	if book.Status != model.BookStatusAvailable {
		return errors.New("book is not available")
	}

	borrow := model.BorrowedBook{
		ID:           uuid.New().String(),
		BookID:       bookID,
		UserID:       userID,
		BorrowedDate: time.Now(),
		ReturnDate:   nil,
	}

	err = s.BorrowRepo.Create(borrow)
	if err != nil {
		return err
	}

	err = s.BookRepo.UpdateStatusAndUser(bookID, model.BookStatusBorrowed, userID)
	if err != nil {
		return err
	}

	return nil
}

func (s *BorrowService) ReturnBook(bookID string, userID string) error {
	if bookID == "" {
		return errors.New("book_id is required")
	}

	book, err := s.BookRepo.FindByID(bookID)
	if err != nil {
		return err
	}

	if book.Status == model.BookStatusAvailable {
		return errors.New("book is already available")
	}

	if book.UserID != userID {
		return errors.New("you cannot return another user's book")
	}

	err = s.BorrowRepo.ReturnBook(bookID, time.Now())
	if err != nil {
		return err
	}

	err = s.BookRepo.UpdateStatusAndUser(bookID, model.BookStatusAvailable, "")
	if err != nil {
		return err
	}

	return nil
}

func (s *BorrowService) GetBorrowedBooks() ([]model.BorrowedBook, error) {
	return s.BorrowRepo.FindAll()
}
