package dcenter_db

import (
	"fmt"
	fwork_go_common "fwork/fwork-go-common"
	"log"
	"sync"

	dcenter_migrations "github.com/joabssilveira/datacenter-lib-common-go/db/migrations"
	dcenter_db_types "github.com/joabssilveira/datacenter-lib-common-go/db/types"
	dcenter_settings "github.com/joabssilveira/datacenter-lib-common-go/settings"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var (
	Instance *dcenter_db_types.DcenterDb
	once     sync.Once
)

func InitDb(migrate bool, defaultData bool) {
	once.Do(func() {
		dcenterSettings := dcenter_settings.Instance()

		new, err := New(
			dcenterSettings.DCenterDbConnStr(),
			fwork_go_common.Ternary(
				migrate,
				&dcenter_migrations.MigrateSettings{
					FdwReaderPwd: dcenterSettings.DCenterFdwReaderPwd(),
				},
				nil,
			),
			defaultData)
		if err != nil {
			log.Fatalf("Failed to connect on database: connection string '%s'. Check .env file at %s: %s",
				dcenterSettings.DCenterDbConnStr(),
				dcenter_settings.SETTING_NAME_DCenterDbConnStr,
				err.Error(),
			)
		}
		Instance = new
	})
}

func New(connStr string, migrateSettings *dcenter_migrations.MigrateSettings, defaultData bool) (*dcenter_db_types.DcenterDb, error) {
	db, err := gorm.Open(postgres.Open(connStr), &gorm.Config{
		// Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		return nil, err
	}

	fmt.Printf("Connected to db %s", connStr)

	result := dcenter_db_types.DcenterDb{
		Db: db,
	}

	if migrateSettings != nil {
		if err := dcenter_migrations.Migrate(
			&result,
			*migrateSettings,
		); err != nil {
			fmt.Print(err)
		}
	}

	if err := db.Exec(`SET search_path TO public,dcenter;`).Error; err != nil {
		fmt.Print(err)
	}

	if defaultData {
		if err := DefaultCountries(&result); err != nil {
			fmt.Print(err)
		}

		if err := DefaultBrazilStates(&result); err != nil {
			fmt.Print(err)
		}

		if err := DefaultBrazilCities(&result); err != nil {
			fmt.Print(err)
		}

		if err := DefaultBrazilDistricts(&result); err != nil {
			fmt.Print(err)
		}

		if err := DefaultIdentityDocumentIssuers(result.Db); err != nil {
			fmt.Print(err)
		}
	}

	return &result, nil
}
