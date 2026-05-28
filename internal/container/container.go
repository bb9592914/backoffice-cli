package container

import (
	"go-cli/internal/api"
	"go-cli/internal/auth"
	"go-cli/internal/service"
)

type Container struct {
	client       *api.Client
	authService  *service.AuthService
	brandService *service.BrandService
}

var instance *Container

func Get() *Container {
	if instance == nil {
		instance = &Container{}
	}
	return instance
}

func (c *Container) Client() *api.Client {
	if c.client == nil {
		c.client = api.NewClient()

		creds, err := auth.LoadCredentials()
		if err == nil && creds.Token != "" {
			c.client.SetHeader("Authorization", "Bearer "+creds.Token)
		}
	}
	return c.client
}

func (c *Container) AuthService() *service.AuthService {
	if c.authService == nil {
		c.authService = service.NewAuthService(c.Client())
	}
	return c.authService
}

func (c *Container) BrandService() *service.BrandService {
	if c.brandService == nil {
		c.brandService = service.NewBrandService(c.Client())
	}
	return c.brandService
}