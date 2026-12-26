// Package dcauth contem a autenticacao e a autorizacao do datacenter para apis satelites em go.
package dcauth

import (
	"errors"
	"strings"

	dcmodels "github.com/joabssilveira/datacenter-lib-common-go/models"

	"github.com/golang-jwt/jwt/v5"
)

var ErrInvalidToken = errors.New("token inválido")
var ErrExpiredToken = errors.New("token expirado")

// Claims sao os dados do token gerado pelo datacenter.
// Tokens de usuario trazem User; tokens de cliente de integracao trazem ClientUUID.
type Claims struct {
	AuthUUID   string                   `json:"authUuid"`
	User       *dcmodels.UserSharedData `json:"user,omitempty"`
	ClientUUID string                   `json:"clientUuid,omitempty"`
	jwt.RegisteredClaims
}

// Provider informa o tipo de autenticacao do token.
func (c *Claims) Provider() dcmodels.AuthenticationTokenDataProviders {
	return dcmodels.AuthenticationTokenDataProviders(c.Issuer)
}

// ParseToken valida assinatura (HS256), validade e o tipo do token.
// jwtSecret deve ser o mesmo JWT_SECRET da api do datacenter.
func ParseToken(tokenString, jwtSecret string) (*Claims, error) {
	if strings.TrimSpace(jwtSecret) == "" {
		return nil, errors.New("JWT_SECRET não configurado")
	}

	claims := &Claims{}
	_, err := jwt.ParseWithClaims(
		tokenString,
		claims,
		func(*jwt.Token) (any, error) { return []byte(jwtSecret), nil },
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithExpirationRequired(),
	)
	if errors.Is(err, jwt.ErrTokenExpired) {
		return nil, ErrExpiredToken
	}
	if err != nil {
		return nil, ErrInvalidToken
	}

	switch claims.Provider() {
	case dcmodels.AuthenticationTokenDataProvidersDefault:
		if claims.User == nil || claims.User.UUID == "" {
			return nil, ErrInvalidToken
		}
	case dcmodels.AuthenticationTokenDataProvidersIntegration:
		if claims.ClientUUID == "" {
			return nil, ErrInvalidToken
		}
	default:
		return nil, ErrInvalidToken
	}

	return claims, nil
}
