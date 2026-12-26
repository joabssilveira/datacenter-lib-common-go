package dcmiddlewares

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	dcapiclient "github.com/joabssilveira/datacenter-lib-common-go/apiclient"
	dcauth "github.com/joabssilveira/datacenter-lib-common-go/auth"

	"github.com/golang-jwt/jwt/v5"
)

const secret = "segredo-de-teste"

type object = map[string]any

// datacenter falso: responde cada rota com o payload informado
func fakeDatacenter(t *testing.T, payloads map[string][]object) Config {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") == "" || r.URL.Query().Get("where") == "" {
			t.Errorf("chamada sem token ou sem where: %s", r.URL)
		}
		payload, ok := payloads[r.URL.Path]
		if !ok {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		json.NewEncoder(w).Encode(object{"payload": payload})
	}))
	t.Cleanup(server.Close)
	return Config{JwtSecret: secret, Datacenter: dcapiclient.New(server.URL, nil)}
}

func token(t *testing.T, key string, claims jwt.MapClaims) string {
	t.Helper()
	if _, ok := claims["exp"]; !ok {
		claims["exp"] = time.Now().Add(time.Hour).Unix()
	}
	signed, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(key))
	if err != nil {
		t.Fatal(err)
	}
	return signed
}

func userClaims() jwt.MapClaims {
	return jwt.MapClaims{"iss": "default", "authUuid": "a1", "user": object{"uuid": "u1"}}
}

func clientClaims() jwt.MapClaims {
	return jwt.MapClaims{"iss": "integration", "authUuid": "a2", "clientUuid": "c1"}
}

func membership(workgroup string, unit any, keys ...string) object {
	authorizations := []object{}
	for _, key := range keys {
		authorizations = append(authorizations, object{"authorizationKey": key})
	}
	return object{
		"userUuid": "u1",
		"userGroup": object{
			"workgroupUuid":     workgroup,
			"workgroupUnitUuid": unit,
			"authorizations":    authorizations,
		},
	}
}

func validUser(memberships ...object) map[string][]object {
	return map[string][]object{
		"/users":         {{"uuid": "u1", "validated": true}},
		"/users--groups": memberships,
	}
}

func call(config Config, bearer string, keys []string) (*httptest.ResponseRecorder, *dcauth.Data) {
	var seen *dcauth.Data
	handler := CheckAuth(config, CheckRolesMiddleware(keys)(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			data, _ := dcauth.FromContext(r.Context())
			seen = &data
		},
	)))
	req := httptest.NewRequest(http.MethodPost, "/reports", nil)
	if bearer != "" {
		req.Header.Set("Authorization", "Bearer "+bearer)
	}
	res := httptest.NewRecorder()
	handler.ServeHTTP(res, req)
	return res, seen
}

func TestRejectedTokens(t *testing.T) {
	config := fakeDatacenter(t, validUser(membership("w1", nil, "reports:create")))

	expired := userClaims()
	expired["exp"] = time.Now().Add(-time.Minute).Unix()
	unknownIssuer := userClaims()
	unknownIssuer["iss"] = "accounts.google.com"
	unsigned, err := jwt.NewWithClaims(jwt.SigningMethodNone, userClaims()).SignedString(jwt.UnsafeAllowNoneSignatureType)
	if err != nil {
		t.Fatal(err)
	}
	noExpiration, err := jwt.NewWithClaims(jwt.SigningMethodHS256, userClaims()).SignedString([]byte(secret))
	if err != nil {
		t.Fatal(err)
	}

	cases := map[string]string{
		"sem token":          "",
		"lixo":               "abc",
		"outro segredo":      token(t, "outro", userClaims()),
		"expirado":           token(t, secret, expired),
		"emissor inesperado": token(t, secret, unknownIssuer),
		"sem assinatura":     unsigned,
		"sem validade":       noExpiration,
		"usuario sem dados":  token(t, secret, jwt.MapClaims{"iss": "default"}),
		"cliente sem dados":  token(t, secret, jwt.MapClaims{"iss": "integration"}),
	}
	for name, bearer := range cases {
		res, seen := call(config, bearer, []string{"reports:create"})
		if res.Code != http.StatusUnauthorized || seen != nil {
			t.Errorf("%s: status %d, chegou ao handler: %v", name, res.Code, seen != nil)
		}
	}
}

func TestEmptySecretNeverAuthenticates(t *testing.T) {
	config := fakeDatacenter(t, validUser())
	config.JwtSecret = ""
	res, seen := call(config, token(t, secret, userClaims()), nil)
	if res.Code != http.StatusInternalServerError || seen != nil {
		t.Fatalf("status %d, chegou ao handler: %v", res.Code, seen != nil)
	}
}

func TestAgentMustExist(t *testing.T) {
	cases := map[string]struct {
		claims   jwt.MapClaims
		payloads map[string][]object
		status   int
	}{
		"usuario inexistente":       {userClaims(), map[string][]object{"/users": {}}, 401},
		"outro usuario na resposta": {userClaims(), map[string][]object{"/users": {{"uuid": "u2", "validated": true}}}, 401},
		"usuario nao validado":      {userClaims(), map[string][]object{"/users": {{"uuid": "u1", "validated": false}}}, 401},
		"cliente inexistente":       {clientClaims(), map[string][]object{"/integration-clients": {}}, 401},
		"cliente inativo":           {clientClaims(), map[string][]object{"/integration-clients": {{"uuid": "c1", "active": false}}}, 401},
		"datacenter com erro":       {userClaims(), map[string][]object{}, 502},
	}
	for name, c := range cases {
		res, seen := call(fakeDatacenter(t, c.payloads), token(t, secret, c.claims), nil)
		if res.Code != c.status || seen != nil {
			t.Errorf("%s: status %d (esperado %d), chegou ao handler: %v", name, res.Code, c.status, seen != nil)
		}
	}
}

func TestUserRoles(t *testing.T) {
	keys := []string{"reports:create"}
	cases := map[string]struct {
		membership object
		status     int
	}{
		"tem a chave":                 {membership("w1", nil, "reports:create"), 200},
		"workgroupAdm":                {membership("w1", nil, "workgroupAdm"), 200},
		"sysAdm mesmo em unidade":     {membership("w1", "un1", "sysAdm"), 200},
		"outra chave":                 {membership("w1", nil, "common"), 403},
		"chave apenas em uma unidade": {membership("w1", "un1", "reports:create"), 403},
	}
	for name, c := range cases {
		res, _ := call(fakeDatacenter(t, validUser(c.membership)), token(t, secret, userClaims()), keys)
		if res.Code != c.status {
			t.Errorf("%s: status %d (esperado %d)", name, res.Code, c.status)
		}
	}
}

func TestWorkgroupIsolation(t *testing.T) {
	config := fakeDatacenter(t, validUser(
		membership("w1", nil, "reports:create"),
		membership("w2", nil, "common"),
		membership("w3", "un1", "reports:create"),
	))
	res, seen := call(config, token(t, secret, userClaims()), []string{"reports:create"})
	if res.Code != http.StatusOK || seen == nil {
		t.Fatalf("status %d", res.Code)
	}

	access := seen.Access
	if !access.HasInWorkgroup("w1", "reports:create") {
		t.Error("deveria autorizar w1")
	}
	for _, workgroup := range []string{"w2", "w3", "w4", ""} {
		if access.HasInWorkgroup(workgroup, "reports:create") {
			t.Errorf("nao deveria autorizar %q", workgroup)
		}
	}
	if !access.IsMember("w2") || !access.IsMember("w3") || access.IsMember("w4") {
		t.Errorf("membros inesperados: %v", access.Workgroups())
	}
	if access.IsSysAdm() {
		t.Error("nao é sysAdm")
	}
}

func TestIntegrationClient(t *testing.T) {
	config := fakeDatacenter(t, map[string][]object{
		"/integration-clients": {{
			"uuid": "c1", "active": true, "workgroupUuid": "w1", "secret": "hash",
			"authorizations": []object{{"authorizationKey": "reports:create"}},
		}},
	})
	res, seen := call(config, token(t, secret, clientClaims()), []string{"reports:create"})
	if res.Code != http.StatusOK || seen == nil {
		t.Fatalf("status %d", res.Code)
	}
	if seen.User != nil || seen.Client == nil || seen.Client.Secret != "" {
		t.Error("dados do cliente inesperados")
	}
	if !seen.Access.HasInWorkgroup("w1", "reports:create") || seen.Access.HasInWorkgroup("w2", "reports:create") {
		t.Error("isolamento do cliente de integracao falhou")
	}
}

func TestAgentWithoutMemberships(t *testing.T) {
	res, seen := call(fakeDatacenter(t, validUser()), token(t, secret, userClaims()), []string{"reports:create"})
	if res.Code != http.StatusForbidden || seen != nil {
		t.Fatalf("status %d", res.Code)
	}
	if got := (dcauth.Access{}).Workgroups(); got == nil || len(got) != 0 {
		t.Errorf("esperada lista vazia e nao nil: %#v", got)
	}
}
