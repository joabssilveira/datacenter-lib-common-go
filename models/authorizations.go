package dcmodels

type AuthorizationKeys string

const (
	AuthorizationKeysSysAdm           AuthorizationKeys = "sysAdm"
	AuthorizationKeysWorkgroupAdm     AuthorizationKeys = "workgroupAdm"
	AuthorizationKeysWorkgroupUnitAdm AuthorizationKeys = "workgroupUnitAdm"
	AuthorizationKeysUsersAdm         AuthorizationKeys = "usersAdm"

	AuthorizationKeysCommon AuthorizationKeys = "common"
)

type StrictOmitAuthorization struct {
	Key         string `json:"key"`
	Description string `json:"description"`
}

var Authorizations = map[AuthorizationKeys]StrictOmitAuthorization{
	AuthorizationKeysSysAdm: {
		Key:         string(AuthorizationKeysSysAdm),
		Description: "SysAdm",
	},
	AuthorizationKeysWorkgroupAdm: {
		Key:         string(AuthorizationKeysWorkgroupAdm),
		Description: "Administrador do Grupo de Trabalho",
	},
	AuthorizationKeysWorkgroupUnitAdm: {
		Key:         string(AuthorizationKeysWorkgroupUnitAdm),
		Description: "Administrador da Unidade",
	},
	AuthorizationKeysUsersAdm: {
		Key:         string(AuthorizationKeysUsersAdm),
		Description: "Administrador de Usuários",
	},
	AuthorizationKeysCommon: {
		Key:         string(AuthorizationKeysCommon),
		Description: "Permissão Básica",
	},
}
