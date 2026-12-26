package dcmiddlewares

import (
	"net/http"

	dcauth "github.com/joabssilveira/datacenter-lib-common-go/auth"
)

// CheckRolesMiddleware deve vir depois de CheckAuth. Libera sysAdm, ou quem tem
// workgroupAdm ou alguma das chaves em pelo menos um grupo de trabalho.
//
// ATENCAO: as autorizacoes valem por grupo de trabalho. O handler deve conferir o
// grupo de trabalho do registro com Data.Access.HasInWorkgroup.
func CheckRolesMiddleware(requiredKeys []string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			data, ok := dcauth.FromContext(r.Context())
			if !ok || !data.Access.HasAny(requiredKeys...) {
				writeError(w, http.StatusForbidden, "Acesso negado")
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
