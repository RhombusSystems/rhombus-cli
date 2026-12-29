package client

import (
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/RhombusSystems/rhombus-cli/internal/config"
)

const (
	mainHost         = "https://api2.example"
	componentHost    = "https://api-component.example"
	searchHost       = "https://api-search.example"
	robotHost        = "https://api-robot.example"
	guestHost        = "https://api-guest.example"
	integrationsHost = "https://api-integrations.example"
	billingHost      = "https://api-billing.example"
	devicesHost      = "https://api-devices.example"
)

func allServices() map[string]string {
	return map[string]string{"component": componentHost, "search": searchHost, "robot": robotHost, "guest": guestHost,
		"integrations": integrationsHost, "billing": billingHost, "devices": devicesHost}
}

func TestBaseURLRoutesServiceCalls(t *testing.T) {
	token := config.Config{AuthType: config.AuthTypeToken, ApiKey: "k", EndpointURL: mainHost, ServiceEndpoints: allServices()}
	oauth := config.Config{AuthType: config.AuthTypeOAuth, OAuthAccessToken: "a", EndpointURL: mainHost, ServiceEndpoints: allServices()}
	cert := config.Config{AuthType: config.AuthTypeCert, ApiKey: "k", CertFile: "/c.crt", KeyFile: "/c.key",
		EndpointURL: mainHost, ServiceEndpoints: allServices()}
	// auth_type=cert without cert/key files presents no certificate (it authenticates with the API key).
	certTypeNoFiles := config.Config{AuthType: config.AuthTypeCert, ApiKey: "k", EndpointURL: mainHost, ServiceEndpoints: allServices()}
	noServices := config.Config{AuthType: config.AuthTypeToken, ApiKey: "k", EndpointURL: mainHost}
	// Only search resolved, e.g. a custom main endpoint with --search-endpoint-url.
	searchOnly := config.Config{AuthType: config.AuthTypeToken, ApiKey: "k", EndpointURL: mainHost,
		ServiceEndpoints: map[string]string{"search": searchHost}}

	const (
		door          = "/api/component/createAccessControlledDoor"
		elevator      = "/api/component/elevator/findAccessControlledElevatorLandingShadows"
		plates        = "/api/search/searchLicensePlates"
		accessEvents  = "/api/eventSearchV2/searchIntegrationAccessEvents"
		robotConfig   = "/api/robot/getConfig"
		guestTypes    = "/api/guestmanagement/getGuestTypes"
		guestByToken  = "/api/guestExternal/updateGuestByToken"
		orgIntegs     = "/api/integrations/getOrgIntegrationsV2"
		webhook       = "/api/integrations/webhooks/getWebhookIntegration"
		boulevard     = "/api/boulevard/unlock"
		kisiDoors     = "/api/integrations/accessControl/getKisiDoors"
		kiosk         = "/api/kiosk/updateKiosk"
		currentUser   = "/api/customer/getCurrentUser"
		licenses      = "/api/license/getLicenses"
		claimKey      = "/api/license/claimkey/getClaimKey"
		invoice       = "/api/invoice/getInvoices"
		subscription  = "/api/billing/subscription/getSubscription"
		deviceLicExp  = "/api/export/deviceLicenses"
		usersExport   = "/api/export/users"
		relays        = "/api/relay/getRelays"
		climate       = "/api/climate/getClimateEventsForSensor"
		deviceHealth  = "/api/device/health/getDeviceHealthTracking"
		deviceLabel   = "/api/device/label/addDeviceLabel"
		uptimeExport  = "/api/export/uptime"
		invExport     = "/api/export/inventory"
		cameras       = "/api/camera/getMinimalCameraStateList"
		v1EventSearch = "/api/eventSearch/getEventSeekpoints"
	)

	for _, tc := range []struct {
		name string
		cfg  config.Config
		path string
		want string
	}{
		{"component call", token, door, componentHost},
		{"elevator component call", token, elevator, componentHost},
		{"component call with OAuth", oauth, "/api/component/findAccessControlledDoors", componentHost},
		{"search call", token, plates, searchHost},
		{"eventSearchV2 call", token, accessEvents, searchHost},
		{"search call with OAuth", oauth, accessEvents, searchHost},
		{"robot call", token, robotConfig, robotHost},
		{"robot call with OAuth", oauth, robotConfig, robotHost},
		{"guestmanagement call", token, guestTypes, guestHost},
		{"guestExternal call", token, guestByToken, guestHost},
		{"kiosk call", token, kiosk, guestHost},
		{"guest call with OAuth", oauth, guestTypes, guestHost},
		{"integrations call", token, orgIntegs, integrationsHost},
		{"integrations sub-resource call", token, webhook, integrationsHost},
		{"boulevard call", token, boulevard, integrationsHost},
		{"integrations call with OAuth", oauth, orgIntegs, integrationsHost},
		{"accessControl integrations stay on main", token, kisiDoors, mainHost},
		{"accessControl integrations stay on main with OAuth", oauth, kisiDoors, mainHost},
		{"customer call", token, currentUser, billingHost},
		{"license call", token, licenses, billingHost},
		{"license sub-resource call", token, claimKey, billingHost},
		{"invoice call", token, invoice, billingHost},
		{"billing subscription call", token, subscription, billingHost},
		{"device licenses export", token, deviceLicExp, billingHost},
		{"device licenses export sub-path", token, deviceLicExp + "/x", billingHost},
		{"customer call with OAuth", oauth, currentUser, billingHost},
		{"device licenses export with OAuth", oauth, deviceLicExp, billingHost},
		{"other export stays on main", token, usersExport, mainHost},
		{"export root stays on main", token, "/api/export", mainHost},
		{"other billing path stays on main", token, "/api/billing/getPlans", mainHost},
		{"relay call", token, relays, devicesHost},
		{"climate call", token, climate, devicesHost},
		{"ble call", token, "/api/ble/getBleDevices", devicesHost},
		{"button call", token, "/api/button/getButtonEventsForButton", devicesHost},
		{"deviceconfig call", token, "/api/deviceconfig/getFacetedConfig", devicesHost},
		{"ethernettester call", token, "/api/ethernettester/x", devicesHost},
		{"network call", token, "/api/network/x", devicesHost},
		{"occupancy call", token, "/api/occupancy/getOccupancyEventsForSensor", devicesHost},
		{"proximity call", token, "/api/proximity/getLocomotionEventsForTag", devicesHost},
		{"sensors call", token, "/api/sensors/getFootageSensorSeekpointsForSensor", devicesHost},
		{"tvos call", token, "/api/tvos/getTvOsConfigs", devicesHost},
		{"device health call", token, deviceHealth, devicesHost},
		{"device label call", token, deviceLabel, devicesHost},
		{"uptime export", token, uptimeExport, devicesHost},
		{"inventory export", token, invExport, devicesHost},
		{"climate events export", token, "/api/export/climateEvents", devicesHost},
		{"environmental gateway events export", token, "/api/export/environmentalGatewayEvents", devicesHost},
		{"door events export", token, "/api/export/doorEvents", devicesHost},
		{"motion events export", token, "/api/export/motionEvents", devicesHost},
		{"proximity events export", token, "/api/export/proximityEvents", devicesHost},
		{"proximity locomotion events export", token, "/api/export/proximityLocomotionEvents", devicesHost},
		{"diagnostic export", token, "/api/export/diagnostic", devicesHost},
		{"relay call with OAuth", oauth, relays, devicesHost},
		{"uptime export with OAuth", oauth, uptimeExport, devicesHost},
		{"other device path stays on main", token, "/api/device/getDevices", mainHost},
		{"device root stays on main", token, "/api/device", mainHost},
		{"people count export stays on main", token, "/api/export/peopleCountEvents", mainHost},
		{"device licenses export stays billing's", token, deviceLicExp, billingHost},
		{"non-service call", token, cameras, mainHost},
		{"eventSearch v1 stays on main", token, v1EventSearch, mainHost},

		// Look-alike paths stay on the main endpoint: the match is on whole path segments.
		{"component look-alike", token, "/api/componentEvents/x", mainHost},
		{"component segment not at the start", token, "/api/event/component/x", mainHost},
		{"case-sensitive component", token, "/api/Component/x", mainHost},
		{"search look-alike", token, "/api/searchFoo/x", mainHost},
		{"eventSearchV2 look-alike", token, "/api/eventSearchV2Foo/x", mainHost},
		{"case-sensitive search", token, "/api/Search/x", mainHost},
		{"robot look-alike", token, "/api/robots/x", mainHost},
		{"case-sensitive robot", token, "/api/Robot/getConfig", mainHost},
		{"guestmanagement look-alike", token, "/api/guestmanagementV2/x", mainHost},
		{"case-sensitive guestmanagement", token, "/api/guestManagement/getGuestTypes", mainHost},
		{"kiosk look-alike", token, "/api/kiosks/x", mainHost},
		{"guest synthetics stay on main", token, "/api/synthetics/guest", mainHost},
		{"integrations look-alike", token, "/api/integrationsV2/x", mainHost},
		{"case-sensitive integrations", token, "/api/Integrations/getOrgIntegrationsV2", mainHost},
		{"accessControl look-alike is integrations'", token, "/api/integrations/accessControlV2/x", integrationsHost},
		{"customer look-alike", token, "/api/customers/x", mainHost},
		{"case-sensitive customer", token, "/api/Customer/getCurrentUser", mainHost},
		{"license look-alike", token, "/api/licenseKeys/x", mainHost},
		{"invoice look-alike", token, "/api/invoices/x", mainHost},
		{"billing subscription look-alike", token, "/api/billing/subscriptions/x", mainHost},
		{"device licenses export look-alike", token, "/api/export/deviceLicensesV2", mainHost},
		{"case-sensitive device licenses export", token, "/api/export/devicelicenses", mainHost},
		{"license segment not at the start", token, "/api/camera/license/x", mainHost},
		{"deviceconfig look-alike", token, "/api/deviceconfigV2/x", mainHost},
		{"relay look-alike", token, "/api/relays/x", mainHost},
		{"sensors look-alike", token, "/api/sensor/x", mainHost},
		{"case-sensitive climate", token, "/api/Climate/x", mainHost},
		{"device health look-alike", token, "/api/device/healthV2/x", mainHost},
		{"device label look-alike", token, "/api/device/labels/x", mainHost},
		{"uptime export look-alike", token, "/api/export/uptimeV2", mainHost},
		{"case-sensitive door events export", token, "/api/export/doorevents", mainHost},
		{"relay segment not at the start", token, "/api/camera/relay/x", mainHost},

		// No endpoint resolved for the service: its calls stay on the main endpoint.
		{"no component endpoint", noServices, door, mainHost},
		{"no search endpoint", noServices, plates, mainHost},
		{"no eventSearchV2 endpoint", noServices, accessEvents, mainHost},
		{"no robot endpoint", noServices, robotConfig, mainHost},
		{"no guest endpoint", noServices, guestTypes, mainHost},
		{"no guest endpoint, kiosk", noServices, kiosk, mainHost},
		{"no integrations endpoint", noServices, orgIntegs, mainHost},
		{"no integrations endpoint, boulevard", noServices, boulevard, mainHost},
		{"no billing endpoint", noServices, currentUser, mainHost},
		{"no billing endpoint, device licenses export", noServices, deviceLicExp, mainHost},
		{"no devices endpoint", noServices, relays, mainHost},
		{"no devices endpoint, device health", noServices, deviceHealth, mainHost},
		{"no devices endpoint, uptime export", noServices, uptimeExport, mainHost},
		{"only search resolved: search", searchOnly, plates, searchHost},
		{"only search resolved: component", searchOnly, door, mainHost},
		{"only search resolved: robot", searchOnly, robotConfig, mainHost},
		{"only search resolved: guest", searchOnly, kiosk, mainHost},
		{"only search resolved: integrations", searchOnly, orgIntegs, mainHost},
		{"only search resolved: billing", searchOnly, licenses, mainHost},
		{"only search resolved: devices", searchOnly, relays, mainHost},

		// A client certificate keeps every call on the main endpoint.
		{"client certificate, component", cert, door, mainHost},
		{"client certificate, elevator", cert, elevator, mainHost},
		{"client certificate, search", cert, plates, mainHost},
		{"client certificate, eventSearchV2", cert, accessEvents, mainHost},
		{"client certificate, robot", cert, robotConfig, mainHost},
		{"client certificate, guestmanagement", cert, guestTypes, mainHost},
		{"client certificate, guestExternal", cert, guestByToken, mainHost},
		{"client certificate, kiosk", cert, kiosk, mainHost},
		{"client certificate, integrations", cert, orgIntegs, mainHost},
		{"client certificate, boulevard", cert, boulevard, mainHost},
		{"client certificate, customer", cert, currentUser, mainHost},
		{"client certificate, device licenses export", cert, deviceLicExp, mainHost},
		{"client certificate, relay", cert, relays, mainHost},
		{"client certificate, device label", cert, deviceLabel, mainHost},
		{"client certificate, inventory export", cert, invExport, mainHost},
		{"client certificate, non-service", cert, cameras, mainHost},
		{"cert auth type without cert files, component", certTypeNoFiles, door, componentHost},
		{"cert auth type without cert files, search", certTypeNoFiles, plates, searchHost},
		{"cert auth type without cert files, robot", certTypeNoFiles, robotConfig, robotHost},
		{"cert auth type without cert files, guest", certTypeNoFiles, kiosk, guestHost},
		{"cert auth type without cert files, integrations", certTypeNoFiles, orgIntegs, integrationsHost},
		{"cert auth type without cert files, billing", certTypeNoFiles, licenses, billingHost},
		{"cert auth type without cert files, devices", certTypeNoFiles, relays, devicesHost},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := baseURL(tc.cfg, tc.path); got != tc.want {
				t.Errorf("baseURL(%s) = %q, want %q", tc.path, got, tc.want)
			}
		})
	}
}

// APICall sends each request to the host baseURL picks, with the same path and credentials.
func TestAPICallSendsServiceCallsToServiceHosts(t *testing.T) {
	type hit struct{ host, path, apiKey string }
	var mu sync.Mutex
	var hits []hit
	server := func(name string) *httptest.Server {
		return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			mu.Lock()
			hits = append(hits, hit{name, r.URL.Path, r.Header.Get("x-auth-apikey")})
			mu.Unlock()
			_, _ = w.Write([]byte(`{}`))
		}))
	}
	mainSrv, componentSrv, searchSrv, robotSrv, guestSrv, integrationsSrv, billingSrv, devicesSrv := server("main"),
		server("component"), server("search"), server("robot"), server("guest"), server("integrations"), server("billing"),
		server("devices")
	for _, s := range []*httptest.Server{mainSrv, componentSrv, searchSrv, robotSrv, guestSrv, integrationsSrv, billingSrv,
		devicesSrv} {
		defer s.Close()
	}

	direct := config.Config{AuthType: config.AuthTypeToken, ApiKey: "key-1", EndpointURL: mainSrv.URL,
		ServiceEndpoints: map[string]string{"component": componentSrv.URL, "search": searchSrv.URL, "robot": robotSrv.URL,
			"guest": guestSrv.URL, "integrations": integrationsSrv.URL, "billing": billingSrv.URL, "devices": devicesSrv.URL}}
	fallback := config.Config{AuthType: config.AuthTypeToken, ApiKey: "key-1", EndpointURL: mainSrv.URL}

	for _, tc := range []struct {
		name     string
		cfg      config.Config
		path     string
		wantHost string
	}{
		{"component call", direct, "/api/component/findAccessControlledDoors", "component"},
		{"elevator call", direct, "/api/component/elevator/findAccessControlledElevatorLandingShadows", "component"},
		{"search call", direct, "/api/search/searchLicensePlates", "search"},
		{"eventSearchV2 call", direct, "/api/eventSearchV2/searchIntegrationAccessEvents", "search"},
		{"robot call", direct, "/api/robot/getConfig", "robot"},
		{"guestmanagement call", direct, "/api/guestmanagement/getGuestTypes", "guest"},
		{"guestExternal call", direct, "/api/guestExternal/updateGuestByToken", "guest"},
		{"kiosk call", direct, "/api/kiosk/updateKiosk", "guest"},
		{"integrations call", direct, "/api/integrations/getOrgIntegrationsV2", "integrations"},
		{"boulevard call", direct, "/api/boulevard/unlock", "integrations"},
		{"accessControl integrations call", direct, "/api/integrations/accessControl/getKisiDoors", "main"},
		{"customer call", direct, "/api/customer/getCurrentUser", "billing"},
		{"license call", direct, "/api/license/getLicenses", "billing"},
		{"device licenses export call", direct, "/api/export/deviceLicenses", "billing"},
		{"other export call", direct, "/api/export/users", "main"},
		{"relay call", direct, "/api/relay/getRelays", "devices"},
		{"device health call", direct, "/api/device/health/getDeviceHealthTracking", "devices"},
		{"uptime export call", direct, "/api/export/uptime", "devices"},
		{"other device call", direct, "/api/device/getDevices", "main"},
		{"non-service call", direct, "/api/camera/getMinimalCameraStateList", "main"},
		{"component call without service endpoints", fallback, "/api/component/findAccessControlledDoors", "main"},
		{"search call without service endpoints", fallback, "/api/search/searchLicensePlates", "main"},
		{"robot call without service endpoints", fallback, "/api/robot/getConfig", "main"},
		{"guest call without service endpoints", fallback, "/api/kiosk/updateKiosk", "main"},
		{"integrations call without service endpoints", fallback, "/api/integrations/getOrgIntegrationsV2", "main"},
		{"billing call without service endpoints", fallback, "/api/customer/getCurrentUser", "main"},
		{"devices call without service endpoints", fallback, "/api/relay/getRelays", "main"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			mu.Lock()
			hits = nil
			mu.Unlock()
			if _, err := APICall(tc.cfg, tc.path, map[string]any{}); err != nil {
				t.Fatal(err)
			}
			mu.Lock()
			defer mu.Unlock()
			want := hit{tc.wantHost, tc.path, "key-1"}
			if len(hits) != 1 || hits[0] != want {
				t.Errorf("requests = %+v, want [%+v]", hits, want)
			}
		})
	}
}
