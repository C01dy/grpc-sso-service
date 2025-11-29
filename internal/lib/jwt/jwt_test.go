package jwt

import (
	"math"
	"sso/internal/domain/models"
	"testing"
	"time"

	jwt "github.com/dgrijalva/jwt-go"
)

func TestNewToken(t *testing.T) {
	user := models.User{
		ID:    1,
		Email: "test@example.com",
	}

	app := models.App{
		ID:     1,
		Secret: "my-super-secret-key-for-tests",
	}

	duration := time.Hour
	tokenString, err := NewToken(user, app, duration)

	if err != nil {
		t.Fatalf("NewToken() returned an unexpected error: %v", err)
	}

	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, jwt.NewValidationError("unexpected signing method", jwt.ValidationErrorSignatureInvalid)
		}
		return []byte(app.Secret), nil
	})

	if err != nil {
		t.Fatalf("Failed to parse token: %v", err)
	}
	if !token.Valid {
		t.Fatalf("Token is not valid")
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		t.Fatalf("Token claims are not of type jwt.MapClaims")
	}

	if got := claims["uid"].(float64); got != float64(user.ID) {
		t.Errorf("uid claim is incorrect: got %v, want %v", got, float64(user.ID))
	}
	if got := claims["email"].(string); got != user.Email {
		t.Errorf("email claim is incorrect: got %v, want %v", got, user.Email)
	}
	if got := claims["app_id"].(float64); got != float64(app.ID) {
		t.Errorf("app_id claim is incorrect: got %v, want %v", got, float64(app.ID))
	}

	expFloat, ok := claims["exp"].(float64)
	if !ok {
		t.Fatalf("exp claim is not a number")
	}

	expTime := time.Unix(int64(expFloat), 0)
	expectedExpTime := time.Now().Add(duration)

	delta := expectedExpTime.Sub(expTime)

	if math.Abs(delta.Seconds()) > 5 {
		t.Errorf("Expiration time is off by more than 5 seconds: got %v, want around %v", expTime, expectedExpTime)
	}
}
