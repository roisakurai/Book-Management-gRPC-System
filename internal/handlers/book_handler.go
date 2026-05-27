package handler

import (
	"context"
	service "p3-gc02/internal/services"
	"p3-gc02/proto/bookpb"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type BookHandler struct {
	bookpb.UnimplementedBookServiceServer
	BookService *service.BookService
}

func NewBookHandler(bookService *service.BookService) *BookHandler {
	return &BookHandler{
		BookService: bookService,
	}
}

func (h *BookHandler) CreateBook(ctx context.Context, req *bookpb.CreateBookRequest) (*bookpb.BookResponse, error) {
	book, err := h.BookService.CreateBook(req.Title, req.Author, req.PublishedDate)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	return &bookpb.BookResponse{
		Id:            book.ID,
		Title:         book.Title,
		Author:        book.Author,
		PublishedDate: book.PublishedDate.Format("2006-01-02"),
		Status:        book.Status,
		UserId:        book.UserID,
	}, nil
}

func (h *BookHandler) GetBooks(ctx context.Context, req *bookpb.Empty) (*bookpb.BooksResponse, error) {
	books, err := h.BookService.GetBooks()
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	var bookResponses []*bookpb.BookResponse

	for _, book := range books {
		bookResponses = append(bookResponses, &bookpb.BookResponse{
			Id:            book.ID,
			Title:         book.Title,
			Author:        book.Author,
			PublishedDate: book.PublishedDate.Format("2006-01-02"),
			Status:        book.Status,
			UserId:        book.UserID,
		})
	}

	return &bookpb.BooksResponse{
		Books: bookResponses,
	}, nil
}

func (h *BookHandler) GetBookByID(ctx context.Context, req *bookpb.BookIDRequest) (*bookpb.BookResponse, error) {
	book, err := h.BookService.GetBookByID(req.Id)
	if err != nil {
		return nil, status.Error(codes.NotFound, err.Error())
	}

	return &bookpb.BookResponse{
		Id:            book.ID,
		Title:         book.Title,
		Author:        book.Author,
		PublishedDate: book.PublishedDate.Format("2006-01-02"),
		Status:        book.Status,
		UserId:        book.UserID,
	}, nil
}

func (h *BookHandler) UpdateBook(ctx context.Context, req *bookpb.UpdateBookRequest) (*bookpb.BookResponse, error) {
	book, err := h.BookService.UpdateBook(req.Id, req.Title, req.Author, req.PublishedDate)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	return &bookpb.BookResponse{
		Id:            book.ID,
		Title:         book.Title,
		Author:        book.Author,
		PublishedDate: book.PublishedDate.Format("2006-01-02"),
		Status:        book.Status,
		UserId:        book.UserID,
	}, nil
}

func (h *BookHandler) DeleteBook(ctx context.Context, req *bookpb.BookIDRequest) (*bookpb.DeleteResponse, error) {
	err := h.BookService.DeleteBook(req.Id)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	return &bookpb.DeleteResponse{
		Message: "book deleted successfully",
	}, nil
}
