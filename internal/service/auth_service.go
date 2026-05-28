package service

import (
	"encoding/json"
	"go-cli/internal/api"
	"go-cli/internal/auth"
)

type HTTPClient interface {
	Post(endpoint string, payload any) ([]byte, error)
	Get(endpoint string) ([]byte, error)
	SetHeader(key, value string)
}

type AuthService struct {
	client HTTPClient
}

func NewAuthService(client HTTPClient) *AuthService {
	return &AuthService{client: client}
}

func (s *AuthService) Login(email, password string) (*api.AuthResponse, error) {
	body, err := s.client.Post(api.EndpointAuth, api.AuthRequest{
		Email:    email,
		Password: password,
	})
	if err != nil {
		return nil, err
	}

	var response api.AuthResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, &api.MarshalError{Err: err}
	}

	token := response.Data.Token
	if token != "" {
		s.client.SetHeader("Authorization", "Bearer "+token)

		auth.SaveCredentials(auth.Credentials{
			Token:   token,
			Email:   response.Data.User.Email,
			Name:    response.Data.User.Name,
			UserID:  response.Data.User.ID,
			BrandID: response.Data.BrandID,
			Roles:   response.Data.Roles,
		})
	}

	return &response, nil
}
