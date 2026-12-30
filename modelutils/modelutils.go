package dcenter_modelutils

import (
	"errors"
	"fmt"

	"github.com/google/uuid"
	dcmodels "github.com/joabssilveira/datacenter-lib-common-go/models"
	"gorm.io/gorm"
)

// ErrInvalidLegalPerson indica dados recusados; a mensagem pode ser exibida ao usuario.
var ErrInvalidLegalPerson = errors.New("Pessoa inválida")

func invalid(msg string) error { return fmt.Errorf("%w: %s", ErrInvalidLegalPerson, msg) }

// ResolveOrCreateUpdateLegalPerson grava, direto no banco do datacenter, a legalPerson que veio aninhada
// numa entidade de outro sistema (credor, devedor...). A busca é por workgroup + nationalId.
//
// dcenter_db é a conexao com o banco do datacenter, e nao a do sistema satelite (que so le, via fdw).
// legal_person.WorkgroupUUID deve ser definido por quem chama, depois de conferir a autorizacao.
//
// https://chatgpt.com/share/69860935-f898-8012-b09f-63cc2f076c79
// https://chatgpt.com/share/698b7533-7ec8-8012-9ec2-d746f5efd1a7
func ResolveOrCreateUpdateLegalPerson(
	dcenter_db *gorm.DB,
	legal_person dcmodels.LegalPerson,
) (*dcmodels.LegalPerson, error) {
	if legal_person.WorkgroupUUID == "" {
		return nil, invalid("informe o grupo de trabalho")
	}
	if legal_person.NationalID == "" || legal_person.Name == "" {
		return nil, invalid("informe o nome e o documento principal")
	}

	err := dcenter_db.Transaction(func(tx *gorm.DB) error {
		if err := checkIdentityDocuments(tx, legal_person); err != nil {
			return err
		}

		var old dcmodels.LegalPerson
		err := tx.
			Where("workgroup_uuid = ? AND national_id = ?", legal_person.WorkgroupUUID, legal_person.NationalID).
			First(&old).Error
		exists := err == nil
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}

		if exists {
			legal_person.UUID = old.UUID
		} else {
			// uuid de outra pessoa (ex: trocaram o documento na tela) nao pode ser reaproveitado
			var used int64
			if legal_person.UUID != "" {
				if err := tx.Unscoped().Model(&dcmodels.LegalPerson{}).
					Where("uuid = ?", legal_person.UUID).Count(&used).Error; err != nil {
					return err
				}
			}
			if legal_person.UUID == "" || used > 0 {
				legal_person.UUID = uuid.NewString()
			}
		}

		if err := prepareRelations(tx, &legal_person); err != nil {
			return err
		}

		// sem Session{FullSaveAssociations} os filhos ja existentes nao seriam atualizados
		full := tx.Session(&gorm.Session{FullSaveAssociations: true})
		if exists {
			legal_person.Model = dcmodels.Model{}
			return full.Updates(&legal_person).Error
		}
		return full.Create(&legal_person).Error
	})
	if err != nil {
		return nil, err
	}

	return &legal_person, nil
}

// os tipos de documento sao cadastrados por grupo de trabalho
func checkIdentityDocuments(tx *gorm.DB, legal_person dcmodels.LegalPerson) error {
	set := map[string]struct{}{legal_person.NationalIDIdentityDocumentUUID: {}}
	for _, doc := range legal_person.IdentityDocuments {
		if !doc.Removed() {
			set[doc.IdentityDocumentUUID] = struct{}{}
		}
	}
	return checkCatalog[dcmodels.IdentityDocument](tx, legal_person.WorkgroupUUID, set, "tipo de documento")
}

func checkCatalog[T any](tx *gorm.DB, workgroupUUID string, set map[string]struct{}, name string) error {
	uuids := make([]string, 0, len(set))
	for id := range set {
		if uuid.Validate(id) != nil {
			return invalid("informe o " + name)
		}
		uuids = append(uuids, id)
	}
	if len(uuids) == 0 {
		return nil
	}

	var count int64
	if err := tx.Model(new(T)).
		Where("workgroup_uuid = ? AND uuid IN ?", workgroupUUID, uuids).
		Count(&count).Error; err != nil {
		return err
	}
	if count != int64(len(uuids)) {
		return invalid(name + " não pertence ao grupo de trabalho")
	}
	return nil
}

// prepareRelations deixa no payload apenas o que pertence a propria pessoa. O FullSaveAssociations grava
// tudo o que estiver aninhado, entao um workgroup ou um usuario enviado junto seria alterado.
func prepareRelations(tx *gorm.DB, p *dcmodels.LegalPerson) error {
	p.Workgroup = nil
	p.Users = nil
	p.NationalIDIdentityDocument = nil

	if p.WorkgroupUnit != nil {
		p.WorkgroupUnit = &dcmodels.WorkgroupUnit{LegalPersonUUID: p.UUID, WorkgroupUUID: p.WorkgroupUUID}
	}

	var err error
	if p.IdentityDocuments, err = ownItems(tx, p.UUID, "legal_person_uuid", p.IdentityDocuments,
		func(i *dcmodels.LegalPersonIdentityDocument) item {
			i.LegalPerson, i.IdentityDocument, i.IdentityDocumentIssuer = nil, nil, nil
			return item{&i.UUID, &i.LegalPersonUUID, i.Removed() || i.DeletedAt.Valid}
		}); err != nil {
		return err
	}
	if p.Addresses, err = ownItems(tx, p.UUID, "legal_person_uuid", p.Addresses,
		func(i *dcmodels.LegalPersonAddress) item {
			i.LegalPerson, i.GeographicRegion = nil, nil
			return item{&i.UUID, &i.LegalPersonUUID, i.Removed() || i.DeletedAt.Valid}
		}); err != nil {
		return err
	}

	if p.CompanyData != nil {
		p.CompanyData.LegalPerson = nil
		p.CompanyData.LegalPersonUUID = p.UUID
	}

	if p.PersonData == nil {
		return nil
	}
	person := p.PersonData
	person.LegalPerson, person.Ethnicity, person.Father, person.Mother = nil, nil, nil, nil
	person.LegalPersonUUID = p.UUID

	if person.HealthConditions, err = ownItems(tx, p.UUID, "person_uuid", person.HealthConditions,
		func(i *dcmodels.PersonHealthCondition) item {
			i.Person, i.HealthConditionCatalog = nil, nil
			return item{&i.UUID, &i.PersonUUID, i.Removed() || i.DeletedAt.Valid}
		}); err != nil {
		return err
	}
	conditions := map[string]struct{}{}
	for _, i := range person.HealthConditions {
		conditions[i.HealthConditionCatalogUUID] = struct{}{}
	}
	if err := checkCatalog[dcmodels.HealthConditionCatalog](tx, p.WorkgroupUUID, conditions, "condição médica"); err != nil {
		return err
	}

	if person.Medications, err = ownItems(tx, p.UUID, "person_uuid", person.Medications,
		func(i *dcmodels.PersonMedication) item {
			i.Person, i.Medication = nil, nil
			return item{&i.UUID, &i.PersonUUID, i.Removed() || i.DeletedAt.Valid}
		}); err != nil {
		return err
	}
	medications := map[string]struct{}{}
	for _, i := range person.Medications {
		medications[i.MedicationUUID] = struct{}{}
	}
	if err := checkCatalog[dcmodels.Medication](tx, p.WorkgroupUUID, medications, "medicamento"); err != nil {
		return err
	}

	// pai e mae sao do mesmo grupo de trabalho
	parents := map[string]struct{}{}
	for _, parent := range []*string{person.FatherLegalPersonUUID, person.MotherLegalPersonUUID} {
		if parent != nil && *parent != "" {
			parents[*parent] = struct{}{}
		}
	}
	return checkCatalog[dcmodels.LegalPerson](tx, p.WorkgroupUUID, parents, "pai ou mãe")
}

type item struct {
	uuid    *string
	owner   *string
	removed bool
}

// ownItems amarra os itens a pessoa, remove do banco os marcados na tela e retorna os demais.
// Um uuid que ja existe em outra pessoa é recusado, senao o upsert tomaria o registro dela.
func ownItems[T any](tx *gorm.DB, owner, ownerColumn string, items []T, prepare func(*T) item) ([]T, error) {
	var kept []T
	var keptUuids, removedUuids []string
	for idx := range items {
		data := prepare(&items[idx])
		if data.removed {
			if uuid.Validate(*data.uuid) == nil {
				removedUuids = append(removedUuids, *data.uuid)
			}
			continue
		}
		if *data.uuid == "" {
			*data.uuid = uuid.NewString()
		}
		*data.owner = owner
		keptUuids = append(keptUuids, *data.uuid)
		kept = append(kept, items[idx])
	}

	if len(removedUuids) > 0 {
		if err := tx.Where(ownerColumn+" = ? AND uuid IN ?", owner, removedUuids).Delete(new(T)).Error; err != nil {
			return nil, err
		}
	}
	if len(keptUuids) > 0 {
		var foreign int64
		if err := tx.Unscoped().Model(new(T)).
			Where("uuid IN ? AND "+ownerColumn+" <> ?", keptUuids, owner).
			Count(&foreign).Error; err != nil {
			return nil, err
		}
		if foreign > 0 {
			return nil, invalid("item de outra pessoa")
		}
	}
	return kept, nil
}
