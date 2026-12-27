package dcenter_modelutils

import (
	dcmodels "github.com/joabssilveira/datacenter-lib-common-go/models"
	"gorm.io/gorm"
)

// https://chatgpt.com/share/69860935-f898-8012-b09f-63cc2f076c79
// https://chatgpt.com/share/698b7533-7ec8-8012-9ec2-d746f5efd1a7
func ResolveOrCreateUpdateLegalPerson(
	// db *gorm.DB,
	dcenter_db *gorm.DB,
	legal_person dcmodels.LegalPerson,
	// update bool,
) (*dcmodels.LegalPerson, error) {

	var old dcmodels.LegalPerson

	tx := dcenter_db.
		Where("workgroup_uuid = ? AND national_id = ?", legal_person.WorkgroupUUID, legal_person.NationalID).
		First(&old)

	if tx.RowsAffected > 0 {
		// if !update {
		// 	return nil, ErrLegalPersonExists
		// }

		legal_person.UUID = old.UUID

		// documents
		var deletedDocuments []dcmodels.LegalPersonIdentityDocument
		var validDocuments []dcmodels.LegalPersonIdentityDocument
		for _, doc := range legal_person.IdentityDocuments {
			if doc.DeletedAt.Valid {
				deletedDocuments = append(deletedDocuments, doc)
			} else {
				validDocuments = append(validDocuments, doc)
			}
		}
		if len(deletedDocuments) > 0 {
			if err := dcenter_db.Delete(&deletedDocuments).Error; err != nil {
				return nil, err
			}
		}
		legal_person.IdentityDocuments = validDocuments

		// addresses
		var deletedAddresses []dcmodels.LegalPersonAddress
		var validAddresses []dcmodels.LegalPersonAddress
		for _, doc := range legal_person.Addresses {
			if doc.DeletedAt.Valid {
				deletedAddresses = append(deletedAddresses, doc)
			} else {
				validAddresses = append(validAddresses, doc)
			}
		}
		if len(deletedAddresses) > 0 {
			if err := dcenter_db.Delete(&deletedAddresses).Error; err != nil {
				return nil, err
			}
		}
		legal_person.Addresses = validAddresses

		// TODO: fazer a verificacao de delete pra entity.PersonData.HealthConditions e entity.PersonData.Medications

		if err := dcenter_db.Session(&gorm.Session{FullSaveAssociations: true}).Updates(&legal_person).Error; err != nil {
			return nil, err
		}
	} else {
		if err := dcenter_db.Create(&legal_person).Error; err != nil {
			return nil, err
		}
		return &legal_person, nil
	}

	return &legal_person, nil
}
