package dcmodels

import (
	"time"

	"gorm.io/gorm"
)

type Model struct {
	CreatedAt time.Time      `json:"created_at" gorm:"column:created_at"`
	UpdatedAt time.Time      `json:"updated_at" gorm:"column:updated_at"`
	DeletedAt gorm.DeletedAt `json:"deleted_at,omitempty" gorm:"column:deleted_at;index"`
	Note      *string        `json:"note,omitempty" gorm:"-"`
}

type Workgroup struct {
	Model
	UUID string `json:"uuid" gorm:"column:uuid;type:uuid;primaryKey"`
	Name string `json:"name" gorm:"column:name"`

	OwnerUuid string `json:"ownerUuid" gorm:"column:owner_uuid"`
	Owner     *User  `json:"owner" gorm:"foreignKey:OwnerUuid;references:UUID"`

	LegalPersons       []LegalPerson       `json:"legalPersons,omitempty" gorm:"foreignKey:WorkgroupUUID;references:UUID"`
	IntegrationClients []IntegrationClient `json:"integrationClients,omitempty" gorm:"foreignKey:WorkgroupUUID;references:UUID"`

	// licenseData?: {
	//   status: CheckLicenseResponseItemStatus,
	// }

	IdentityDocuments []IdentityDocument `json:"identityDocuments,omitempty" gorm:"foreignKey:WorkgroupUUID;references:UUID"`
	UsersGroups       []UsersGroup       `json:"usersGroups,omitempty" gorm:"foreignKey:WorkgroupUUID;references:UUID"`
	WorkgroupUnits    []WorkgroupUnit    `json:"workgroupUnits,omitempty" gorm:"foreignKey:WorkgroupUUID;references:UUID"`

	NationalIdDefaultIdentityDocumentPersonUUID *string           `json:"nationalIdDefaultIdentityDocumentPersonUuid,omitempty" gorm:"column:national_id_default_identity_document_person_uuid"`
	NationalIdDefaultIdentityDocumentPerson     *IdentityDocument `json:"nationalIdDefaultIdentityDocumentPerson,omitempty" gorm:"foreignKey:NationalIdDefaultIdentityDocumentPersonUUID;references:UUID"` // virtual

	NationalIdDefaultIdentityDocumentCompanyUUID *string           `json:"nationalIdDefaultIdentityDocumentCompanyUuid,omitempty" gorm:"column:national_id_default_identity_document_company_uuid"`
	NationalIdDefaultIdentityDocumentCompany     *IdentityDocument `json:"nationalIdDefaultIdentityDocumentCompany,omitempty" gorm:"foreignKey:NationalIdDefaultIdentityDocumentCompanyUUID;references:UUID"` // virtual

	LicenseData *LicenseData `json:"licenseData" gorm:"column:license_data;type:jsonb;serializer:json"`
}

func (Workgroup) TableName() string {
	return "dcenter.workgroups"
}

type WorkgroupUnit struct {
	Model
	LegalPersonUUID string       `json:"legalPersonUuid" gorm:"column:legal_person_uuid;type:uuid;primaryKey"`
	LegalPerson     *LegalPerson `json:"legalPerson,omitempty" gorm:"foreignKey:LegalPersonUUID;references:UUID"`

	WorkgroupUUID string     `json:"workgroupUuid" gorm:"column:workgroup_uuid;type:uuid;primaryKey"`
	Workgroup     *Workgroup `json:"workgroup,omitempty" gorm:"foreignKey:WorkgroupUUID;references:UUID"`

	UsersGroups []UsersGroup `json:"usersGroups,omitempty" gorm:"foreignKey:WorkgroupUnitUUID;references:LegalPersonUUID"`
}

func (WorkgroupUnit) TableName() string {
	return "dcenter.workgroup_units"
}

type User struct {
	Model
	UUID     string  `json:"uuid" gorm:"column:uuid;primaryKey"`
	Name     string  `json:"name" gorm:"column:name"`
	Login    string  `json:"login" gorm:"column:login"`
	Email    string  `json:"email" gorm:"column:email"`
	Pwd      string  `json:"pwd" gorm:"column:pwd"`
	ImageURL *string `json:"imageUrl,omitempty" gorm:"column:image_url"`

	Validated *bool `json:"validated,omitempty" gorm:"column:validated"`

	LegalPersonUUID *string      `json:"legalPersonUuid,omitempty" gorm:"column:legal_person_uuid"`
	LegalPerson     *LegalPerson `json:"legalPerson,omitempty" gorm:"foreignKey:LegalPersonUUID;references:UUID"`

	Groups          []UserGroup        `json:"groups,omitempty" gorm:"foreignKey:UserUUID;references:UUID"`
	ReceivedInvites []UsersGroupInvite `json:"receivedInvites,omitempty" gorm:"foreignKey:TargetUserUUID;references:UUID"`
	SentInvites     []UsersGroupInvite `json:"sentInvites,omitempty" gorm:"foreignKey:UserUUID;references:UUID"`
	Authentications []Authentication   `json:"authentications,omitempty" gorm:"-"`

	Workgroups []Workgroup `json:"workgroups,omitempty" gorm:"foreignKey:OwnerUuid;references:UUID"`
}

func (User) TableName() string {
	return "dcenter.users"
}

func (u *User) ToUserSharedData() UserSharedData {
	sharedData := UserSharedData{}

	sharedData.UUID = u.UUID
	sharedData.Name = u.Name
	sharedData.Login = u.Login
	sharedData.Email = u.Email
	sharedData.Validated = u.Validated
	sharedData.ImageURL = u.ImageURL

	return sharedData
}

type UserSharedData struct {
	UUID      string  `json:"uuid"`
	Name      string  `json:"name"`
	Login     string  `json:"login"`
	Email     string  `json:"email"`
	Validated *bool   `json:"validated,omitempty"`
	ImageURL  *string `json:"imageUrl,omitempty"`
}

type UsersGroup struct {
	Model
	UUID string `json:"uuid" gorm:"column:uuid;primaryKey"`
	Name string `json:"name" gorm:"column:name"`

	WorkgroupUnitUUID *string        `json:"workgroupUnitUuid,omitempty" gorm:"column:workgroup_unit_uuid"`
	WorkgroupUnit     *WorkgroupUnit `json:"workgroupUnit,omitempty" gorm:"foreignKey:WorkgroupUnitUUID;references:LegalPersonUUID"`

	WorkgroupUUID string     `json:"workgroupUuid" gorm:"column:workgroup_uuid"`
	Workgroup     *Workgroup `json:"workgroup,omitempty" gorm:"foreignKey:WorkgroupUUID;references:UUID"`

	Users          []UserGroup               `json:"users,omitempty" gorm:"foreignKey:UserGroupUUID;references:UUID"`
	Authorizations []UsersGroupAuthorization `json:"authorizations,omitempty" gorm:"foreignKey:UserGroupUUID;references:UUID"`
	UsersInvites   []UsersGroupInvite        `json:"usersInvites,omitempty" gorm:"foreignKey:UserGroupUUID;references:UUID"`
}

func (UsersGroup) TableName() string {
	return "dcenter.users_groups"
}

type UserGroup struct {
	Model
	UUID string `json:"uuid" gorm:"column:uuid;primaryKey"`

	UserUUID      string      `json:"userUuid" gorm:"column:user_uuid"`
	User          *User       `json:"user,omitempty" gorm:"foreignKey:UserUUID;references:UUID"`
	UserGroupUUID string      `json:"userGroupUuid" gorm:"column:user_group_uuid"`
	UserGroup     *UsersGroup `json:"userGroup,omitempty" gorm:"foreignKey:UserGroupUUID;references:UUID"`
}

func (UserGroup) TableName() string {
	return "dcenter.user_groups"
}

type UsersGroupInviteStatus int

const (
	UsersGroupInviteStatusPending  UsersGroupInviteStatus = 0
	UsersGroupInviteStatusAccepted UsersGroupInviteStatus = 1
	UsersGroupInviteStatusRefused  UsersGroupInviteStatus = 2
)

type usersGroupInviteStatusUtils struct{}

// UsersGroupInviteStatusUtils equivale à classe estática UsersGroupInviteStatusUtils
// uso: UsersGroupInviteStatusUtils.UsersGroupInviteStatusGetDescription(status)
var UsersGroupInviteStatusUtils = usersGroupInviteStatusUtils{}

func (usersGroupInviteStatusUtils) UsersGroupInviteStatusGetDescription(status UsersGroupInviteStatus) string {
	if status == UsersGroupInviteStatusPending {
		return "Pendente"
	}
	if status == UsersGroupInviteStatusAccepted {
		return "Aceito"
	}
	return "Negado"
}

func (usersGroupInviteStatusUtils) UsersGroupInviteStatusGetUiMaterialChipColor(status UsersGroupInviteStatus) string {
	if status == UsersGroupInviteStatusPending {
		return "warning"
	}
	if status == UsersGroupInviteStatusAccepted {
		return "success"
	}
	return "error"
}

type UsersGroupInvite struct {
	Model
	UUID           string                 `json:"uuid" gorm:"column:uuid;primaryKey"`
	UserUUID       string                 `json:"userUuid" gorm:"column:user_uuid"`
	User           *User                  `json:"user,omitempty" gorm:"foreignKey:UserUUID;references:UUID"`
	TargetUserUUID string                 `json:"targetUserUuid" gorm:"column:target_user_uuid"`
	TargetUser     *User                  `json:"targetUser,omitempty" gorm:"foreignKey:TargetUserUUID;references:UUID"`
	UserGroupUUID  string                 `json:"userGroupUuid" gorm:"column:user_group_uuid"`
	UserGroup      *UsersGroup            `json:"userGroup,omitempty" gorm:"foreignKey:UserGroupUUID;references:UUID"`
	DtUnix         int64                  `json:"dtUnix" gorm:"column:dt_unix"`
	Status         UsersGroupInviteStatus `json:"status" gorm:"column:status"`
}

func (UsersGroupInvite) TableName() string {
	return "dcenter.users_group_invites"
}

// AUTHORIZATION...

// ESSE MODELO DEVE TER A COLECAO REIMPLEMENTADA NOS APPS QUE CONECTAM NO DCENTER
// EX. A DEFINICAO DAS AUTORIZACOES REFERENTES AO APP ESCOLAR DEVEM FICAR NA LIB DO ESCOLAR
// EX. A DEFINICAO DAS AUTORIZACOES REFERENTES AO APP MESSENGER DEVEM FICAR NA LIB DO MESSENGER
type Authorization struct {
	Model
	Key         string `json:"key" gorm:"column:key;primaryKey"`
	Description string `json:"description" gorm:"column:description"`
	Group       string `json:"group" gorm:"column:group"`

	UsersGroups []UsersGroupAuthorization `json:"usersGroups,omitempty" gorm:"foreignKey:AuthorizationKey;references:Key"`
}

func (Authorization) TableName() string {
	return "dcenter.authorizations"
}

// ESSE MODELO DEVE TER A COLECAO REIMPLEMENTADA NOS APPS QUE CONECTAM NO DCENTER
// EX. A RELACAO ENTRE OS GRUPOS DE USUARIOS E AS AUTORIZACOES REFERENTES AO APP ESCOLAR DEVEM FICAR NA LIB DO ESCOLAR
// EX. A RELACAO ENTRE OS GRUPOS DE USUARIOS E AS AUTORIZACOES REFERENTES AO APP MESSENGER DEVEM FICAR NA LIB DO MESSENGER
type UsersGroupAuthorization struct {
	Model
	UUID string `json:"uuid" gorm:"column:uuid;primaryKey"`

	AuthorizationKey string         `json:"authorizationKey" gorm:"column:authorization_key"`
	Authorization    *Authorization `json:"authorization,omitempty" gorm:"foreignKey:AuthorizationKey;references:Key"`
	UserGroupUUID    string         `json:"userGroupUuid" gorm:"column:user_group_uuid"`
	UserGroup        *UsersGroup    `json:"userGroup,omitempty" gorm:"foreignKey:UserGroupUUID;references:UUID"`
}

func (UsersGroupAuthorization) TableName() string {
	return "dcenter.users_group_authorizations"
}

// ...AUTHORIZATION

type IntegrationClient struct {
	Model
	UUID string `json:"uuid" gorm:"column:uuid;primaryKey"`

	WorkgroupUUID string     `json:"workgroupUuid" gorm:"column:workgroup_uuid"`
	Workgroup     *Workgroup `json:"workgroup,omitempty" gorm:"foreignKey:WorkgroupUUID;references:UUID"`

	Name   string `json:"name" gorm:"column:name"`
	Secret string `json:"secret" gorm:"column:secret"`
	Active *bool  `json:"active,omitempty" gorm:"column:active"`

	Authorizations []IntegrationClientAuthorization `json:"authorizations,omitempty" gorm:"foreignKey:IntegrationClientUUID;references:UUID"`
}

func (IntegrationClient) TableName() string {
	return "dcenter.integration_clients"
}

type IntegrationClientAuthorization struct {
	Model
	UUID                  string             `json:"uuid" gorm:"column:uuid;primaryKey"`
	AuthorizationKey      string             `json:"authorizationKey" gorm:"column:authorization_key"`
	Authorization         *Authorization     `json:"authorization,omitempty" gorm:"foreignKey:AuthorizationKey;references:Key"`
	IntegrationClientUUID string             `json:"integrationClientUuid" gorm:"column:integration_client_uuid"`
	IntegrationClient     *IntegrationClient `json:"integrationClient,omitempty" gorm:"foreignKey:IntegrationClientUUID;references:UUID"`
}

func (IntegrationClientAuthorization) TableName() string {
	return "dcenter.integration_client_authorizations"
}

type AgentType int

const (
	AgentTypeUser              AgentType = 0
	AgentTypeIntegrationClient AgentType = 1
)

type Agent struct {
	UUID string    `json:"uuid"`
	Type AgentType `json:"type"`
	// Data: IUserSharedData | IIntegrationClient
	Data any `json:"data,omitempty"`
}
