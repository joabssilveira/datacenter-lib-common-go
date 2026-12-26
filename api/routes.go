package dcapi

const (
	RouteSystem                          = "/system"
	RouteAuthentications                 = "/authentications"
	RouteAuthorizations                  = "/authorizations"
	RouteWorkgroupUnitsTypes             = "/workgroup-units-types"
	RouteWorkgroups                      = "/workgroups"
	RouteWorkgroupsId                    = "/workgroups/{id}"
	RouteWorkgroupsBulkUpdate            = "/workgroups/bulk-update"
	RouteLegalPersons                    = "/legal-persons"
	RouteUsers                           = "/users"
	RouteUsersVerify                     = "/users/verify/:uuid/:code"
	RouteUsersSharedData                 = "/users-sd"
	RouteUsersRecoverPwdCode             = "/users/rpwd-c"
	RouteUsersRecoverPwdValidateCode     = "/users/rpwd-vc"
	RouteUsersRecoverPwdReset            = "/users/rpwd-r"
	RouteWorkgroupUnits                  = "/workgroup-units"
	RouteWorkgroupUnitsId                = "/workgroup-units/{id}"
	RouteUsersGroups                     = "/users-groups"
	RouteUsersGroupsId                   = "/users-groups/{id}"
	RouteUsersGroupsAuthorizations       = "/users-groups--authorizations"
	RouteUsersGroupsRelation             = "/users--groups"
	RouteUsersGroupsInvites              = "/users-groups--invites"
	RouteIntegrationClients              = "/integration-clients"
	RouteIntegrationClientsId            = "/integration-clients/{id}"
	RouteIntegrationClientAuthorizations = "/integration-clients-authorizations"

	RouteIdentityDocuments   = "/identity-documents"
	RouteIdentityDocumentsID = "/identity-documents/{id}"

	// hub
	RouteHubSettings   = "/hub-settings"
	RouteHubSettingsID = "/hub-settings/{id}"
)
