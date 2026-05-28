package api

type AuthRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type AuthUser struct {
	ID       int    `json:"id"`
	Email    string `json:"email"`
	Name     string `json:"name"`
	LastName string `json:"last_name"`
	Active   bool   `json:"active"`
}

type AuthResponse struct {
	Data struct {
		Token       string   `json:"token"`
		User        AuthUser `json:"user"`
		BrandID     int      `json:"brand_id"`
		Roles       []string `json:"roles"`
		Permissions []string `json:"permissions"`
		Message     string   `json:"message"`
	} `json:"data"`
}

type BrandRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}
