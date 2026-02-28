package service

import (
	"context"
	"fmt"
	"os"

	"github.com/mercadopago/sdk-go/pkg/config"
	"github.com/mercadopago/sdk-go/pkg/preference"
)

type PreferenceRequest struct {
	Title     string  `json:"Title"`
	Quantity  int     `json:"Quantity"`
	UnitPrice float64 `json:"UnitPrice"`
}

type PreferenceResponse struct {
	ID string `json:"id"`
}

type PreferenceService struct {
	cfg *config.Config
}

func NewPreferenceService() (*PreferenceService, error) {
	accessToken := os.Getenv("MP_ACCESS_TOKEN")
	if accessToken == "" {
		return nil, fmt.Errorf("MP_ACCESS_TOKEN is required")
	}

	cfg, err := config.New(accessToken)
	if err != nil {
		return nil, fmt.Errorf("failed to create config: %w", err)
	}

	return &PreferenceService{
		cfg: cfg,
	}, nil
}

func (s *PreferenceService) CreatePreference(ctx context.Context, req PreferenceRequest) (*preference.Response, error) {
	client := preference.NewClient(s.cfg)

	request := preference.Request{
		Items: []preference.ItemRequest{
			{
				Title:      req.Title,
				Quantity:   req.Quantity,
				UnitPrice:  req.UnitPrice,
				CurrencyID: "ARS",
			},
		},
	}

	resource, err := client.Create(ctx, request)
	if err != nil {
		return nil, fmt.Errorf("failed to create preference: %w", err)
	}

	return resource, nil
}
