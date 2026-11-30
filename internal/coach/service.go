package coach

import (
	"context"
	"database/sql"
)

type Service struct {
	db *sql.DB
}

func NewService(db *sql.DB) *Service {
	return &Service{db: db}
}

func (s *Service) GetHistory(ctx context.Context, userID string) ([]Message, error) {
	return []Message{}, nil
}

func (s *Service) SendMessage(ctx context.Context, userID, prompt string) (Message, error) {
	return Message{ID: "1", UserID: userID, Role: "assistant", Content: "Conseil pédagogique : Restez concentré sur vos objectifs !"}, nil
}
