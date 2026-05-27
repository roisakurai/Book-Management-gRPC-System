package handler

import (
	"context"
	service "p3-gc02/internal/services"
	"p3-gc02/proto/bookpb"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type BorrowHandler struct {
	bookpb.UnimplementedBorrowServiceServer
	BorrowService *service.BorrowService
}

func NewBorrowHandler(borrowService *service.BorrowService) *BorrowHandler {
	return &BorrowHandler{
		BorrowService: borrowService,
	}
}

func (h *BorrowHandler) BorrowBook(ctx context.Context, req *bookpb.BorrowBookRequest) (*bookpb.BorrowResponse, error) {
	userID, ok := ctx.Value("user_id").(string)
	if !ok || userID == "" {
		return nil, status.Error(codes.Unauthenticated, "user not authenticated")
	}

	err := h.BorrowService.BorrowBook(req.BookId, userID)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	return &bookpb.BorrowResponse{
		Message: "book borrowed successfully",
	}, nil
}

func (h *BorrowHandler) ReturnBook(ctx context.Context, req *bookpb.ReturnBookRequest) (*bookpb.BorrowResponse, error) {
	userID, ok := ctx.Value("user_id").(string)
	if !ok || userID == "" {
		return nil, status.Error(codes.Unauthenticated, "user not authenticated")
	}

	err := h.BorrowService.ReturnBook(req.BookId, userID)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	return &bookpb.BorrowResponse{
		Message: "book returned successfully",
	}, nil
}

func (h *BorrowHandler) GetBorrowedBooks(ctx context.Context, req *bookpb.Empty) (*bookpb.BorrowedBooksResponse, error) {
	borrowedBooks, err := h.BorrowService.GetBorrowedBooks()
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	var responses []*bookpb.BorrowedBookResponse

	for _, borrow := range borrowedBooks {
		returnDate := ""
		if borrow.ReturnDate != nil {
			returnDate = borrow.ReturnDate.Format("2006-01-02")
		}

		responses = append(responses, &bookpb.BorrowedBookResponse{
			Id:           borrow.ID,
			BookId:       borrow.BookID,
			UserId:       borrow.UserID,
			BorrowedDate: borrow.BorrowedDate.Format("2006-01-02"),
			ReturnDate:   returnDate,
		})
	}

	return &bookpb.BorrowedBooksResponse{
		BorrowedBooks: responses,
	}, nil
}
