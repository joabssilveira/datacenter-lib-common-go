// Package dcapiclient consulta a api do datacenter a partir de apis satelites,
// repassando o token de quem chamou a api satelite.
// Equivale aos apiClient da datacenter-lib-common-ts.
package dcapiclient

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	dcapi "github.com/joabssilveira/datacenter-lib-common-go/api"
	dcmodels "github.com/joabssilveira/datacenter-lib-common-go/models"

	"github.com/joabssilveira/GoQLite/goqlite"
)

const (
	defaultTimeout   = 15 * time.Second
	maxResponseBytes = 10 << 20
)

type Client struct {
	baseURL string
	http    *http.Client
}

// New cria o cliente. httpClient nil usa um cliente com timeout padrao.
func New(baseURL string, httpClient *http.Client) *Client {
	if httpClient == nil {
		httpClient = &http.Client{Timeout: defaultTimeout}
	}
	return &Client{
		baseURL: strings.TrimRight(baseURL, "/"),
		http:    httpClient,
	}
}

// StatusError é retornado quando o datacenter responde com status diferente de 2xx.
type StatusError struct {
	Status int
	Route  string
}

func (e *StatusError) Error() string {
	return fmt.Sprintf("datacenter respondeu %d em %s", e.Status, e.Route)
}

func get[T any](ctx context.Context, c *Client, token, route string, where map[string]any, nested string) ([]T, error) {
	whereJSON, err := json.Marshal(where)
	if err != nil {
		return nil, fmt.Errorf("serializar where: %w", err)
	}

	query := url.Values{}
	query.Set("where", string(whereJSON))
	if nested != "" {
		query.Set("nested", nested)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+route+"?"+query.Encode(), nil)
	if err != nil {
		return nil, fmt.Errorf("montar chamada ao datacenter: %w", err)
	}
	req.Header.Set("Authorization", token)
	req.Header.Set("Accept", "application/json")

	res, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("chamar o datacenter em %s: %w", route, err)
	}
	defer res.Body.Close()

	if res.StatusCode < 200 || res.StatusCode > 299 {
		return nil, &StatusError{Status: res.StatusCode, Route: route}
	}

	var data goqlite.GetListData[T]
	if err := json.NewDecoder(io.LimitReader(res.Body, maxResponseBytes)).Decode(&data); err != nil {
		return nil, fmt.Errorf("ler a resposta do datacenter em %s: %w", route, err)
	}
	return data.Payload, nil
}

// FindUser retorna o usuario, ou nil se nao existir.
func (c *Client) FindUser(ctx context.Context, token, userUUID string) (*dcmodels.UserSharedData, error) {
	users, err := get[dcmodels.UserSharedData](ctx, c, token, dcapi.RouteUsers,
		map[string]any{"uuid": userUUID}, "")
	if err != nil {
		return nil, err
	}
	// confere o uuid: um filtro ignorado pela api nao pode autenticar outro usuario
	for i := range users {
		if users[i].UUID == userUUID {
			return &users[i], nil
		}
	}
	return nil, nil
}

// UserGroups retorna os vinculos do usuario com os grupos de usuarios e as autorizacoes de cada grupo.
func (c *Client) UserGroups(ctx context.Context, token, userUUID string) ([]dcmodels.UserGroup, error) {
	items, err := get[dcmodels.UserGroup](ctx, c, token, dcapi.RouteUsersGroupsRelation,
		map[string]any{"userUuid": userUUID}, "userGroup{authorizations}")
	if err != nil {
		return nil, err
	}

	result := make([]dcmodels.UserGroup, 0, len(items))
	for _, item := range items {
		if item.UserUUID == userUUID {
			result = append(result, item)
		}
	}
	return result, nil
}

// FindActiveIntegrationClient retorna o cliente de integracao ativo com suas autorizacoes, ou nil.
func (c *Client) FindActiveIntegrationClient(ctx context.Context, token, clientUUID string) (*dcmodels.IntegrationClient, error) {
	clients, err := get[dcmodels.IntegrationClient](ctx, c, token, dcapi.RouteIntegrationClients,
		map[string]any{"uuid": clientUUID, "active": true}, "authorizations")
	if err != nil {
		return nil, err
	}
	for i := range clients {
		client := &clients[i]
		if client.UUID == clientUUID && client.Active != nil && *client.Active {
			// o hash do segredo nao interessa a api satelite
			client.Secret = ""
			return client, nil
		}
	}
	return nil, nil
}
