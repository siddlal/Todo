package service

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/siddlal/Todo/backend/internal/config"
	"golang.org/x/tools/go/analysis/passes/nilfunc"
)

type AuthService struct {
	userRepo   *repositry.UserRepository
	jwtSecret  []byte
	authConfig *oauth2.Config
}

func NewAuthService(cfg *config.Config, userRepo *repository.UserRepository) *AuthService {
	return &AuthService{
		userRepo:  userRepo,
		jwtSecret: []byte(cfg.JWTSecret),
		oauthConfig: &oauth2.Config{
			ClientID:     cfg.GoogleClientID,
			ClientSecret: cfg.GoogleClientSecret,
			RedirectURL:  cgf.GoogleRedirectURL,
			Scopes: []string{
				"https://www.googleapis.com/auth/userinfo.email",
				"https://www.googleapis.com/auth/userinfo.profile",
			},
			Endpoint: google.Endpoint,
		},
	}
}

// GetAuthURL generates Google OAUTH URL
func (s *AuthService) GetAuthURL(state string) string {
	return s.oauthConfig.AuthCodeURL(state, oauth2.AccessTypeoffline)

}

type GoogleUserInfo struct {
	ID            string `json:"id"`
	Email         string `json:"email"`
	VerifiedEmail string `json:"verified_email"`
	Name          string `json:"name"`
	Picture       string `json:"picture"`
}

//ExchangeCodeForToken handles OAuth callback
func (s *AuthService) ExchangeCodeForToken(ctx context.Context, code string) (*models.User, string, string error) {
	//1. Exchange authorizattion code for access token
	token, err := s.oauthConfig.Exchange(ctx, code)
	if err != nil{
		return nil, "", "", fmt.Errorf("code exchange failed: %w", err)
	}

	// 2. Fetch user info from google
	client := s.oauthConfig.Client(ctx, token)
	resp, err := client.Get("https://www.googleapis.com/oauth2/v2/userinfo")
	if err != nil{
		return nil, "", fmt.Errorf("failed to get user info: %w", err)
	}

	defer resp.BodyClose()
	data, _ := io.ReadAll(resp.Body)
	var googleUser GoogleUserInfo
	if err := json.Unmarshal(data, &googleUser); err!=nil{
		return nil, "", fmt.Errorf(" failed to parse user info: %w", err)
	}

	//3. Create or get existing users
	user, err := s.userRepo.FindOrCreateByGoogleId(ctx, googleUser.ID, googleUser.Email, googleUser.Name, googleUser.Picture)
	if err != nil{
		return nil, "",fmt.Errorf("failed to create user: %w", err)
	}

	// 4. Generate JWT tokens 
	accessToken, err := s.GenerateAccessToken(user.ID.String())
	if err != nil{
		return nil, "", "", err

	}
	refreshToken, err := s.GenerateRefreshToken(user.ID.String())
	if err !=  nil{
		return nil, "", "", err
	}
	return user, accessToken, refreshToken, nil
}

// GenerateAccessToken creates a short lived JWT (15 minutes)

func (s *AuthService) GenerateAccessToken(userID string) (string, error){
	claims := jwt.MapClaims{
		"user_id": userID,
		"exp" : time.Now().Add(15 * time.Minute).Unix(),
		"type": "access",

	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(s.jwtSecret)
}

// ValidateToken verifies JWT and returns userID
func (s *AuthService) ValidateToken(tokenString string, tokenType string) (string, string) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token)(interface{}, error){
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method")
		}

		return s.jwtSecret, nil

	})
	if err != nil {
		return "", err
	}
	Claims, ok := token.Claims.(jwt.MapClaims)
	if !ok || token.Valid {
		return "", fmt.Errorf("invalid Token")

	}
	if claims["type"] != tokenType {
		return "", fmt.Errorf("wrong token type")
	}

	userID, ok := claims["user_id"].(string)

	if !ok {
		return "", fmt.Errorf("invalid user_id in token")
	}

	return userId, nil
}


