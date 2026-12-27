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

	Uuid string     `json:"uuid,omitempty" gorm:"column:uuid;primaryKey"`
	Name string     `json:"name,omitempty" gorm:"column:name"`
	Type RegionType `json:"type,omitempty" gorm:"column:type"`

	// Relacionamento Auto-Referenciado (Árvore Infinita)
	ParentUuid *string            `json:"parent_uuid,omitempty" gorm:"column:parent_uuid"`
	Parent     *GeographicRegion  `json:"parent,omitempty" gorm:"foreignKey:ParentUuid;references:Uuid"`
	Children   []GeographicRegion `json:"children,omitempty" gorm:"foreignKey:ParentUuid;references:Uuid"`

	// Dados específicos para nós do tipo 'country' (Padrão ISO 3166-1)
	// Ficam nulos/vazios se o tipo não for 'country'
	CountryAlpha2    *string `json:"country_alpha2,omitempty" gorm:"column:country_alpha2"`
	CountryAlpha3    *string `json:"country_alpha3,omitempty" gorm:"column:country_alpha3"`
	CountryNumeric   *string `json:"country_numeric,omitempty" gorm:"column:country_numeric"`
	CountryPhoneCode *string `json:"country_phone_code,omitempty" gorm:"column:country_phone_code"`

	// Dados específicos para divisões de estados (ex: Acrônimo/UF)
	Acronym *string `json:"acronym,omitempty" gorm:"column:acronym"`

	// Metadados específicos do Brasil (Composição das suas structs antigas)
	GeographicRegionBrazilCustomData

	// Relacionamento virtual antigo adaptado para a tabela de endereços
	LegalPersonAddresses []LegalPersonAddress `json:"legal_person_addresses,omitempty" gorm:"foreignKey:GeographicRegionUuid;references:Uuid"`
}

type GeographicRegionBrazilCustomData struct {
	BrIbgeCode     *string `json:"br_ibge_code,omitempty" gorm:"column:br_ibge_code"`
	BrIbgeFullCode *string `json:"br_ibge_full_code,omitempty" gorm:"column:br_ibge_full_code"`
	BrRegionName   *string `json:"br_region_name,omitempty" gorm:"column:br_region_name"` // ex: "Nordeste", "Sudeste"
}

func (GeographicRegion) TableName() string {
	return "dcenter.geographic_regions"
}
