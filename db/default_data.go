package dcenter_db

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/google/uuid"
	dcenter_db_types "github.com/joabssilveira/datacenter-lib-common-go/db/types"
	dcmodels "github.com/joabssilveira/datacenter-lib-common-go/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func DefaultCountries(db *dcenter_db_types.DcenterDb) error {
	data, err := os.ReadFile("sysfiles/countries-ISO3166-1.json")
	if err != nil {
		return err
	}

	type CountryJson struct {
		Alpha2    string `json:"alpha2"`
		Alpha3    string `json:"alpha3"`
		Numeric   string `json:"numeric"`
		Name      string `json:"name"`
		PhoneCode string `json:"phone_code"`
	}

	var payload []CountryJson

	if err := json.Unmarshal(data, &payload); err != nil {
		return err
	}

	countries := make([]dcmodels.GeographicRegion, 0, len(payload))

	for _, country := range payload {
		alpha2 := country.Alpha2
		alpha3 := country.Alpha3
		numeric := country.Numeric
		phoneCode := country.PhoneCode

		countries = append(countries, dcmodels.GeographicRegion{
			Uuid: uuid.NewString(),

			Name: country.Name,
			Type: dcmodels.RegionTypeCountry,

			CountryAlpha2:    &alpha2,
			CountryAlpha3:    &alpha3,
			CountryNumeric:   &numeric,
			CountryPhoneCode: &phoneCode,
		})
	}

	if err := db.Db.
		Clauses(clause.OnConflict{
			Columns: []clause.Column{
				{Name: "country_alpha2"},
			},
			UpdateAll: true,
		}).
		Create(&countries).Error; err != nil {
		return err
	}

	return nil
}

func DefaultBrazilStates(db *dcenter_db_types.DcenterDb) error {
	data, err := os.ReadFile("sysfiles/brasil_estados.json")
	if err != nil {
		return err
	}

	type StateJson struct {
		IbgeCode int    `json:"codigo_ibge"`
		Name     string `json:"nome"`
		Acronym  string `json:"sigla"`
		Region   string `json:"regiao"`
	}

	var payload []StateJson

	if err := json.Unmarshal(data, &payload); err != nil {
		return err
	}

	var brazil dcmodels.GeographicRegion

	if err := db.Db.
		Where("country_alpha2 = ? AND type = ?", "BR", dcmodels.RegionTypeCountry).
		First(&brazil).Error; err != nil {
		return err
	}

	states := make([]dcmodels.GeographicRegion, 0, len(payload))

	for _, state := range payload {
		ibgeCode := strconv.Itoa(state.IbgeCode)
		acronym := state.Acronym
		regionName := state.Region

		states = append(states, dcmodels.GeographicRegion{
			Uuid: uuid.NewString(),

			Name: state.Name,
			Type: dcmodels.RegionTypeState,

			ParentUuid: &brazil.Uuid,

			Acronym: &acronym,

			GeographicRegionBrazilCustomData: dcmodels.GeographicRegionBrazilCustomData{
				BrIbgeCode:   &ibgeCode,
				BrRegionName: &regionName,
			},
		})
	}

	if err := db.Db.
		Clauses(clause.OnConflict{
			Columns: []clause.Column{
				{Name: "parent_uuid"},
				{Name: "name"},
			},
			DoUpdates: clause.AssignmentColumns([]string{
				"type",
				"acronym",
				"br_ibge_code",
				"br_region_name",
			}),
		}).
		Create(&states).Error; err != nil {
		return err
	}

	return nil
}

func DefaultBrazilCities(db *dcenter_db_types.DcenterDb) error {
	data, err := os.ReadFile("sysfiles/brasil_relatorio_dtb_brasil_2025_municipios.json")
	if err != nil {
		return err
	}

	type CityJson struct {
		UfCodigo                     int    `json:"uf_codigo"`
		UfNome                       string `json:"uf_nome"`
		RegiaoGeoIntermediariaCodigo int    `json:"regiao_geo_intermediaria_codigo"`
		RegiaoGeoIntermediariaNome   string `json:"regiao_geo_intermediaria_nome"`
		RegiaoGeoImediataCodigo      int    `json:"regiao_geo_imediata_codigo"`
		RegiaoGeoImediataNome        string `json:"regiao_geo_imediata_nome"`
		MunicipioCodigo              int    `json:"municipio_codigo"`
		MunicipioCodigoCompleto      int    `json:"municipio_codigo_completo"`
		MunicipioNome                string `json:"municipio_nome"`
	}

	var payload []CityJson

	if err := json.Unmarshal(data, &payload); err != nil {
		return err
	}

	var states []dcmodels.GeographicRegion

	if err := db.Db.
		Where("type = ?", dcmodels.RegionTypeState).
		Find(&states).Error; err != nil {
		return err
	}

	statesMap := make(map[string]dcmodels.GeographicRegion)

	for _, region := range states {
		if region.BrIbgeCode != nil {
			statesMap[*region.BrIbgeCode] = region
		}
	}

	cities := make([]dcmodels.GeographicRegion, 0, len(payload))

	for _, e := range payload {
		stateCode := strconv.Itoa(e.UfCodigo)

		state, exists := statesMap[stateCode]
		if !exists {
			return fmt.Errorf(
				"estado não encontrado: código IBGE=%s nome=%s cidade=%s",
				stateCode,
				e.UfNome,
				e.MunicipioNome,
			)
		}

		brIbgeCode := strconv.Itoa(e.MunicipioCodigo)
		brIbgeFullCode := strconv.Itoa(e.MunicipioCodigoCompleto)

		cities = append(cities, dcmodels.GeographicRegion{
			Uuid:       uuid.NewString(),
			Name:       e.MunicipioNome,
			Type:       dcmodels.RegionTypeCity,
			ParentUuid: &state.Uuid,
			GeographicRegionBrazilCustomData: dcmodels.GeographicRegionBrazilCustomData{
				BrIbgeCode:     &brIbgeCode,
				BrIbgeFullCode: &brIbgeFullCode,
			},
		})
	}

	if err := db.Db.
		Clauses(clause.OnConflict{
			Columns: []clause.Column{
				{Name: "parent_uuid"},
				{Name: "name"},
			},
			DoUpdates: clause.AssignmentColumns([]string{
				"type",
				"br_ibge_code",
				"br_ibge_full_code",
			}),
		}).
		CreateInBatches(cities, 500).
		Error; err != nil {
		return err
	}

	return nil
}

// informa se o distrito é a sede da cidade, ou seja, se tem o mesmo
// nome dela. A sede representa o mesmo território da cidade, que já existe como cidade.
func isDistrictMunicipalSeat(cityName, districtName string) bool {
	return strings.EqualFold(
		strings.TrimSpace(cityName),
		strings.TrimSpace(districtName),
	)
}

func DefaultBrazilDistricts(db *dcenter_db_types.DcenterDb) error {
	data, err := os.ReadFile("sysfiles/brasil_relatorio_dtb_brasil_2025_distritos.json")
	if err != nil {
		return err
	}

	type DistrictJson struct {
		UfCodigo                     int    `json:"uf_codigo"`
		UfNome                       string `json:"uf_nome"`
		RegiaoGeoIntermediariaCodigo int    `json:"regiao_geo_intermediaria_codigo"`
		RegiaoGeoIntermediariaNome   string `json:"regiao_geo_intermediaria_nome"`
		RegiaoGeoImediataCodigo      int    `json:"regiao_geo_imediata_codigo"`
		RegiaoGeoImediataNome        string `json:"regiao_geo_imediata_nome"`
		MunicipioCodigo              int    `json:"municipio_codigo"`
		MunicipioCodigoCompleto      int    `json:"municipio_codigo_completo"`
		MunicipioNome                string `json:"municipio_nome"`
		DistritoCodigo               int    `json:"distrito_codigo"`
		DistritoCodigoCompleto       int    `json:"distrito_codigo_completo"`
		DistritoNome                 string `json:"distrito_nome"`
	}

	var payload []DistrictJson

	if err := json.Unmarshal(data, &payload); err != nil {
		return err
	}

	var cities []dcmodels.GeographicRegion

	if err := db.Db.
		Table("dcenter.geographic_regions AS city").
		Joins(`
		INNER JOIN dcenter.geographic_regions AS state
			ON state.uuid = city.parent_uuid
	`).
		Joins(`
		INNER JOIN dcenter.geographic_regions AS country
			ON country.uuid = state.parent_uuid
	`).
		Where("city.type = ?", dcmodels.RegionTypeCity).
		Where("state.type = ?", dcmodels.RegionTypeState).
		Where("country.type = ?", dcmodels.RegionTypeCountry).
		Where("country.country_alpha2 = ?", "BR").
		Find(&cities).Error; err != nil {
		return err
	}

	citiesMap := make(map[string]dcmodels.GeographicRegion)

	for _, region := range cities {
		if region.BrIbgeCode != nil {
			citiesMap[*region.BrIbgeFullCode] = region
		}
	}

	districts := make([]dcmodels.GeographicRegion, 0, len(payload))

	for _, e := range payload {
		// o distrito-sede já é representado pela própria cidade
		if isDistrictMunicipalSeat(e.MunicipioNome, e.DistritoNome) {
			continue
		}

		cityCode := strconv.Itoa(e.MunicipioCodigoCompleto)

		city, exists := citiesMap[cityCode]
		if !exists {
			return fmt.Errorf(
				"cidade não encontrada: código IBGE=%s município=%d nome=%s",
				cityCode,
				e.MunicipioCodigo,
				e.MunicipioNome,
			)
		}

		brIbgeCode := strconv.Itoa(e.DistritoCodigo)
		brIbgeFullCode := strconv.Itoa(e.DistritoCodigoCompleto)

		districts = append(districts, dcmodels.GeographicRegion{
			Uuid:       uuid.NewString(),
			Name:       e.DistritoNome,
			Type:       dcmodels.RegionTypeDistrict,
			ParentUuid: &city.Uuid,
			GeographicRegionBrazilCustomData: dcmodels.GeographicRegionBrazilCustomData{
				BrIbgeCode:     &brIbgeCode,
				BrIbgeFullCode: &brIbgeFullCode,
			},
		})
	}

	if err := db.Db.
		Clauses(clause.OnConflict{
			Columns: []clause.Column{
				{Name: "parent_uuid"},
				{Name: "name"},
			},
			DoUpdates: clause.AssignmentColumns([]string{
				"type",
				"br_ibge_code",
				"br_ibge_full_code",
			}),
		}).
		CreateInBatches(districts, 500).
		Error; err != nil {
		return err
	}

	return nil
}

func DefaultIdentityDocumentIssuers(db *gorm.DB) error {
	data, err := os.ReadFile("sysfiles/brasil_emissores_de_documentos.json")
	if err != nil {
		return err
	}

	var documents []dcmodels.IdentityDocumentIssuer

	if err := json.Unmarshal(data, &documents); err != nil {
		return fmt.Errorf("erro ao parsear json: %w", err)
	}

	var issuers []dcmodels.IdentityDocumentIssuer

	for _, doc := range documents {
		issuers = append(issuers, dcmodels.IdentityDocumentIssuer{
			UUID: uuid.NewString(),
			Name: doc.Name,
			Code: doc.Code,
		})
	}

	if len(issuers) == 0 {
		return fmt.Errorf("nenhum órgão emissor encontrado no json")
	}

	if err := db.
		Clauses(clause.OnConflict{
			Columns: []clause.Column{
				{Name: "name"},
			},
			UpdateAll: true,
		}).
		Create(&issuers).
		Error; err != nil {
		return err
	}

	return nil
}
