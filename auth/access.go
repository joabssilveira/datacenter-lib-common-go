package dcauth

// Regras de autorizacao por grupo de trabalho.
// Mesma semantica de datacenter-lib-server-ts/src/authorization/utils.ts:
// QUALQUER ALTERACAO LA DEVE SER REPLICADA AQUI.

import (
	"slices"
	"sort"

	dcmodels "github.com/joabssilveira/datacenter-lib-common-go/models"
)

// Membership é um vinculo do agente (usuario ou cliente de integracao) com um grupo de trabalho.
type Membership struct {
	WorkgroupUUID string
	// preenchido quando o grupo de usuarios é especifico de uma unidade.
	// nesse caso as autorizacoes valem para a unidade e nao para o grupo de trabalho
	WorkgroupUnitUUID string
	Authorizations    []string
}

// Access reune os vinculos do agente. O valor zero nao tem acesso a nada.
type Access struct {
	memberships []Membership
}

func NewAccess(memberships []Membership) Access {
	return Access{memberships: memberships}
}

// AccessFromUserGroups monta o acesso de um usuario.
func AccessFromUserGroups(userGroups []dcmodels.UserGroup) Access {
	var memberships []Membership
	for _, item := range userGroups {
		group := item.UserGroup
		if group == nil || group.WorkgroupUUID == "" {
			continue
		}
		membership := Membership{WorkgroupUUID: group.WorkgroupUUID}
		if group.WorkgroupUnitUUID != nil {
			membership.WorkgroupUnitUUID = *group.WorkgroupUnitUUID
		}
		for _, a := range group.Authorizations {
			membership.Authorizations = append(membership.Authorizations, a.AuthorizationKey)
		}
		memberships = append(memberships, membership)
	}
	return NewAccess(memberships)
}

// AccessFromIntegrationClient monta o acesso de um cliente de integracao, que pertence a um unico grupo de trabalho.
func AccessFromIntegrationClient(client dcmodels.IntegrationClient) Access {
	membership := Membership{WorkgroupUUID: client.WorkgroupUUID}
	for _, a := range client.Authorizations {
		membership.Authorizations = append(membership.Authorizations, a.AuthorizationKey)
	}
	return NewAccess([]Membership{membership})
}

// IsSysAdm: tem a autorizacao sysAdm em qualquer grupo de trabalho ou unidade.
func (a Access) IsSysAdm() bool {
	sysAdm := string(dcmodels.AuthorizationKeysSysAdm)
	return slices.ContainsFunc(a.memberships, func(m Membership) bool {
		return slices.Contains(m.Authorizations, sysAdm)
	})
}

// Workgroups: grupos de trabalho dos quais o agente faz parte, com qualquer autorizacao.
func (a Access) Workgroups() []string {
	return a.collect(func(Membership) bool { return true })
}

// WorkgroupsAuthorized: grupos de trabalho em que o agente tem workgroupAdm ou alguma das chaves.
// Nao considera sysAdm: use IsSysAdm para o acesso irrestrito.
func (a Access) WorkgroupsAuthorized(keys ...string) []string {
	return a.collect(func(m Membership) bool { return m.grantsWorkgroup(keys) })
}

// IsMember: faz parte do grupo de trabalho (ou é sysAdm).
func (a Access) IsMember(workgroupUUID string) bool {
	if workgroupUUID == "" {
		return false
	}
	return a.IsSysAdm() || slices.Contains(a.Workgroups(), workgroupUUID)
}

// HasInWorkgroup: é sysAdm, ou tem workgroupAdm ou alguma das chaves no grupo de trabalho.
func (a Access) HasInWorkgroup(workgroupUUID string, keys ...string) bool {
	if workgroupUUID == "" {
		return false
	}
	return a.IsSysAdm() || slices.Contains(a.WorkgroupsAuthorized(keys...), workgroupUUID)
}

// HasAny: é sysAdm, ou tem workgroupAdm ou alguma das chaves em pelo menos um grupo de trabalho.
// Serve de barreira na rota; o grupo de trabalho do registro deve ser conferido com HasInWorkgroup.
func (a Access) HasAny(keys ...string) bool {
	return a.IsSysAdm() || len(a.WorkgroupsAuthorized(keys...)) > 0
}

func (m Membership) grantsWorkgroup(keys []string) bool {
	if m.WorkgroupUnitUUID != "" {
		return false
	}
	workgroupAdm := string(dcmodels.AuthorizationKeysWorkgroupAdm)
	return slices.ContainsFunc(m.Authorizations, func(key string) bool {
		return key == workgroupAdm || slices.Contains(keys, key)
	})
}

// uuids distintos e ordenados. nunca retorna nil, para um filtro "$in" vazio nao ser omitido
func (a Access) collect(match func(Membership) bool) []string {
	set := map[string]struct{}{}
	for _, m := range a.memberships {
		if m.WorkgroupUUID != "" && match(m) {
			set[m.WorkgroupUUID] = struct{}{}
		}
	}
	result := make([]string, 0, len(set))
	for uuid := range set {
		result = append(result, uuid)
	}
	sort.Strings(result)
	return result
}
