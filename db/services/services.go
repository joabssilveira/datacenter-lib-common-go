package dcenter_services

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/google/uuid"
	dcenter_db_types "github.com/joabssilveira/datacenter-lib-common-go/db/types"
	dcmodels "github.com/joabssilveira/datacenter-lib-common-go/models"
	"gorm.io/gorm/clause"
)

func CreateOrUpdateIdentityDocument(
	db *dcenter_db_types.DcenterDb,
	workgroup_uuid string,
) error {
	data, err := os.ReadFile("sysfiles/documents.json")
	if err != nil {
		return fmt.Errorf("erro ao ler arquivo documents.json: %w", err)
	}

	var documents []dcmodels.IdentityDocument

	if err := json.Unmarshal(data, &documents); err != nil {
		return fmt.Errorf("erro ao parsear json: %w", err)
	}

	for i := range documents {
		documents[i].UUID = uuid.NewString()
		documents[i].WorkgroupUUID = workgroup_uuid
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
