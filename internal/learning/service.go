package learning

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

func (s *Service) GetModules(ctx context.Context) ([]Module, error) {
	return []Module{
		{ID: "m1", Title: "Fondamentaux du business", Description: "Bases de la création d'entreprise", Category: "Business", Level: "débutant"},
		{ID: "m2", Title: "Marketing digital", Description: "Acquisition et visibilité en ligne", Category: "Marketing", Level: "intermédiaire"},
	}, nil
}
