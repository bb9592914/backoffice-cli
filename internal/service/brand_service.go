package service

import (
	"go-cli/internal/api"
)

type BrandService struct {
	client HTTPClient
}

func NewBrandService(client HTTPClient) *BrandService {
	return &BrandService{client: client}
}

func (s *BrandService) Create(name, description string) error {
	_, err := s.client.Post(api.EndpointBrands+"/store", api.BrandRequest{
		Name:        name,
		Description: description,
	})
	return err
}
