package dcmodels

type AuthorizationKeys string

const (
	AuthorizationKeySysAdm           AuthorizationKeys = "sysAdm"
	AuthorizationKeyWorkgroupAdm     AuthorizationKeys = "workgroupAdm"
	AuthorizationKeyWorkgroupUnitAdm AuthorizationKeys = "workgroupUnitAdm"
	AuthorizationKeyUsersAdm         AuthorizationKeys = "usersAdm"
)

type AuthorizationOptions struct {
	Key         string `json:"key"`
	Description string `json:"description"`
	Group       string `json:"group"`
}

var Authorizations = map[AuthorizationKeys]AuthorizationOptions{
	AuthorizationKeySysAdm: {
		Key:         string(AuthorizationKeySysAdm),
		Description: "SysAdm",
	},
	AuthorizationKeyWorkgroupAdm: {
		Key:         string(AuthorizationKeyWorkgroupAdm),
		Description: "Administrador do Grupo de Trabalho",
	},
	AuthorizationKeyWorkgroupUnitAdm: {
		Key:         string(AuthorizationKeyWorkgroupUnitAdm),
		Description: "Administrador da Unidade",
	},
	AuthorizationKeyUsersAdm: {
		Key:         string(AuthorizationKeyUsersAdm),
		Description: "Administrador de Usuários",
	},
}
