package dcmodels

// HubSetting<N = string, GN = string, V = any>
// (Go não suporta valores default em type parameters: use HubSetting[string, string, any])
type HubSetting[N any, GN any, V any] struct {
	Model
	UUID      string `json:"uuid"`
	Name      N      `json:"name"`
	GroupName GN     `json:"groupName"`
	Value     V      `json:"value"`
	Active    *bool  `json:"active,omitempty"`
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
