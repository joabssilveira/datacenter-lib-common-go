package dcmodels

import "time"

type LegalPersonTypes string

const (
	LegalPersonTypesPerson  LegalPersonTypes = "person"
	LegalPersonTypesCompany LegalPersonTypes = "company"
)

type LegalPersonTypeOption struct {
	Desc           string
	AdditionalDesc string
}

type LegalPerson struct {
	Model
	UUID string           `json:"uuid" gorm:"column:uuid;type:uuid;primaryKey"`
	Type LegalPersonTypes `json:"type" gorm:"column:type"`
	Name string           `json:"name" gorm:"column:name"`

	NationalID                     string            `json:"nationalId" gorm:"column:national_id"`
	NationalIDIdentityDocumentUUID string            `json:"nationalIdIdentityDocumentUuid" gorm:"column:national_id_identity_document_uuid"`
	NationalIDIdentityDocument     *IdentityDocument `json:"nationalIdIdentityDocument,omitempty" gorm:"foreignKey:NationalIDIdentityDocumentUUID;references:UUID"`

	Phone1 string  `json:"phone1" gorm:"column:phone1"`
	Phone2 *string `json:"phone2,omitempty" gorm:"column:phone2"`
	Email  *string `json:"email,omitempty" gorm:"column:email"`

	IdentityDocuments []LegalPersonIdentityDocument `json:"identityDocuments,omitempty" gorm:"foreignKey:LegalPersonUUID;references:UUID"`
	Addresses         []LegalPersonAddress          `json:"addresses,omitempty" gorm:"foreignKey:LegalPersonUUID;references:UUID"`
	PersonData        *Person                       `json:"personData,omitempty" gorm:"foreignKey:LegalPersonUUID;references:UUID"`
	CompanyData       *Company                      `json:"companyData,omitempty" gorm:"foreignKey:LegalPersonUUID;references:UUID"`

	WorkgroupUUID string     `json:"workgroupUuid" gorm:"column:workgroup_uuid;type:uuid;primaryKey"`
	Workgroup     *Workgroup `json:"workgroup,omitempty" gorm:"foreignKey:WorkgroupUUID;references:UUID"`

	WorkgroupUnit *WorkgroupUnit `json:"workgroupUnit,omitempty" gorm:"foreignKey:LegalPersonUUID;references:UUID"`

	Users []User `json:"users,omitempty" gorm:"foreignKey:LegalPersonUUID;references:UUID"`
}

func (LegalPerson) TableName() string {
	return "dcenter.legal_persons"
}

type LegalPersonAddress struct {
	Model
	CrudStatus
	UUID string `json:"uuid" gorm:"column:uuid;primaryKey"`

	LegalPersonUUID string       `json:"legalPersonUuid" gorm:"column:legal_person_uuid"`
	LegalPerson     *LegalPerson `json:"legalPerson,omitempty" gorm:"foreignKey:LegalPersonUUID;references:UUID"`

	GeographicRegionUuid string            `json:"geographic_region_uuid,omitempty" gorm:"column:geographic_region_uuid"`
	GeographicRegion     *GeographicRegion `json:"geographic_region,omitempty" gorm:"foreignKey:GeographicRegionUuid;references:Uuid"`

	Street       string  `json:"street" gorm:"column:street"`
	Number       string  `json:"number" gorm:"column:number"`
	Neighborhood string  `json:"neighborhood" gorm:"column:neighborhood"`
	Complement   *string `json:"complement,omitempty" gorm:"column:complement"`
	PostalCode   string  `json:"postalCode" gorm:"column:postal_code"`
	Reference    *string `json:"reference,omitempty" gorm:"column:reference"`
}

func (LegalPersonAddress) TableName() string {
	return "dcenter.legal_person_addresses"
}

// DEFINICAO DOS DOCUMENTOS (TIPOS DE DOCUMENTOS) UTILIZADOS PELAS LEGAL PERSONS (RG, CNH)
type IdentityDocument struct {
	Model
	UUID string `json:"uuid" gorm:"column:uuid;primaryKey"`

	WorkgroupUUID string     `json:"workgroupUuid" gorm:"column:workgroup_uuid"`
	Workgroup     *Workgroup `json:"workgroup,omitempty" gorm:"foreignKey:WorkgroupUUID;references:UUID"`

	Name string `json:"name" gorm:"column:name"`

	LegalPersonType *LegalPersonTypes `json:"legalPersonType,omitempty" gorm:"column:legal_person_type"`

	ValidationRegex *string           `json:"validationRegex,omitempty" gorm:"column:validation_regex"`
	Mask            *string           `json:"mask,omitempty" gorm:"column:mask"`
	Replacement     map[string]string `json:"replacement,omitempty" gorm:"column:replacement;type:jsonb;serializer:json"`

	LegalPersonIdentityDocuments []LegalPersonIdentityDocument `json:"legalPersonIdentityDocuments,omitempty" gorm:"foreignKey:IdentityDocumentUUID;references:UUID"`
	LegalPersons                 []LegalPerson                 `json:"legalPersons,omitempty" gorm:"foreignKey:NationalIDIdentityDocumentUUID;references:UUID"`
}

func (IdentityDocument) TableName() string {
	return "dcenter.identity_documents"
}

// ORGAOS EMISSORES DE DOCUMENTOS (TABELA DE SISTEMA)
type IdentityDocumentIssuer struct {
	Model
	UUID                         string                        `json:"uuid" gorm:"column:uuid;primaryKey"`
	Name                         string                        `json:"name" gorm:"column:name"`
	Code                         *string                       `json:"code,omitempty" gorm:"column:code"`
	LegalPersonIdentityDocuments []LegalPersonIdentityDocument `json:"legalPersonIdentityDocuments,omitempty" gorm:"foreignKey:IdentityDocumentIssuerUUID;references:UUID"`
}

func (IdentityDocumentIssuer) TableName() string {
	return "dcenter.identity_document_issuers"
}

// INSTANCIAS DOS DOCUMENTOS DAS ENTIDADES (RG DE JOAO)
type LegalPersonIdentityDocument struct {
	Model
	CrudStatus
	UUID string `json:"uuid" gorm:"column:uuid;primaryKey"`

	LegalPersonUUID string       `json:"legalPersonUuid" gorm:"column:legal_person_uuid"`
	LegalPerson     *LegalPerson `json:"legalPerson,omitempty" gorm:"foreignKey:LegalPersonUUID;references:UUID"`

	IdentityDocumentUUID string            `json:"identityDocumentUuid" gorm:"column:identity_document_uuid"`
	IdentityDocument     *IdentityDocument `json:"identityDocument,omitempty" gorm:"foreignKey:IdentityDocumentUUID;references:UUID"`

	IdentityDocumentIssuerUUID string                  `json:"identityDocumentIssuerUuid" gorm:"column:identity_document_issuer_uuid"`
	IdentityDocumentIssuer     *IdentityDocumentIssuer `json:"identityDocumentIssuer,omitempty" gorm:"foreignKey:IdentityDocumentIssuerUUID;references:UUID"`

	Value     string     `json:"value" gorm:"column:value"`
	IssuedAt  *time.Time `json:"issuedAt,omitempty" gorm:"column:issued_at"`
	ExpiresAt *time.Time `json:"expiresAt,omitempty" gorm:"column:expires_at"`
}

func (LegalPersonIdentityDocument) TableName() string {
	return "dcenter.legal_person_identity_documents"
}

type Gender string

const (
	GenderMale   Gender = "male"
	GenderFemale Gender = "female"
	GenderOther  Gender = "other"
)

type MaritalStatus string

const (
	MaritalStatusSingle     MaritalStatus = "single"
	MaritalStatusMarried    MaritalStatus = "married"
	MaritalStatusDivorced   MaritalStatus = "divorced"
	MaritalStatusWidowed    MaritalStatus = "widowed"
	MaritalStatusCivilUnion MaritalStatus = "civil_union"
)

// ETINIAS (TABELA DE SISTEMA)
type Ethnicity struct {
	Model
	UUID string `json:"uuid" gorm:"column:uuid;primaryKey"`

	Name        string `json:"name" gorm:"column:name"`
	Description string `json:"description" gorm:"column:description"`

	Persons []Person `json:"persons,omitempty" gorm:"foreignKey:EthnicityUUID;references:UUID"` // virtual
}

func (Ethnicity) TableName() string {
	return "dcenter.ethnicities"
}

type Handedness string

const (
	HandednessRight        Handedness = "right"
	HandednessLeft         Handedness = "left"
	HandednessAmbidextrous Handedness = "ambidextrous"
)

// PESSOA FISICA
type Person struct {
	Model
	PersonHealth
	LegalPersonUUID string       `json:"legalPersonUuid" gorm:"column:legal_person_uuid;primaryKey"`
	LegalPerson     *LegalPerson `json:"legalPerson,omitempty" gorm:"foreignKey:LegalPersonUUID;references:UUID"`

	EthnicityUUID *string    `json:"ethnicityUuid,omitempty" gorm:"column:ethnicity_uuid"`
	Ethnicity     *Ethnicity `json:"ethnicity,omitempty" gorm:"foreignKey:EthnicityUUID;references:UUID"`

	DateOfBirth *time.Time `json:"dateOfBirth,omitempty" gorm:"column:date_of_birth"`
	Gender      *Gender    `json:"gender,omitempty" gorm:"column:gender"`
	BirthCity   *string    `json:"birthCity,omitempty" gorm:"column:birth_city"`

	FatherLegalPersonUUID *string      `json:"fatherLegalPersonUuid,omitempty" gorm:"column:father_legal_person_uuid"`
	Father                *LegalPerson `json:"father,omitempty" gorm:"foreignKey:FatherLegalPersonUUID;references:UUID"`

	MotherLegalPersonUUID *string      `json:"motherLegalPersonUuid,omitempty" gorm:"column:mother_legal_person_uuid"`
	Mother                *LegalPerson `json:"mother,omitempty" gorm:"foreignKey:MotherLegalPersonUUID;references:UUID"`

	MaritalStatus *MaritalStatus `json:"maritalStatus,omitempty" gorm:"column:marital_status"`
	Occupation    *string        `json:"occupation,omitempty" gorm:"column:occupation"`
	Handedness    *Handedness    `json:"handedness,omitempty" gorm:"column:handedness"`
}

func (Person) TableName() string {
	return "dcenter.persons"
}

type PersonHealth struct {
	BloodType *BloodType `json:"bloodType,omitempty" gorm:"column:blood_type"`

	HealthInsuranceName   *string `json:"healthInsuranceName,omitempty" gorm:"column:health_insurance_name"`
	HealthInsuranceNumber *string `json:"healthInsuranceNumber,omitempty" gorm:"column:health_insurance_number"`

	EmergencyInstructions *string `json:"emergencyInstructions,omitempty" gorm:"column:emergency_instructions"`

	HealthConditions []PersonHealthCondition `json:"healthConditions,omitempty" gorm:"foreignKey:PersonUUID;references:LegalPersonUUID"` // virtual
	Medications      []PersonMedication      `json:"medications,omitempty" gorm:"foreignKey:PersonUUID;references:LegalPersonUUID"`      // virtual
}

type BloodType string

const (
	BloodTypeAPlus   BloodType = "A+"
	BloodTypeAMinus  BloodType = "A-"
	BloodTypeBPlus   BloodType = "B+"
	BloodTypeBMinus  BloodType = "B-"
	BloodTypeABPlus  BloodType = "AB+"
	BloodTypeABMinus BloodType = "AB-"
	BloodTypeOPlus   BloodType = "O+"
	BloodTypeOMinus  BloodType = "O-"
)

type HealthConditionType string

const (
	HealthConditionTypeAllergy             HealthConditionType = "allergy"
	HealthConditionTypeMedicalCondition    HealthConditionType = "medical_condition"
	HealthConditionTypeDisability          HealthConditionType = "disability"
	HealthConditionTypePhysicalRestriction HealthConditionType = "physical_restriction"
	HealthConditionTypeOther               HealthConditionType = "other"
)

// CATALOGO DE CONDICOES MEDICAS
type HealthConditionCatalog struct {
	Model
	UUID string `json:"uuid" gorm:"column:uuid;primaryKey"`

	WorkgroupUUID string     `json:"workgroupUuid" gorm:"column:workgroup_uuid"`
	Workgroup     *Workgroup `json:"workgroup,omitempty" gorm:"foreignKey:WorkgroupUUID;references:UUID"`

	Name        string              `json:"name" gorm:"column:name"`
	Type        HealthConditionType `json:"type" gorm:"column:type"`
	Description *string             `json:"description,omitempty" gorm:"column:description"`

	Persons []PersonHealthCondition `json:"persons,omitempty" gorm:"foreignKey:HealthConditionCatalogUUID;references:UUID"` // virtual
}

func (HealthConditionCatalog) TableName() string {
	return "dcenter.health_condition_catalogs"
}

type PersonHealthCondition struct {
	Model
	CrudStatus
	UUID string `json:"uuid" gorm:"column:uuid;primaryKey"`

	PersonUUID string  `json:"personUuid" gorm:"column:person_uuid"`
	Person     *Person `json:"person,omitempty" gorm:"foreignKey:PersonUUID;references:LegalPersonUUID"` // virtual

	HealthConditionCatalogUUID string                  `json:"healthConditionCatalogUuid" gorm:"column:health_condition_catalog_uuid"`
	HealthConditionCatalog     *HealthConditionCatalog `json:"healthConditionCatalog,omitempty" gorm:"foreignKey:HealthConditionCatalogUUID;references:UUID"` // virtual

	Note *string `json:"note,omitempty" gorm:"column:note"`
}

func (PersonHealthCondition) TableName() string {
	return "dcenter.person_health_conditions"
}

// MEDICAMENTOS
type Medication struct {
	Model
	UUID string `json:"uuid" gorm:"column:uuid;primaryKey"`

	WorkgroupUUID string     `json:"workgroupUuid" gorm:"column:workgroup_uuid"`
	Workgroup     *Workgroup `json:"workgroup,omitempty" gorm:"foreignKey:WorkgroupUUID;references:UUID"`

	Name string `json:"name" gorm:"column:name"`

	Persons []PersonMedication `json:"persons,omitempty" gorm:"foreignKey:MedicationUUID;references:UUID"` // virtual
}

func (Medication) TableName() string {
	return "dcenter.medications"
}

type PersonMedication struct {
	Model
	CrudStatus
	UUID string `json:"uuid" gorm:"column:uuid;primaryKey"`

	PersonUUID string  `json:"personUuid" gorm:"column:person_uuid"`
	Person     *Person `json:"person,omitempty" gorm:"foreignKey:PersonUUID;references:LegalPersonUUID"` // virtual

	MedicationUUID string      `json:"medicationUuid" gorm:"column:medication_uuid"`
	Medication     *Medication `json:"medication,omitempty" gorm:"foreignKey:MedicationUUID;references:UUID"` // virtual

	Note *string `json:"note,omitempty" gorm:"column:note"`
}

func (PersonMedication) TableName() string {
	return "dcenter.person_medications"
}

type Company struct {
	Model
	LegalPersonUUID string       `json:"legalPersonUuid" gorm:"column:legal_person_uuid;primaryKey"`
	LegalPerson     *LegalPerson `json:"legalPerson,omitempty" gorm:"foreignKey:LegalPersonUUID;references:UUID"`

	TradeName        *string    `json:"tradeName,omitempty" gorm:"column:trade_name"`
	RegistrationDate *time.Time `json:"registrationDate,omitempty" gorm:"column:registration_date"`
}

func (Company) TableName() string {
	return "dcenter.companies"
}

// CrudStatusType espelha o CrudModelStatusType de datacenter-lib-react-ts.
type CrudStatusType int

const (
	CrudStatusTypeCreated CrudStatusType = iota
	CrudStatusTypeUpdated
	CrudStatusTypeDeleted
)

// CrudStatus recebe o que a tela fez com um item de lista. Nao vai pro banco nem volta nas consultas.
type CrudStatus struct {
	Status *CrudStatusType `json:"_status,omitempty" gorm:"-"`
}

func (s CrudStatus) Removed() bool {
	return s.Status != nil && *s.Status == CrudStatusTypeDeleted
}
