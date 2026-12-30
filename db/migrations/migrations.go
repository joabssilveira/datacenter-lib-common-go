// https://chatgpt.com/share/6967b4c9-0fa4-8012-ad56-4fc8f410504e
package dcenter_migrations

import (
	"fmt"

	"github.com/go-gormigrate/gormigrate/v2"
	dcenter_db_types "github.com/joabssilveira/datacenter-lib-common-go/db/types"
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

			// as tabelas devem ser criadas no schema dcenter e nao no public
			if err := tx.AutoMigrate(
			// &dcmodels.Workgroup{},
			); err != nil {
				return err
			}

			if err := tx.Exec(`
				CREATE UNIQUE INDEX IF NOT EXISTS
				idx_legal_person_identity_documents_unique_active
				ON dcenter.legal_person_identity_documents (
						legal_person_uuid,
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
			// &dcmodels.Workgroup{},
			)
		},
	}
}

func setupFdw(fdw_reader_pwd string) *gormigrate.Migration {
	return &gormigrate.Migration{
		ID: "00000001_J_001_dcenter_fdw",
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
				`, pq.QuoteLiteral(fdw_reader_pwd), pq.QuoteLiteral(fdw_reader_pwd))
			if err := db.Exec(sql).Error; err != nil {
				return err
			}

			if err := db.Exec(`
					DO $$
					BEGIN
						EXECUTE format('GRANT CONNECT ON DATABASE %I TO dcenter_fdw_reader', current_database());
					END $$;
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
	FdwReaderPwd string
}

func Migrate(
	db *dcenter_db_types.DcenterDb,
	settings MigrateSettings, // definir o usuario fdw reader do dcenter
) error {
	m := gormigrate.New(db.Db, gormigrate.DefaultOptions, []*gormigrate.Migration{
		setupTables(),
		setupFdw(settings.FdwReaderPwd),
	})

	return m.Migrate()
}
