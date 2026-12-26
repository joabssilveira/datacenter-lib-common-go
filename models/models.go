package dcmodels

type Model struct {
	CreatedAt string  `json:"created_at"`
	UpdatedAt string  `json:"updated_at"`
	DeletedAt *string `json:"deleted_at,omitempty"`
	Note      *string `json:"note,omitempty"`
}

type Workgroup struct {
	Model
	UUID string `json:"uuid"`
	Name string `json:"name"`

	OwnerUuid string `json:"ownerUuid"`
	Owner     *User  `json:"owner"`

	LegalPersons       []LegalPerson       `json:"legalPersons,omitempty"`
	IntegrationClients []IntegrationClient `json:"integrationClients,omitempty"`

	// licenseData?: {
	//   status: CheckLicenseResponseItemStatus,
	// }

	IdentityDocuments []IdentityDocument `json:"identityDocuments,omitempty"`
	UsersGroups       []UsersGroup       `json:"usersGroups,omitempty"`
	WorkgroupUnits    []WorkgroupUnit    `json:"workgroupUnits,omitempty"`

	NationalIdDefaultIdentityDocumentPersonUUID *string           `json:"nationalIdDefaultIdentityDocumentPersonUuid,omitempty"`
	NationalIdDefaultIdentityDocumentPerson     *IdentityDocument `json:"nationalIdDefaultIdentityDocumentPerson,omitempty"` // virtual

	NationalIdDefaultIdentityDocumentCompanyUUID *string           `json:"nationalIdDefaultIdentityDocumentCompanyUuid,omitempty"`
	NationalIdDefaultIdentityDocumentCompany     *IdentityDocument `json:"nationalIdDefaultIdentityDocumentCompany,omitempty"` // virtual

	LicenseData *LicenseData `json:"licenseData"`
}

type WorkgroupUnit struct {
	Model
	LegalPersonUUID string       `json:"legalPersonUuid"`
	LegalPerson     *LegalPerson `json:"legalPerson,omitempty"`

	WorkgroupUUID string     `json:"workgroupUuid"`
	Workgroup     *Workgroup `json:"workgroup,omitempty"`

	UsersGroups []UsersGroup `json:"usersGroups,omitempty"`
}

type User struct {
	Model
	UUID     string  `json:"uuid"`
	Name     string  `json:"name"`
	Login    string  `json:"login"`
	Email    string  `json:"email"`
	Pwd      string  `json:"pwd"`
	ImageURL *string `json:"imageUrl,omitempty"`

	Validated *bool `json:"validated,omitempty"`

	LegalPersonUUID *string      `json:"legalPersonUuid,omitempty"`
	LegalPerson     *LegalPerson `json:"legalPerson,omitempty"`

	Groups          []UserGroup        `json:"groups,omitempty"`
	ReceivedInvites []UsersGroupInvite `json:"receivedInvites,omitempty"`
	SentInvites     []UsersGroupInvite `json:"sentInvites,omitempty"`
	Authentications []Authentication   `json:"authentications,omitempty"`

	Workgroups []Workgroup `json:"workgroups,omitempty"`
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
	UUID string `json:"uuid"`
	Name string `json:"name"`

	WorkgroupUnitUUID *string        `json:"workgroupUnitUuid,omitempty"`
	WorkgroupUnit     *WorkgroupUnit `json:"workgroupUnit,omitempty"`

	WorkgroupUUID string     `json:"workgroupUuid"`
	Workgroup     *Workgroup `json:"workgroup,omitempty"`

	Users          []UserGroup               `json:"users,omitempty"`
	Authorizations []UsersGroupAuthorization `json:"authorizations,omitempty"`
	UsersInvites   []UsersGroupInvite        `json:"usersInvites,omitempty"`
}

type UserGroup struct {
	Model
	UUID string `json:"uuid"`

	UserUUID      string      `json:"userUuid"`
	User          *User       `json:"user,omitempty"`
	UserGroupUUID string      `json:"userGroupUuid"`
	UserGroup     *UsersGroup `json:"userGroup,omitempty"`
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
	UUID           string                 `json:"uuid"`
	UserUUID       string                 `json:"userUuid"`
	User           *User                  `json:"user,omitempty"`
	TargetUserUUID string                 `json:"targetUserUuid"`
	TargetUser     *User                  `json:"targetUser,omitempty"`
	UserGroupUUID  string                 `json:"userGroupUuid"`
	UserGroup      *UsersGroup            `json:"userGroup,omitempty"`
	DtUnix         int64                  `json:"dtUnix"`
	Status         UsersGroupInviteStatus `json:"status"`
}

// AUTHORIZATION...

// ESSE MODELO DEVE TER A COLECAO REIMPLEMENTADA NOS APPS QUE CONECTAM NO DCENTER
// EX. A DEFINICAO DAS AUTORIZACOES REFERENTES AO APP ESCOLAR DEVEM FICAR NA LIB DO ESCOLAR
// EX. A DEFINICAO DAS AUTORIZACOES REFERENTES AO APP MESSENGER DEVEM FICAR NA LIB DO MESSENGER
type Authorization struct {
	Model
	Key         string `json:"key"`
	Description string `json:"description"`

	UsersGroups []UsersGroupAuthorization `json:"usersGroups,omitempty"`
}

// ESSE MODELO DEVE TER A COLECAO REIMPLEMENTADA NOS APPS QUE CONECTAM NO DCENTER
// EX. A RELACAO ENTRE OS GRUPOS DE USUARIOS E AS AUTORIZACOES REFERENTES AO APP ESCOLAR DEVEM FICAR NA LIB DO ESCOLAR
// EX. A RELACAO ENTRE OS GRUPOS DE USUARIOS E AS AUTORIZACOES REFERENTES AO APP MESSENGER DEVEM FICAR NA LIB DO MESSENGER
type UsersGroupAuthorization struct {
	Model
	UUID string `json:"uuid"`

	AuthorizationKey string         `json:"authorizationKey"`
	Authorization    *Authorization `json:"authorization,omitempty"`
	UserGroupUUID    string         `json:"userGroupUuid"`
	UserGroup        *UsersGroup    `json:"userGroup,omitempty"`
}

// ...AUTHORIZATION

type IntegrationClient struct {
	Model
	UUID string `json:"uuid"`

	WorkgroupUUID string     `json:"workgroupUuid"`
	Workgroup     *Workgroup `json:"workgroup,omitempty"`

	Name   string `json:"name"`
	Secret string `json:"secret"`
	Active *bool  `json:"active,omitempty"`

	Authorizations []IntegrationClientAuthorization `json:"authorizations,omitempty"`
}

type IntegrationClientAuthorization struct {
	Model
	UUID                  string             `json:"uuid"`
	AuthorizationKey      string             `json:"authorizationKey"`
	Authorization         *Authorization     `json:"authorization,omitempty"`
	IntegrationClientUUID string             `json:"integrationClientUuid"`
	IntegrationClient     *IntegrationClient `json:"integrationClient,omitempty"`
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
