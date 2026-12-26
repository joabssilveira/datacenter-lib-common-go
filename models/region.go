package dcmodels

type RegionType string

const (
	RegionTypeCountry RegionType = "country"
	//
	RegionTypeState    RegionType = "state"
	RegionTypeCounty   RegionType = "county"
	RegionTypeProvince RegionType = "province"
	RegionTypeRegion   RegionType = "region"
	//
	RegionTypeCity                 RegionType = "city"
	RegionTypeDistrict             RegionType = "district"
	RegionTypeAutonomous_community RegionType = "autonomous_community"
	RegionTypePrefecture           RegionType = "prefecture"
	RegionTypeDepartment           RegionType = "department"
)

type GeographicRegion struct {
	Model

	Uuid string     `json:"uuid,omitempty"`
	Name string     `json:"name,omitempty"`
	Type RegionType `json:"type,omitempty"`

	// Relacionamento Auto-Referenciado (Árvore Infinita)
	ParentUuid *string            `json:"parent_uuid,omitempty"`
	Parent     *GeographicRegion  `json:"parent,omitempty"`
	Children   []GeographicRegion `json:"children,omitempty"`

	// Dados específicos para nós do tipo 'country' (Padrão ISO 3166-1)
	// Ficam nulos/vazios se o tipo não for 'country'
	CountryAlpha2    *string `json:"country_alpha2,omitempty"`
	CountryAlpha3    *string `json:"country_alpha3,omitempty"`
	CountryNumeric   *string `json:"country_numeric,omitempty"`
	CountryPhoneCode *string `json:"country_phone_code,omitempty"`

	// Dados específicos para divisões de estados (ex: Acrônimo/UF)
	Acronym *string `json:"acronym,omitempty"`

	// Metadados específicos do Brasil (Composição das suas structs antigas)
	GeographicRegionBrazilCustomData

	// Relacionamento virtual antigo adaptado para a tabela de endereços
	LegalPersonAddresses []LegalPersonAddress `json:"legal_person_addresses,omitempty"`
}

type GeographicRegionBrazilCustomData struct {
	BrIbgeCode     *string `json:"br_ibge_code,omitempty"`
	BrIbgeFullCode *string `json:"br_ibge_full_code,omitempty"`
	BrRegionName   *string `json:"br_region_name,omitempty"` // ex: "Nordeste", "Sudeste"
}

func (GeographicRegion) TableName() string {
	return "hub.geographic_regions"
}
