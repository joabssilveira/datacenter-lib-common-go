package dcmodels

import (
	"encoding/json"
)

// JwtAudience equivale a "string | string[]" do campo aud do JwtPayload
type JwtAudience []string

func (a JwtAudience) MarshalJSON() ([]byte, error) {
	if len(a) == 1 {
		return json.Marshal(a[0])
	}
	return json.Marshal([]string(a))
}

func (a *JwtAudience) UnmarshalJSON(data []byte) error {
	var single string
	if err := json.Unmarshal(data, &single); err == nil {
		*a = JwtAudience{single}
		return nil
	}
	var multiple []string
	if err := json.Unmarshal(data, &multiple); err != nil {
		return err
	}
	*a = JwtAudience(multiple)
	return nil
}

// JwtPayload equivale ao JwtPayload da lib externa "jsonwebtoken"
// (import type { JwtPayload } from "jsonwebtoken")
type JwtPayload struct {
	// [key: string]: any
	// (encoding/json não possui index signature, por isso não é serializado)
	Extra map[string]any `json:"-"`
	Iss   *string        `json:"iss,omitempty"`
	Sub   *string        `json:"sub,omitempty"`
	Aud   JwtAudience    `json:"aud,omitempty"`
	Exp   *int64         `json:"exp,omitempty"`
	Nbf   *int64         `json:"nbf,omitempty"`
	Iat   *int64         `json:"iat,omitempty"`
	Jti   *string        `json:"jti,omitempty"`
}

//

type AuthenticationType int

const (
	AuthenticationTypeDefault     AuthenticationType = 0
	AuthenticationTypeUUID        AuthenticationType = 1
	AuthenticationTypeGoogle      AuthenticationType = 2
	AuthenticationTypeIntegration AuthenticationType = 3
)

type AuthenticationRequestBody struct {
	Type AuthenticationType `json:"type"`
}

type AuthenticationRequestBodyDefault struct {
	AuthenticationRequestBody        // type: AuthenticationTypeDefault
	Login                     string `json:"login"`
	Pwd                       string `json:"pwd"`
}

type AuthenticationRequestBodyFromUuid struct {
	AuthenticationRequestBody        // type: AuthenticationTypeUUID
	UUID                      string `json:"uuid"`
}

type AuthenticationRequestBodyFromGoogleToken struct {
	AuthenticationRequestBody        // type: AuthenticationTypeGoogle
	IDToken                   string `json:"idToken"`
	AccessToken               string `json:"accessToken"`
}

type AuthenticationRequestBodyIntegration struct {
	AuthenticationRequestBody        // type: AuthenticationTypeIntegration
	ClientID                  string `json:"client_id"`
	Secret                    string `json:"secret"`
}

type Authentication struct {
	Model
	UUID  string `json:"uuid" gorm:"column:uuid;primaryKey"`
	Token string `json:"token" gorm:"column:token"`
}

func (Authentication) TableName() string {
	return "dcenter.authentications"
}

// USED IN TOKEN ON FIELD ISS OF JWT TOKEN
type AuthenticationTokenDataProviders string

const (
	AuthenticationTokenDataProvidersDefault     AuthenticationTokenDataProviders = "default"
	AuthenticationTokenDataProvidersIntegration AuthenticationTokenDataProviders = "integration"
	AuthenticationTokenDataProvidersGoogle      AuthenticationTokenDataProviders = "accounts.google.com"
)

/**
 * IAuthenticationTokenDataDefault, IAuthenticationTokenDataIntegration or IAuthenticationTokenDataGoogle
 */
type IAuthenticationTokenData struct {
	// Omit<JwtPayload, 'iss'>
	// (o campo Iss abaixo esconde o Iss de JwtPayload)
	JwtPayload
	/**
	 * AuthenticationTokenDataProviders: "default" | "integration" | "accounts.google.com"
	 */
	Iss AuthenticationTokenDataProviders `json:"iss"`
}

type AuthenticationTokenDataDefault struct {
	IAuthenticationTokenData
	AuthUUID string         `json:"authUuid"`
	User     UserSharedData `json:"user"`
}

type AuthenticationTokenDataIntegration struct {
	IAuthenticationTokenData
	AuthUUID   string `json:"authUuid"`
	ClientUUID string `json:"clientUuid"`
}

// datacenter nao gera esse toke, é gerado pelo google
type AuthenticationTokenDataGoogle struct {
	IAuthenticationTokenData
	Azp           string `json:"azp"`
	Email         string `json:"email"`
	EmailVerified string `json:"email_verified"`
	AtHash        string `json:"at_hash"`
}

// tipos de token locais
// a autenticacao de fato usa esses tokens
// o do google por exemplo nao faz a autenticacao local, apenas verifica o usuario do google e vincula a uma autenticacao local de usuario ou cliente de integracao
// AuthenticationTokenDataLocal = IAuthenticationTokenDataDefault | IAuthenticationTokenDataIntegration
type AuthenticationTokenDataLocal interface {
	isAuthenticationTokenDataLocal()
}

func (AuthenticationTokenDataDefault) isAuthenticationTokenDataLocal()     {}
func (AuthenticationTokenDataIntegration) isAuthenticationTokenDataLocal() {}
