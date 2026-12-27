package dcmodels

// HubSetting<N = string, GN = string, V = any>
// (Go não suporta valores default em type parameters: use HubSetting[string, string, any])
type HubSetting[N any, GN any, V any] struct {
	Model
	UUID      string `json:"uuid" gorm:"column:uuid;primaryKey"`
	Name      N      `json:"name" gorm:"column:name"`
	GroupName GN     `json:"groupName" gorm:"column:group_name"`
	Value     V      `json:"value" gorm:"column:value;type:jsonb;serializer:json"`
	Active    *bool  `json:"active,omitempty" gorm:"column:active"`
}

func (HubSetting[N, GN, V]) TableName() string {
	return "dcenter.hub_settings"
}

type HubSettings string

const (
	HubSettingsDcWebhooks HubSettings = "dc-webhooks"
)

type HubSettingsGroup string

const (
	HubSettingsGroupDatacenter HubSettingsGroup = "datacenter"
)

type HubSettingDcWebhook struct {
	BaseUrl string `json:"baseUrl"`
}

type HubSettingDcWebhooks = HubSetting[
	HubSettings,
	HubSettingsGroup,
	map[string]HubSettingDcWebhook,
]
