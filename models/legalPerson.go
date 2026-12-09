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

var LegalPersonTypeOptions = map[LegalPersonTypes]LegalPersonTypeOption{
	LegalPersonTypesPerson: {
		Desc:           "Pessoa Física",
		AdditionalDesc: "",
	},
	LegalPersonTypesCompany: {
		Desc:           "Pessoa Jurídica",
		AdditionalDesc: "",
	},
}

type LegalPerson struct {
	Model
	UUID string           `json:"uuid"`
	Type LegalPersonTypes `json:"type"`
	Name string           `json:"name"`

	NationalID                     string            `json:"nationalId"`
	NationalIDIdentityDocumentUUID string            `json:"nationalIdIdentityDocumentUuid"`
	NationalIDIdentityDocument     *IdentityDocument `json:"nationalIdIdentityDocument,omitempty"`

	Phone1 string  `json:"phone1"`
	Phone2 *string `json:"phone2,omitempty"`
	Email  *string `json:"email,omitempty"`

	IdentityDocuments []LegalPersonIdentityDocument `json:"identityDocuments,omitempty"`
	Addresses         []LegalPersonAddress          `json:"addresses,omitempty"`
	PersonData        *Person                       `json:"personData,omitempty"`
	CompanyData       *Company                      `json:"companyData,omitempty"`

	WorkgroupUUID string     `json:"workgroupUuid"`
	Workgroup     *Workgroup `json:"workgroup,omitempty"`

	WorkgroupUnit *WorkgroupUnit `json:"workgroupUnit,omitempty"`

	Users []User `json:"users,omitempty"`
}

// novo
type LegalPersonAddress struct {
	UUID string `json:"uuid"`

	LegalPersonUUID string       `json:"legalPersonUuid"`
	LegalPerson     *LegalPerson `json:"legalPerson,omitempty"`

	// TODO: geographic_region

	Street       string  `json:"street"`
	Number       string  `json:"number"`
	Neighborhood string  `json:"neighborhood"`
	Complement   *string `json:"complement,omitempty"`
	PostalCode   string  `json:"postalCode"`
	Reference    *string `json:"reference,omitempty"`
}

// novo
// DEFINICAO DOS DOCUMENTOS (TIPOS DE DOCUMENTOS) UTILIZADOS PELAS LEGAL PERSONS (RG, CNH)
type IdentityDocument struct {
	Model
	UUID string `json:"uuid"`

	WorkgroupUUID string     `json:"workgroupUuid"`
	Workgroup     *Workgroup `json:"workgroup,omitempty"`

	Name string `json:"name"`

	LegalPersonType *LegalPersonTypes `json:"legalPersonType,omitempty"`

	ValidationRegex *string           `json:"validationRegex,omitempty"`
	Mask            *string           `json:"mask,omitempty"`
	Replacement     map[string]string `json:"replacement,omitempty"`

	LegalPersonIdentityDocuments []LegalPersonIdentityDocument `json:"legalPersonIdentityDocuments,omitempty"`
	LegalPersons                 []LegalPerson                 `json:"legalPersons,omitempty"`
}

// novo
// ORGAOS EMISSORES DE DOCUMENTOS (TABELA DE SISTEMA)
type IdentityDocumentIssuer struct {
	UUID                         string                        `json:"uuid"`
	Name                         string                        `json:"name"`
	Code                         *string                       `json:"code,omitempty"`
	LegalPersonIdentityDocuments []LegalPersonIdentityDocument `json:"legalPersonIdentityDocuments,omitempty"`
}

// novo
// INSTANCIAS DOS DOCUMENTOS DAS ENTIDADES (RG DE JOAO)
type LegalPersonIdentityDocument struct {
	UUID string `json:"uuid"`

	LegalPersonUUID string       `json:"legalPersonUuid"`
	LegalPerson     *LegalPerson `json:"legalPerson,omitempty"`

	IdentityDocumentUUID string            `json:"identityDocumentUuid"`
	IdentityDocument     *IdentityDocument `json:"identityDocument,omitempty"`

	IdentityDocumentIssuerUUID string                  `json:"identityDocumentIssuerUuid"`
	IdentityDocumentIssuer     *IdentityDocumentIssuer `json:"identityDocumentIssuer,omitempty"`

	Value     string     `json:"value"`
	IssuedAt  *time.Time `json:"issuedAt,omitempty"`
	ExpiresAt *time.Time `json:"expiresAt,omitempty"`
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

// novo
// ETINIAS (TABELA DE SISTEMA)
type Ethnicity struct {
	UUID string `json:"uuid"`

	Name        string `json:"name"`
	Description string `json:"description"`

	Persons []Person `json:"persons,omitempty"` // virtual
}

type Handedness string

const (
	HandednessRight        Handedness = "right"
	HandednessLeft         Handedness = "left"
	HandednessAmbidextrous Handedness = "ambidextrous"
)

// novo
// PESSOA FISICA
// novo
type Person struct {
	PersonHealth
	LegalPersonUUID string       `json:"legalPersonUuid"`
	LegalPerson     *LegalPerson `json:"legalPerson,omitempty"`

	EthnicityUUID *string    `json:"ethnicityUuid,omitempty"`
	Ethnicity     *Ethnicity `json:"ethnicity,omitempty"`

	DateOfBirth *time.Time `json:"dateOfBirth,omitempty"`
	Gender      *Gender    `json:"gender,omitempty"`
	BirthCity   *string    `json:"birthCity,omitempty"`

	FatherLegalPersonUUID *string      `json:"fatherLegalPersonUuid,omitempty"`
	Father                *LegalPerson `json:"father,omitempty"`

	MotherLegalPersonUUID *string      `json:"motherLegalPersonUuid,omitempty"`
	Mother                *LegalPerson `json:"mother,omitempty"`

	MaritalStatus *MaritalStatus `json:"maritalStatus,omitempty"`
	Occupation    *string        `json:"occupation,omitempty"`
	Handedness    *Handedness    `json:"handedness,omitempty"`
}
type PersonHealth struct {
	BloodType *BloodType `json:"bloodType,omitempty"`

	HealthInsuranceName   *string `json:"healthInsuranceName,omitempty"`
	HealthInsuranceNumber *string `json:"healthInsuranceNumber,omitempty"`

	EmergencyInstructions *string `json:"emergencyInstructions,omitempty"`

	HealthConditions []PersonHealthCondition `json:"healthConditions,omitempty"` // virtual
	Medications      []PersonMedication      `json:"medications,omitempty"`      // virtual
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

// novo
// CATALOGO DE CONDICOES MEDICAS
type HealthConditionCatalog struct {
	UUID string `json:"uuid"`

	WorkgroupUUID string     `json:"workgroupUuid"`
	Workgroup     *Workgroup `json:"workgroup,omitempty"`

	Name        string              `json:"name"`
	Type        HealthConditionType `json:"type"`
	Description *string             `json:"description,omitempty"`

	Persons []PersonHealthCondition `json:"persons,omitempty"` // virtual
}

// novo
type PersonHealthCondition struct {
	UUID string `json:"uuid"`

	PersonUUID string  `json:"personUuid"`
	Person     *Person `json:"person,omitempty"` // virtual

	HealthConditionCatalogUUID string                  `json:"healthConditionCatalogUuid"`
	HealthConditionCatalog     *HealthConditionCatalog `json:"healthConditionCatalog,omitempty"` // virtual
}

// novo
// MEDICAMENTOS
type Medication struct {
	UUID string `json:"uuid"`

	WorkgroupUUID string     `json:"workgroupUuid"`
	Workgroup     *Workgroup `json:"workgroup,omitempty"`

	Name string `json:"name"`

	Persons []PersonMedication `json:"persons,omitempty"` // virtual
}

// novo
type PersonMedication struct {
	UUID string `json:"uuid"`

	PersonUUID string  `json:"personUuid"`
	Person     *Person `json:"person,omitempty"` // virtual

	MedicationUUID string      `json:"medicationUuid"`
	Medication     *Medication `json:"medication,omitempty"` // virtual
}

// novo
type Company struct {
	LegalPersonUUID string       `json:"legalPersonUuid"`
	LegalPerson     *LegalPerson `json:"legalPerson,omitempty"`

	TradeName        *string    `json:"tradeName,omitempty"`
	RegistrationDate *time.Time `json:"registrationDate,omitempty"`
}
