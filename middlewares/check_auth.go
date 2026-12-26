// Package dcmiddlewares contem os middlewares net/http de autenticacao e autorizacao do datacenter.
//
// Uso:
//
//	config := dcmiddlewares.Config{JwtSecret: secret, Datacenter: dcapiclient.New(url, nil)}
//	handler := dcmiddlewares.CheckAuth(config,
//		dcmiddlewares.CheckRolesMiddleware([]string{"minha-chave"})(meuHandler),
//	)
package dcmiddlewares

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"

	dcapiclient "github.com/joabssilveira/datacenter-lib-common-go/apiclient"
	dcauth "github.com/joabssilveira/datacenter-lib-common-go/auth"
	dcmodels "github.com/joabssilveira/datacenter-lib-common-go/models"
)

type Config struct {
	// o mesmo JWT_SECRET da api do datacenter
	JwtSecret  string
	Datacenter *dcapiclient.Client
}

// recusa de autenticacao; qualquer outro erro é falha ao consultar o datacenter
type authError string

func (e authError) Error() string { return string(e) }

func writeError(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]any{"error": msg})
}

// CheckAuth valida o token, confirma que o usuario (com e-mail verificado) ou o
// cliente de integracao (ativo) existe e grava dcauth.Data no contexto.
func CheckAuth(config Config, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		header := r.Header.Get("Authorization")
		if header == "" {
			writeError(w, http.StatusUnauthorized, "Token ausente no cabeçalho Authorization")
			return
		}
		token := strings.TrimPrefix(header, "Bearer ")

		claims, err := dcauth.ParseToken(token, config.JwtSecret)
		if errors.Is(err, dcauth.ErrExpiredToken) {
			writeError(w, http.StatusUnauthorized, "Token expirou!")
			return
		}
		if errors.Is(err, dcauth.ErrInvalidToken) {
			writeError(w, http.StatusUnauthorized, "Token inválido!")
			return
		}
		if err != nil {
			log.Printf("dcmiddlewares: %v", err)
			writeError(w, http.StatusInternalServerError, "Falha na configuração de autenticação.")
			return
		}

		data, err := loadAgent(r.Context(), config.Datacenter, "Bearer "+token, claims)
		var refused authError
		var status *dcapiclient.StatusError
		switch {
		case errors.As(err, &refused):
			writeError(w, http.StatusUnauthorized, refused.Error())
			return
		case errors.As(err, &status) && status.Status == http.StatusUnauthorized:
			writeError(w, http.StatusUnauthorized, "Token recusado pelo datacenter.")
			return
		case err != nil:
			log.Printf("dcmiddlewares: %v", err)
			writeError(w, http.StatusBadGateway, "Não foi possível consultar o datacenter.")
			return
		}

		next.ServeHTTP(w, r.WithContext(dcauth.NewContext(r.Context(), data)))
	})
}

func loadAgent(ctx context.Context, datacenter *dcapiclient.Client, token string, claims *dcauth.Claims) (dcauth.Data, error) {
	data := dcauth.Data{Token: token}

	if claims.Provider() == dcmodels.AuthenticationTokenDataProvidersIntegration {
		client, err := datacenter.FindActiveIntegrationClient(ctx, token, claims.ClientUUID)
		if err != nil {
			return data, err
		}
		if client == nil {
			return data, authError("Cliente de integração inválido!")
		}
		data.Agent = dcmodels.Agent{UUID: client.UUID, Type: dcmodels.AgentTypeIntegrationClient}
		data.Client = client
		data.Access = dcauth.AccessFromIntegrationClient(*client)
		return data, nil
	}

	user, err := datacenter.FindUser(ctx, token, claims.User.UUID)
	if err != nil {
		return data, err
	}
	if user == nil {
		return data, authError("Usuário inválido!")
	}
	if user.Validated == nil || !*user.Validated {
		return data, authError("Usuário precisa verificar o e-mail!")
	}

	userGroups, err := datacenter.UserGroups(ctx, token, user.UUID)
	if err != nil {
		return data, err
	}

	data.Agent = dcmodels.Agent{UUID: user.UUID, Type: dcmodels.AgentTypeUser}
	data.User = user
	data.Access = dcauth.AccessFromUserGroups(userGroups)
	return data, nil
}
