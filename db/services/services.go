package dcenter_services

import (
	"encoding/json"
	"fmt"
	"os"

	"gitdcenter.com/google/uuid"
	"gorm.io/gorm/clause"

	dcenter_models "dcenter/dcenter-lib-common-go/models"
)

// func CreateOrUpdateIdentityDocumentIssuers() error {

// 	data, err := os.ReadFile("sysfiles/brasil_emissores_de_documentos.json")
// 	if err != nil {
// 		return fmt.Errorf("erro ao ler arquivo brasil_emissores_de_documentos.json: %w", err)
// 	}

// 	var documents []dcenter_models.IdentityDocumentIssuer

// 	if err := json.Unmarshal(data, &documents); err != nil {
// 		return fmt.Errorf("erro ao parsear json: %w", err)
// 	}

// 	var issuers []dcenter_models.IdentityDocumentIssuer

// 	for _, doc := range documents {
// 		issuers = append(issuers, dcenter_models.IdentityDocumentIssuer{
// 			Uuid: uuid.NewString(),
// 			Name: doc.Name,
// 			Code: doc.Code,
// 		})
// 	}

// 	if len(issuers) == 0 {
// 		return fmt.Errorf("nenhum órgão emissor encontrado no json")
// 	}

// 	return dcenter_db.Db.
// 		Clauses(clause.OnConflict{
// 			Columns: []clause.Column{
// 				{Name: "realm_name"},
// 				{Name: "name"},
// 			},
// 			UpdateAll: true,
// 		}).
// 		Create(&issuers).
// 		Error
// }

func CreateOrUpdateIdentityDocument(
	db *dcenter_db_types.dcenterDb,
	realmName string,
) error {
	data, err := os.ReadFile("sysfiles/documents.json")
	if err != nil {
		return fmt.Errorf("erro ao ler arquivo documents.json: %w", err)
	}

	var documents []dcenter_models.IdentityDocument

	if err := json.Unmarshal(data, &documents); err != nil {
		return fmt.Errorf("erro ao parsear json: %w", err)
	}

	for i := range documents {
		documents[i].Uuid = uuid.NewString()
		documents[i].RealmName = realmName
	}

	if len(documents) == 0 {
		return fmt.Errorf("nenhum documento encontrado no json")
	}

	return db.Db.
		Clauses(clause.OnConflict{
			Columns: []clause.Column{
				{Name: "realm_name"},
				{Name: "name"},
			},
			UpdateAll: true,
		}).
		Create(&documents).
		Error
}
