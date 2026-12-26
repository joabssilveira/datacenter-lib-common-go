package dcauth

import (
	"context"

	dcmodels "github.com/joabssilveira/datacenter-lib-common-go/models"
)

// Data sao os dados do agente autenticado, gravados no contexto pelo middleware CheckAuth.
type Data struct {
	// valor do header Authorization ("Bearer ..."), para repassar ao datacenter
	Token string
	Agent dcmodels.Agent
	// preenchido apenas para usuario
	User *dcmodels.UserSharedData
	// preenchido apenas para cliente de integracao
	Client *dcmodels.IntegrationClient
	Access Access
}

type contextKey struct{}

func NewContext(ctx context.Context, data Data) context.Context {
	return context.WithValue(ctx, contextKey{}, data)
}

func FromContext(ctx context.Context) (Data, bool) {
	data, ok := ctx.Value(contextKey{}).(Data)
	return data, ok
}
