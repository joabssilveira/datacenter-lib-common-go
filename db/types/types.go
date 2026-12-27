package dcenter_db_types

import "gorm.io/gorm"

type DcenterDb struct {
	Db *gorm.DB
}
