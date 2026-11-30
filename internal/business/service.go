package business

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

func (s *Service) GetTransactions(ctx context.Context, userID string) ([]Transaction, error) {
	return []Transaction{}, nil
}

func (s *Service) AddTransaction(ctx context.Context, tx Transaction) error {
	return nil
}

func (s *Service) GetSummary(ctx context.Context, userID string) (FinancialSummary, error) {
	return FinancialSummary{TotalSales: 1000, TotalExpenses: 400, NetProfit: 600}, nil
}
