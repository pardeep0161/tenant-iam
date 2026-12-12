package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"time"

	"uuid"

	"github.com/pardeep0161/tenant-iam/internal/domain"

	"github.com/golang-jwt/jwt/v5"
)

// Claims defines the custom JWT payload carrying both user identity and active tenant scope.
type Claims struct {
	UserID   uuid.UUID `json:"sub"`
	TenantID uuid.UUID `json:"tid"`
	Email    string    `json:"email"`
	jwt.RegisteredClaims
}

// Validate implements jwt.ClaimsValidator.
// jwt.ParseWithClaims runs this automatically during token parsing.
func (c Claims) Validate() error {
	var empty uuid.UUID
	if c.UserID == empty || c.TenantID == empty {
		return domain.ErrUnauthorized
	}
	return nil
}

// TokenManager handles signing/verifying JWT access tokens and generating opaque refresh tokens.
type TokenManager struct {
	secret     []byte
	accessTTL  time.Duration
	refreshTTL time.Duration
}

func NewTokenManager(secret string, accessTTL, refreshTTL time.Duration) *TokenManager {
	return &TokenManager{
		secret:     []byte(secret),
		accessTTL:  accessTTL,
		refreshTTL: refreshTTL,
	}
}

// GenerateAccessToken issues a short-lived HS256 JWT bound to a specific (user, tenant) session.
func (tm *TokenManager) GenerateAccessToken(userID, tenantID uuid.UUID, email string) (string, error) {
	now := time.Now().UTC()
	claims := Claims{
		UserID:   userID,
		TenantID: tenantID,
		Email:    email,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   userID.String(),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(tm.accessTTL)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString(tm.secret)
	if err != nil {
		return "", fmt.Errorf("sign access token: %w", err)
	}
	return signed, nil
}

// ParseAccessToken validates the HMAC signature and expiry, returning domain.ErrUnauthorized on failure.
func (tm *TokenManager) ParseAccessToken(tokenStr string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenStr, &Claims{}, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return tm.secret, nil
	})
	if err != nil || !token.Valid {
		return nil, domain.ErrUnauthorized
	}

	claims, ok := token.Claims.(*Claims)
	if !ok {
		return nil, domain.ErrUnauthorized
	}
	return claims, nil
}

// GenerateRefreshToken creates a 256-bit cryptographically random raw token (sent to client)
// along with its SHA-256 hex digest (stored in domain.RefreshToken.TokenHash) and expiry timestamp.
func (tm *TokenManager) GenerateRefreshToken() (rawToken string, tokenHash string, expiresAt time.Time, err error) {
	buf := make([]byte, 32)
	if _, err = rand.Read(buf); err != nil {
		return "", "", time.Time{}, fmt.Errorf("crypto rand read: %w", err)
	}

	rawToken = base64.RawURLEncoding.EncodeToString(buf)
	tokenHash = HashToken(rawToken)
	expiresAt = time.Now().UTC().Add(tm.refreshTTL)
	return rawToken, tokenHash, expiresAt, nil
}

// HashToken computes the deterministic SHA-256 hex hash of a raw refresh token for DB lookup.
func HashToken(rawToken string) string {
	sum := sha256.Sum256([]byte(rawToken))
	return hex.EncodeToString(sum[:])
}
