package service

import (
	"errors"
	model "p3-gc02/internal/models"
	repository "p3-gc02/internal/repositories"
	"time"

	"github.com/google/uuid"
)

type BookService struct {
	BookRepo *repository.BookRepository
}

func NewBookService(bookRepo *repository.BookRepository) *BookService {
	return &BookService{
		BookRepo: bookRepo,
	}
}

func (s *BookService) CreateBook(title string, author string, publishedDate string) (*model.Book, error) {
	if title == "" || author == "" || publishedDate == "" {
		return nil, errors.New("title, author, and published_date are required")
	}

	parsedDate, err := time.Parse("2006-01-02", publishedDate)
	if err != nil {
		return nil, errors.New("published_date format must be YYYY-MM-DD")
	}

	book := model.Book{
		ID:            uuid.New().String(),
		Title:         title,
		Author:        author,
		PublishedDate: parsedDate,
		Status:        model.BookStatusAvailable,
		UserID:        "",
	}

	err = s.BookRepo.Create(book)
	if err != nil {
		return nil, err
	}

	return &book, nil
}

func (s *BookService) GetBooks() ([]model.Book, error) {
	return s.BookRepo.FindAll()
}

func (s *BookService) GetBookByID(id string) (*model.Book, error) {
	if id == "" {
		return nil, errors.New("book id is required")
	}

	return s.BookRepo.FindByID(id)
}

func (s *BookService) UpdateBook(id string, title string, author string, publishedDate string) (*model.Book, error) {
	if id == "" || title == "" || author == "" || publishedDate == "" {
		return nil, errors.New("id, title, author, and published_date are required")
	}

	book, err := s.BookRepo.FindByID(id)
	if err != nil {
		return nil, err
	}

	parsedDate, err := time.Parse("2006-01-02", publishedDate)
	if err != nil {
		return nil, errors.New("published_date format must be YYYY-MM-DD")
	}

	book.Title = title
	book.Author = author
	book.PublishedDate = parsedDate

	err = s.BookRepo.Update(*book)
	if err != nil {
		return nil, err
	}

	return book, nil
}

func (s *BookService) DeleteBook(id string) error {
	if id == "" {
		return errors.New("book id is required")
	}

	return s.BookRepo.Delete(id)
}
