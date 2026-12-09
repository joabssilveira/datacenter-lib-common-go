package dcmodels

type LicenseSubscriptionStatus string

const (
	LicenseSubscriptionStatusPending      LicenseSubscriptionStatus = "pending"
	LicenseSubscriptionStatusTrial        LicenseSubscriptionStatus = "trial"
	LicenseSubscriptionStatusActive       LicenseSubscriptionStatus = "active"
	LicenseSubscriptionStatusGrace_period LicenseSubscriptionStatus = "grace_period"
	LicenseSubscriptionStatusSuspended    LicenseSubscriptionStatus = "suspended"
	LicenseSubscriptionStatusCanceled     LicenseSubscriptionStatus = "canceled"
	LicenseSubscriptionStatusExpired      LicenseSubscriptionStatus = "expired"
	LicenseSubscriptionStatusRevoked      LicenseSubscriptionStatus = "revoked"
)

type LicenseData struct {
	LicenseSubscriptionStatus LicenseSubscriptionStatus `json:"licenseSubscriptionStatus"`
	Data                      any                       `json:"data"`
}
