package dcmodels

import "github.com/joabssilveira/GoQLite/goqlite"

type WorkgroupBulkUpdateData struct {
	LicenseData *LicenseData `json:"licenseData"`
}

type WorkgroupBulkUpdate struct {
	Values WorkgroupBulkUpdateData `json:"values"`
	Where  goqlite.Filter          `json:"where"`
}
