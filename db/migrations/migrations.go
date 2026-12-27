// https://chatgpt.com/share/6967b4c9-0fa4-8012-ad56-4fc8f410504e
package dcenter_migrations

import (
	"fmt"

	"github.com/go-gormigrate/gormigrate/v2"
	dcmodels "github.com/joabssilveira/datacenter-lib-common-go/models"
	"github.com/lib/pq"
	"gorm.io/gorm"
)

func setupTables() *gormigrate.Migration {
	return &gormigrate.Migration{
		ID: "00000001_J_001_dcenter_tables",
		Migrate: func(tx *gorm.DB) error {
			db := tx.Session(&gorm.Session{SkipDefaultTransaction: true})

			// ENABLE UNACCENT EXTENSION
			if err := db.Exec(`CREATE EXTENSION IF NOT EXISTS unaccent;`).Error; err != nil {
				return err
			}

			if err := db.Exec(`CREATE SCHEMA IF NOT EXISTS dcenter;`).Error; err != nil {
				return err
			}

			// if err := db.Exec(`SET search_path TO dcenter,public;`).Error; err != nil {
			if err := db.Exec(`SET search_path TO public,dcenter;`).Error; err != nil {
				return err
			}

			// if err := db.Exec(`CREATE COLLATION ignore_accents (
			// 	provider = icu,
			// 	locale = 'und-u-ks-level1',
			// 	deterministic = false
			// );`).Error; err != nil {
			// 	return err
			// }

			// as tabelas devem ser criadas no schema dcenter e nao no public
			if err := tx.AutoMigrate(
				&dcmodels.Realm{},
				&dcmodels.GeographicRegion{},
				&dcmodels.RealmUnit{},
				&dcmodels.Entity{},
				&dcmodels.HealthConditionCatalog{},
				&dcmodels.Medication{},
				&dcmodels.EntityPersonData{},
				&dcmodels.EntityPersonDataHealthCondition{},
				&dcmodels.EntityPersonDataMedication{},
				&dcmodels.EntityCompanyData{},
				&dcmodels.IdentityDocument{},
				&dcmodels.IdentityDocumentIssuer{},
				&dcmodels.EntityIdentityDocument{},
				&dcmodels.EntityAddress{},
			); err != nil {
				return err
			}

			if err := tx.Exec(`
				CREATE UNIQUE INDEX IF NOT EXISTS
				idx_entity_identity_documents_unique_active
				ON dcenter.entity_identity_documents (
						realm_name,
						entity_uuid,
						identity_document_uuid
				)
				WHERE deleted_at IS NULL
			`).Error; err != nil {
				return err
			}

			return nil
		},
		Rollback: func(tx *gorm.DB) error {
			return tx.Migrator().DropTable(
				&dcmodels.EntityAddress{},
				&dcmodels.EntityIdentityDocument{},
				&dcmodels.IdentityDocumentIssuer{},
				&dcmodels.IdentityDocument{},
				&dcmodels.EntityCompanyData{},
				&dcmodels.EntityPersonDataMedication{},
				&dcmodels.EntityPersonDataHealthCondition{},
				&dcmodels.EntityPersonData{},
				&dcmodels.Medication{},
				&dcmodels.HealthConditionCatalog{},
				&dcmodels.Entity{},
				&dcmodels.RealmUnit{},
				&dcmodels.GeographicRegion{},
				&dcmodels.Realm{},
			)
		},
	}
}

func setupFwd(fwd_reader_pwd string) *gormigrate.Migration {
	return &gormigrate.Migration{
		ID: "00000001_J_001_dcenter_fwd",
		Migrate: func(tx *gorm.DB) error {
			db := tx.Session(&gorm.Session{SkipDefaultTransaction: true})

			sql := fmt.Sprintf(`
				DO $$
				BEGIN
						IF NOT EXISTS (
								SELECT 1 FROM pg_roles WHERE rolname = 'dcenter_fdw_reader'
						) THEN
								CREATE USER dcenter_fdw_reader WITH PASSWORD %s;
						ELSE
								ALTER USER dcenter_fdw_reader WITH PASSWORD %s;
						END IF;
				END
				$$;
				`, pq.QuoteLiteral(fwd_reader_pwd), pq.QuoteLiteral(fwd_reader_pwd))
			if err := db.Exec(sql).Error; err != nil {
				return err
			}

			if err := db.Exec(`
					GRANT CONNECT ON DATABASE sl7_dcenter TO dcenter_fdw_reader;
				`).Error; err != nil {
				return err
			}

			if err := db.Exec(`
					GRANT USAGE ON SCHEMA dcenter TO dcenter_fdw_reader;
				`).Error; err != nil {
				return err
			}

			if err := db.Exec(`
					GRANT SELECT ON ALL TABLES IN SCHEMA dcenter TO dcenter_fdw_reader;
				`).Error; err != nil {
				return err
			}

			if err := db.Exec(`
					ALTER DEFAULT PRIVILEGES IN SCHEMA dcenter GRANT SELECT ON TABLES TO dcenter_fdw_reader;
				`).Error; err != nil {
				return err
			}

			return nil
		},
	}
}

type MigrateSettings struct {
	FwdReaderPwd string
}

func Migrate(
	db *dcenter_db_types.dcenterDb,
	settings MigrateSettings, // definir o usuario fwd reader do dcenter
) error {
	m := gormigrate.New(db.Db, gormigrate.DefaultOptions, []*gormigrate.Migration{
		setupTables(),
		setupFwd(settings.FwdReaderPwd),
	})

	return m.Migrate()
}
