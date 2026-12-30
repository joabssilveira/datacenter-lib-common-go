package dcenter_fdw_clients

import (
	"fmt"

	dcenter_fdw_clients_settings "github.com/joabssilveira/datacenter-lib-common-go/fdwclients/settings"

	"github.com/go-gormigrate/gormigrate/v2"
	"github.com/lib/pq"
	"gorm.io/gorm"
)

// deve ser chamado em bancos que sao clients do datacenter
func MigrateDCenterFdwClientSetup() *gormigrate.Migration {
	return &gormigrate.Migration{
		ID: "00000001_J_001_dcenter_fdw_client_setup",
		Migrate: func(tx *gorm.DB) error {
			db := tx.Session(&gorm.Session{SkipDefaultTransaction: true})

			// CREATE SCHEMA DCENTER
			if err := db.Exec(`CREATE SCHEMA IF NOT EXISTS dcenter;`).Error; err != nil {
				return err
			}

			// SEARCH PATH DCENTER
			if err := db.Exec(`SET search_path TO public,dcenter;`).Error; err != nil {
				return err
			}

			// ENABLE FDW EXTENSION
			if err := db.Exec(`CREATE EXTENSION IF NOT EXISTS postgres_fdw;`).Error; err != nil {
				return err
			}

			// DCENTER SERVER ON LOCAL DATABASE
			sql := fmt.Sprintf(`
					DO $$
					BEGIN
						IF NOT EXISTS (SELECT 1 FROM pg_foreign_server WHERE srvname = 'dcenter_server') THEN
							CREATE SERVER dcenter_server
							FOREIGN DATA WRAPPER postgres_fdw
							OPTIONS (host %[1]s, dbname %[3]s, port %[2]s);
						ELSE
							ALTER SERVER dcenter_server
							OPTIONS (SET host %[1]s, SET dbname %[3]s, SET port %[2]s);
						END IF;
					END $$;
				`,
				pq.QuoteLiteral(dcenter_fdw_clients_settings.Instance().DCenterFdwDbHost),
				pq.QuoteLiteral(dcenter_fdw_clients_settings.Instance().DCenterFdwDbPort),
				pq.QuoteLiteral(dcenter_fdw_clients_settings.Instance().DCenterFdwDbName),
			)

			if err := db.Exec(sql).Error; err != nil {
				return err
			}

			// MAPPING USER
			sql = fmt.Sprintf(`
				DO $$
				BEGIN
					IF NOT EXISTS (
						SELECT 1
						FROM pg_user_mappings um
						JOIN pg_foreign_server fs ON fs.oid = um.srvid
						WHERE fs.srvname = 'dcenter_server'
					) THEN
						CREATE USER MAPPING FOR CURRENT_USER
						SERVER dcenter_server
						OPTIONS (user 'dcenter_fdw_reader', password %s);
					END IF;
				END $$;
				`, pq.QuoteLiteral(dcenter_fdw_clients_settings.Instance().DCenterFdwReaderPwd))
			if err := db.Exec(sql).Error; err != nil {
				return err
			}

			// if err := db.Exec(`CREATE COLLATION dcenter.ignore_accents (
			// 	provider = icu,
			// 	locale = 'und-u-ks-level1',
			// 	deterministic = false
			// );`).Error; err != nil {
			// 	return err
			// }

			// DROP FOREIGN TABLES IF EXISTS
			if err := db.Exec(`
					DO $$
					DECLARE
							tbl text;
					BEGIN
							FOR tbl IN
									SELECT foreign_table_name
									FROM information_schema.foreign_tables
									WHERE foreign_table_schema = 'dcenter'
							LOOP
									EXECUTE format('DROP FOREIGN TABLE dcenter.%I CASCADE', tbl);
							END LOOP;
					END $$;
				`).Error; err != nil {
				return err
			}

			// IMPORT FOREIGN TABLES
			if err := db.Exec(`IMPORT FOREIGN SCHEMA dcenter FROM SERVER dcenter_server INTO dcenter;`).Error; err != nil {
				return err
			}

			return nil
		},
	}
}
