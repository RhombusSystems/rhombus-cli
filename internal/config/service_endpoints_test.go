package config

import (
	"reflect"
	"testing"

	"github.com/spf13/cobra"
)

const (
	customEndpoint    = "https://api2.itg.rhombussystems.com"
	profileOverride   = "https://service.profile.example"
	envOverride       = "https://service.env.example"
	flagOverride      = "https://service.flag.example"
	otherCustomTarget = "http://localhost:8451"
)

// The table itself, spelled out: hosts, path prefixes and override names are user-facing.
func TestServiceTable(t *testing.T) {
	want := []Service{
		{
			Name:       "component",
			Prefixes:   []string{"/api/component"},
			USEndpoint: "https://api-component.rhombussystems.com",
			EUEndpoint: "https://api-component.eu.rhombussystems.com",
			Flag:       "component-endpoint-url",
			EnvVar:     "RHOMBUS_COMPONENT_ENDPOINT_URL",
			ProfileKey: "component_endpoint_url",
		},
		{
			Name:       "search",
			Prefixes:   []string{"/api/search", "/api/eventSearchV2"},
			USEndpoint: "https://api-search.rhombussystems.com",
			EUEndpoint: "https://api-search.eu.rhombussystems.com",
			Flag:       "search-endpoint-url",
			EnvVar:     "RHOMBUS_SEARCH_ENDPOINT_URL",
			ProfileKey: "search_endpoint_url",
		},
		{
			Name:       "robot",
			Prefixes:   []string{"/api/robot"},
			USEndpoint: "https://api-robot.rhombussystems.com",
			EUEndpoint: "https://api-robot.eu.rhombussystems.com",
			Flag:       "robot-endpoint-url",
			EnvVar:     "RHOMBUS_ROBOT_ENDPOINT_URL",
			ProfileKey: "robot_endpoint_url",
		},
		{
			Name:       "guest",
			Prefixes:   []string{"/api/guestmanagement", "/api/guestExternal", "/api/kiosk"},
			USEndpoint: "https://api-guest.rhombussystems.com",
			EUEndpoint: "https://api-guest.eu.rhombussystems.com",
			Flag:       "guest-endpoint-url",
			EnvVar:     "RHOMBUS_GUEST_ENDPOINT_URL",
			ProfileKey: "guest_endpoint_url",
		},
		{
			Name:       "integrations",
			Prefixes:   []string{"/api/integrations", "/api/boulevard"},
			Excludes:   []string{"/api/integrations/accessControl"},
			USEndpoint: "https://api-integrations.rhombussystems.com",
			EUEndpoint: "https://api-integrations.eu.rhombussystems.com",
			Flag:       "integrations-endpoint-url",
			EnvVar:     "RHOMBUS_INTEGRATIONS_ENDPOINT_URL",
			ProfileKey: "integrations_endpoint_url",
		},
		{
			Name: "billing",
			Prefixes: []string{"/api/billing/subscription", "/api/customer", "/api/invoice", "/api/license",
				"/api/export/deviceLicenses"},
			USEndpoint: "https://api-billing.rhombussystems.com",
			EUEndpoint: "https://api-billing.eu.rhombussystems.com",
			Flag:       "billing-endpoint-url",
			EnvVar:     "RHOMBUS_BILLING_ENDPOINT_URL",
			ProfileKey: "billing_endpoint_url",
		},
		{
			Name: "devices",
			Prefixes: []string{"/api/ble", "/api/button", "/api/climate", "/api/device/health", "/api/device/label",
				"/api/deviceconfig", "/api/ethernettester", "/api/network", "/api/occupancy", "/api/proximity",
				"/api/relay", "/api/sensors", "/api/tvos", "/api/export/climateEvents",
				"/api/export/environmentalGatewayEvents", "/api/export/doorEvents", "/api/export/motionEvents",
				"/api/export/proximityEvents", "/api/export/proximityLocomotionEvents", "/api/export/uptime",
				"/api/export/diagnostic", "/api/export/inventory"},
			USEndpoint: "https://api-devices.rhombussystems.com",
			EUEndpoint: "https://api-devices.eu.rhombussystems.com",
			Flag:       "devices-endpoint-url",
			EnvVar:     "RHOMBUS_DEVICES_ENDPOINT_URL",
			ProfileKey: "devices_endpoint_url",
		},
	}
	if len(Services) != len(want) {
		t.Fatalf("len(Services) = %d, want %d", len(Services), len(want))
	}
	for i, w := range want {
		if got := Services[i]; !reflect.DeepEqual(got, w) {
			t.Errorf("Services[%d] = %+v, want %+v", i, got, w)
		}
	}
}

func TestServiceEndpointForRegion(t *testing.T) {
	for _, tc := range []struct {
		svc          Service
		region, want string
	}{
		{ComponentService, RegionUS, "https://api-component.rhombussystems.com"},
		{ComponentService, RegionEU, "https://api-component.eu.rhombussystems.com"},
		{ComponentService, "", "https://api-component.rhombussystems.com"},
		{ComponentService, "ap", "https://api-component.rhombussystems.com"},
		{SearchService, RegionUS, "https://api-search.rhombussystems.com"},
		{SearchService, RegionEU, "https://api-search.eu.rhombussystems.com"},
		{SearchService, "", "https://api-search.rhombussystems.com"},
		{SearchService, "ap", "https://api-search.rhombussystems.com"},
		{RobotService, RegionUS, "https://api-robot.rhombussystems.com"},
		{RobotService, RegionEU, "https://api-robot.eu.rhombussystems.com"},
		{RobotService, "", "https://api-robot.rhombussystems.com"},
		{RobotService, "ap", "https://api-robot.rhombussystems.com"},
		{GuestService, RegionUS, "https://api-guest.rhombussystems.com"},
		{GuestService, RegionEU, "https://api-guest.eu.rhombussystems.com"},
		{GuestService, "", "https://api-guest.rhombussystems.com"},
		{GuestService, "ap", "https://api-guest.rhombussystems.com"},
		{IntegrationsService, RegionUS, "https://api-integrations.rhombussystems.com"},
		{IntegrationsService, RegionEU, "https://api-integrations.eu.rhombussystems.com"},
		{IntegrationsService, "", "https://api-integrations.rhombussystems.com"},
		{IntegrationsService, "ap", "https://api-integrations.rhombussystems.com"},
		{BillingService, RegionUS, "https://api-billing.rhombussystems.com"},
		{BillingService, RegionEU, "https://api-billing.eu.rhombussystems.com"},
		{BillingService, "", "https://api-billing.rhombussystems.com"},
		{BillingService, "ap", "https://api-billing.rhombussystems.com"},
		{DevicesService, RegionUS, "https://api-devices.rhombussystems.com"},
		{DevicesService, RegionEU, "https://api-devices.eu.rhombussystems.com"},
		{DevicesService, "", "https://api-devices.rhombussystems.com"},
		{DevicesService, "ap", "https://api-devices.rhombussystems.com"},
	} {
		if got := tc.svc.EndpointForRegion(tc.region); got != tc.want {
			t.Errorf("%s.EndpointForRegion(%q) = %q, want %q", tc.svc.Name, tc.region, got, tc.want)
		}
	}
}

// Paths match a service on whole path segments only, and each path belongs to at most one service.
func TestServiceServes(t *testing.T) {
	for _, tc := range []struct {
		path string
		want string // service name, "" for the main endpoint
	}{
		{"/api/component/createAccessControlledDoor", "component"},
		{"/api/component/elevator/findAccessControlledElevatorLandingShadows", "component"},
		{"/api/component", "component"},
		{"/api/componentEvents/x", ""},
		{"/api/Component/x", ""},
		{"/api/event/component/x", ""},
		{"/api/doorbellcamera/findComponentEventsForDoorbellCamera", ""},

		{"/api/search/searchLicensePlates", "search"},
		{"/api/search", "search"},
		{"/api/eventSearchV2/searchIntegrationAccessEvents", "search"},
		{"/api/eventSearchV2", "search"},
		{"/api/searchFoo/x", ""},
		{"/api/searchFoo", ""},
		{"/api/eventSearch/getEventSeekpoints", ""},
		{"/api/eventSearchV2Foo/x", ""},
		{"/api/eventSearchV3/x", ""},
		{"/api/Search/x", ""},
		{"/api/camera/search/x", ""},

		{"/api/robot/getConfig", "robot"},
		{"/api/robot", "robot"},
		{"/api/robots/x", ""},
		{"/api/robotics", ""},
		{"/api/Robot/getConfig", ""},
		{"/api/camera/robot/x", ""},

		{"/api/guestmanagement/getGuestTypes", "guest"},
		{"/api/guestmanagement", "guest"},
		{"/api/guestExternal/updateGuestByToken", "guest"},
		{"/api/guestExternal", "guest"},
		{"/api/kiosk/updateKiosk", "guest"},
		{"/api/kiosk", "guest"},
		{"/api/guestManagement/getGuestTypes", ""},
		{"/api/guestexternal/updateGuestByToken", ""},
		{"/api/guest/x", ""},
		{"/api/guestmanagementV2/x", ""},
		{"/api/kiosks/x", ""},
		{"/api/Kiosk/updateKiosk", ""},
		{"/api/synthetics/guest", ""},
		{"/api/camera/kiosk/x", ""},

		{"/api/integrations/getOrgIntegrationsV2", "integrations"},
		{"/api/integrations/webhooks/getWebhookIntegration", "integrations"},
		{"/api/integrations/IoT/getShellyIntegration", "integrations"},
		{"/api/integrations", "integrations"},
		{"/api/boulevard/unlock", "integrations"},
		{"/api/boulevard", "integrations"},
		{"/api/integrationsV2/x", ""},
		{"/api/Integrations/getOrgIntegrationsV2", ""},
		{"/api/boulevards/x", ""},
		{"/api/camera/integrations/x", ""},
		// The access control integrations are the access control service's: main endpoint.
		{"/api/integrations/accessControl/getKisiDoors", ""},
		{"/api/integrations/accessControl/aperio/getAperioIntegration", ""},
		{"/api/integrations/accessControl", ""},
		// Excludes match on whole segments too.
		{"/api/integrations/accessControlV2/x", "integrations"},
		{"/api/integrations/accesscontrol/x", "integrations"},

		{"/api/customer/getCurrentUser", "billing"},
		{"/api/customer/updateCurrentUserNotificationSettings", "billing"},
		{"/api/customer", "billing"},
		{"/api/license/getLicenses", "billing"},
		{"/api/license/claimkey/getClaimKey", "billing"},
		{"/api/license", "billing"},
		{"/api/invoice/getInvoices", "billing"},
		{"/api/invoice", "billing"},
		{"/api/billing/subscription/getSubscription", "billing"},
		{"/api/billing/subscription", "billing"},
		{"/api/export/deviceLicenses", "billing"},
		{"/api/export/deviceLicenses/x", "billing"},
		{"/api/customers/x", ""},
		{"/api/Customer/getCurrentUser", ""},
		{"/api/licenses/x", ""},
		{"/api/invoices/x", ""},
		{"/api/billing", ""},
		{"/api/billing/getPlans", ""},
		{"/api/billing/subscriptions/x", ""},
		{"/api/camera/license/x", ""},
		// Only the device licenses export is billing's: the rest of /api/export stays on the main endpoint.
		{"/api/export", ""},
		{"/api/export/users", ""},
		{"/api/export/audit", ""},
		{"/api/export/deviceLicensesV2", ""},
		{"/api/export/devicelicenses", ""},

		{"/api/ble/getBleDevices", "devices"},
		{"/api/ble", "devices"},
		{"/api/button/getButtonEventsForButton", "devices"},
		{"/api/climate/getClimateEventsForSensor", "devices"},
		{"/api/climate", "devices"},
		{"/api/deviceconfig/getFacetedConfig", "devices"},
		{"/api/deviceconfig", "devices"},
		{"/api/ethernettester/x", "devices"},
		{"/api/network/x", "devices"},
		{"/api/occupancy/getOccupancyEventsForSensor", "devices"},
		{"/api/proximity/getLocomotionEventsForTag", "devices"},
		{"/api/relay/addThirdPartyCameraViaOnvif", "devices"},
		{"/api/relay/x/y", "devices"},
		{"/api/sensors/getFootageSensorSeekpointsForSensor", "devices"},
		{"/api/tvos/getTvOsConfigs", "devices"},
		{"/api/tvos", "devices"},
		{"/api/buttons/x", ""},
		{"/api/Climate/x", ""},
		{"/api/deviceconfigV2/x", ""},
		{"/api/networks/x", ""},
		{"/api/relays/x", ""},
		{"/api/sensor/x", ""},
		{"/api/sensorsV2/x", ""},
		{"/api/camera/relay/x", ""},
		{"/api/door/climate/x", ""},
		// Of /api/device only health and label are devices'.
		{"/api/device/health/getDeviceHealthTracking", "devices"},
		{"/api/device/health", "devices"},
		{"/api/device/label/addDeviceLabel", "devices"},
		{"/api/device/label", "devices"},
		{"/api/device", ""},
		{"/api/device/getDevices", ""},
		{"/api/device/healthV2/x", ""},
		{"/api/device/labels/x", ""},
		{"/api/device/Health/x", ""},
		// Of /api/export only these nine exports are devices'; the device licenses export stays billing's.
		{"/api/export/climateEvents", "devices"},
		{"/api/export/environmentalGatewayEvents", "devices"},
		{"/api/export/doorEvents", "devices"},
		{"/api/export/motionEvents", "devices"},
		{"/api/export/proximityEvents", "devices"},
		{"/api/export/proximityLocomotionEvents", "devices"},
		{"/api/export/uptime", "devices"},
		{"/api/export/diagnostic", "devices"},
		{"/api/export/inventory", "devices"},
		{"/api/export/inventory/x", "devices"},
		{"/api/export/peopleCountEvents", ""},
		{"/api/export/vehicleEvents", ""},
		{"/api/export/countReports", ""},
		{"/api/export/doorEventsV2", ""},
		{"/api/export/proximity", ""},
		{"/api/export/Uptime", ""},

		{"/api/camera/getMinimalCameraStateList", ""},
		{"", ""},
	} {
		var served []string
		for _, s := range Services {
			if s.Serves(tc.path) {
				served = append(served, s.Name)
			}
		}
		switch {
		case tc.want == "" && len(served) != 0:
			t.Errorf("%q served by %v, want main endpoint", tc.path, served)
		case tc.want != "" && (len(served) != 1 || served[0] != tc.want):
			t.Errorf("%q served by %v, want only %s", tc.path, served, tc.want)
		}
	}
}

// No path is served by two services, so ServiceEndpointFor, which takes the first service that serves a path, never
// depends on the order of Services: each service's own prefixes, and the paths below them, are served by that service
// alone. A prefix nested under another service's (e.g. a "/api/export" service next to billing's
// "/api/export/deviceLicenses") fails here unless the outer service Excludes it.
func TestServicePrefixesDisjoint(t *testing.T) {
	for _, owner := range Services {
		for _, p := range owner.Prefixes {
			for _, path := range []string{p, p + "/x"} {
				var served []string
				for _, s := range Services {
					if s.Serves(path) {
						served = append(served, s.Name)
					}
				}
				if len(served) != 1 || served[0] != owner.Name {
					t.Errorf("%q (%s prefix %q) served by %v, want only %s", path, owner.Name, p, served, owner.Name)
				}
			}
		}
	}
}

// rootWithFlags returns a root command carrying the CLI's global flags, parsed from args.
func rootWithFlags(t *testing.T, args ...string) *cobra.Command {
	t.Helper()
	root := &cobra.Command{Use: "rhombus"}
	pf := root.PersistentFlags()
	for _, name := range []string{"profile", "output", "api-key", "endpoint-url", "partner-org"} {
		pf.String(name, "", "")
	}
	for _, svc := range Services {
		pf.String(svc.Flag, "", "")
	}
	pf.Bool("verbose", false, "")
	if err := pf.Parse(args); err != nil {
		t.Fatal(err)
	}
	return root
}

// Each service's endpoint resolves the same way, independently of the others: its own override (flag > env >
// profile), else its host for the main endpoint's region, else none for a custom main endpoint.
func TestServiceEndpointResolution(t *testing.T) {
	type layer struct{ endpoint, override string }
	cases := []struct {
		name               string
		profile, env, flag layer
		region             string // region stored at login
		wantEndpoint       string
		wantRegion         string // region of wantEndpoint, "" when custom
		wantOverride       string // the service's endpoint when overridden, else its region default (or none)
	}{
		// Region default, from the main endpoint's region.
		{name: "US default", wantEndpoint: DefaultEndpointURL, wantRegion: RegionUS},
		{name: "EU profile endpoint", profile: layer{endpoint: EUEndpointURL}, wantEndpoint: EUEndpointURL, wantRegion: RegionEU},
		{name: "EU env endpoint", env: layer{endpoint: EUEndpointURL}, wantEndpoint: EUEndpointURL, wantRegion: RegionEU},
		{name: "EU flag endpoint", flag: layer{endpoint: EUEndpointURL}, wantEndpoint: EUEndpointURL, wantRegion: RegionEU},
		{name: "US flag endpoint over EU profile", profile: layer{endpoint: EUEndpointURL}, flag: layer{endpoint: DefaultEndpointURL},
			wantEndpoint: DefaultEndpointURL, wantRegion: RegionUS},
		{name: "EU flag endpoint over custom profile", profile: layer{endpoint: customEndpoint}, flag: layer{endpoint: EUEndpointURL},
			wantEndpoint: EUEndpointURL, wantRegion: RegionEU},
		{name: "explicit default endpoint is not custom", flag: layer{endpoint: DefaultEndpointURL},
			wantEndpoint: DefaultEndpointURL, wantRegion: RegionUS},

		// Explicit service endpoint: flag > env > profile > region default.
		{name: "profile override", profile: layer{override: profileOverride},
			wantEndpoint: DefaultEndpointURL, wantRegion: RegionUS, wantOverride: profileOverride},
		{name: "env override", env: layer{override: envOverride},
			wantEndpoint: DefaultEndpointURL, wantRegion: RegionUS, wantOverride: envOverride},
		{name: "flag override", flag: layer{override: flagOverride},
			wantEndpoint: DefaultEndpointURL, wantRegion: RegionUS, wantOverride: flagOverride},
		{name: "env beats profile", profile: layer{override: profileOverride}, env: layer{override: envOverride},
			wantEndpoint: DefaultEndpointURL, wantRegion: RegionUS, wantOverride: envOverride},
		{name: "flag beats env and profile", profile: layer{override: profileOverride}, env: layer{override: envOverride},
			flag: layer{override: flagOverride}, wantEndpoint: DefaultEndpointURL, wantRegion: RegionUS, wantOverride: flagOverride},
		{name: "override beats EU region default", profile: layer{endpoint: EUEndpointURL, override: profileOverride},
			wantEndpoint: EUEndpointURL, wantRegion: RegionEU, wantOverride: profileOverride},

		// A custom main endpoint with no service endpoint keeps the service's calls on it.
		{name: "custom profile endpoint", profile: layer{endpoint: customEndpoint}, wantEndpoint: customEndpoint},
		{name: "custom env endpoint", env: layer{endpoint: customEndpoint}, wantEndpoint: customEndpoint},
		{name: "custom flag endpoint", flag: layer{endpoint: customEndpoint}, wantEndpoint: customEndpoint},
		{name: "custom flag endpoint over EU profile", profile: layer{endpoint: EUEndpointURL}, flag: layer{endpoint: customEndpoint},
			wantEndpoint: customEndpoint},
		{name: "custom endpoint ignores stored region", profile: layer{endpoint: otherCustomTarget}, region: RegionEU,
			wantEndpoint: otherCustomTarget},
		{name: "trailing slash counts as custom", flag: layer{endpoint: DefaultEndpointURL + "/"},
			wantEndpoint: DefaultEndpointURL + "/"},

		// ...unless the service's endpoint is set too, at any layer.
		{name: "custom endpoint with profile override", flag: layer{endpoint: customEndpoint}, profile: layer{override: profileOverride},
			wantEndpoint: customEndpoint, wantOverride: profileOverride},
		{name: "custom endpoint with env override", profile: layer{endpoint: customEndpoint}, env: layer{override: envOverride},
			wantEndpoint: customEndpoint, wantOverride: envOverride},
		{name: "custom endpoint with flag override", env: layer{endpoint: customEndpoint}, flag: layer{override: flagOverride},
			wantEndpoint: customEndpoint, wantOverride: flagOverride},
	}

	for _, svc := range Services {
		for _, tc := range cases {
			t.Run(svc.Name+"/"+tc.name, func(t *testing.T) {
				setHome(t)
				fields := map[string]string{}
				if tc.profile.endpoint != "" {
					fields["endpoint_url"] = tc.profile.endpoint
				}
				if tc.profile.override != "" {
					fields[svc.ProfileKey] = tc.profile.override
				}
				if tc.region != "" {
					fields["region"] = tc.region
				}
				if err := saveConfigFields(DefaultProfile, fields); err != nil {
					t.Fatal(err)
				}
				t.Setenv("RHOMBUS_ENDPOINT_URL", tc.env.endpoint)
				t.Setenv(svc.EnvVar, tc.env.override)

				var args []string
				if tc.flag.endpoint != "" {
					args = append(args, "--endpoint-url", tc.flag.endpoint)
				}
				if tc.flag.override != "" {
					args = append(args, "--"+svc.Flag, tc.flag.override)
				}

				// want is what every service should resolve to: the override for svc, the region default (or
				// nothing for a custom main endpoint) for svc without one and for every other service.
				want := func(s Service) string {
					if s.Name == svc.Name && tc.wantOverride != "" {
						return tc.wantOverride
					}
					if tc.wantRegion == "" {
						return ""
					}
					return s.EndpointForRegion(tc.wantRegion)
				}
				check := func(from string, cfg Config) {
					t.Helper()
					if cfg.EndpointURL != tc.wantEndpoint {
						t.Errorf("%s EndpointURL = %q, want %q", from, cfg.EndpointURL, tc.wantEndpoint)
					}
					for _, s := range Services {
						if got := cfg.ServiceEndpoints[s.Name]; got != want(s) {
							t.Errorf("%s ServiceEndpoints[%s] = %q, want %q", from, s.Name, got, want(s))
						}
					}
				}

				check("LoadFromCmd", LoadFromCmd(rootWithFlags(t, args...)))
				// LoadConfig (no flags) resolves the same way from the env and profile layers.
				if tc.flag == (layer{}) {
					check("LoadConfig", LoadConfig(DefaultProfile))
				}
			})
		}
	}
}

// A named profile reads each service's key from its own "profile <name>" section.
func TestServiceEndpointNamedProfile(t *testing.T) {
	for _, svc := range Services {
		t.Run(svc.Name, func(t *testing.T) {
			setHome(t)
			if err := saveConfigFields("work", map[string]string{"endpoint_url": customEndpoint, svc.ProfileKey: profileOverride}); err != nil {
				t.Fatal(err)
			}
			work := LoadConfig("work")
			for _, s := range Services {
				want := ""
				if s.Name == svc.Name {
					want = profileOverride
				}
				if got := work.ServiceEndpoints[s.Name]; got != want {
					t.Errorf("work ServiceEndpoints[%s] = %q, want %q", s.Name, got, want)
				}
			}
			for _, s := range Services {
				if got := LoadConfig(DefaultProfile).ServiceEndpoints[s.Name]; got != s.USEndpoint {
					t.Errorf("default ServiceEndpoints[%s] = %q, want %q", s.Name, got, s.USEndpoint)
				}
			}
		})
	}
}

func TestServiceEndpointFor(t *testing.T) {
	cfg := Config{ServiceEndpoints: map[string]string{"component": "https://c.example", "search": "https://s.example",
		"guest": "https://g.example", "integrations": "https://i.example", "billing": "https://b.example",
		"devices": "https://d.example"}}
	for _, tc := range []struct{ path, want string }{
		{"/api/component/findAccessControlledDoors", "https://c.example"},
		{"/api/search/searchLicensePlates", "https://s.example"},
		{"/api/eventSearchV2/searchIntegrationAccessEvents", "https://s.example"},
		{"/api/guestmanagement/getGuestTypes", "https://g.example"},
		{"/api/guestExternal/updateGuestByToken", "https://g.example"},
		{"/api/kiosk/updateKiosk", "https://g.example"},
		{"/api/integrations/getOrgIntegrationsV2", "https://i.example"},
		{"/api/boulevard/unlock", "https://i.example"},
		{"/api/integrations/accessControl/getKisiDoors", ""}, // excluded: main endpoint
		{"/api/customer/getCurrentUser", "https://b.example"},
		{"/api/license/getLicenses", "https://b.example"},
		{"/api/invoice/getInvoices", "https://b.example"},
		{"/api/billing/subscription/getSubscription", "https://b.example"},
		{"/api/export/deviceLicenses", "https://b.example"},
		{"/api/export/deviceLicenses/x", "https://b.example"},
		{"/api/export/users", ""}, // neither billing's nor devices': main endpoint
		{"/api/relay/getRelays", "https://d.example"},
		{"/api/climate/getClimateEventsForSensor", "https://d.example"},
		{"/api/device/health/getDeviceHealthTracking", "https://d.example"},
		{"/api/device/label/addDeviceLabel", "https://d.example"},
		{"/api/device/getDevices", ""}, // not devices': main endpoint
		{"/api/export/uptime", "https://d.example"},
		{"/api/export/inventory", "https://d.example"},
		{"/api/robot/getConfig", ""}, // no robot endpoint resolved
		{"/api/camera/getMinimalCameraStateList", ""},
	} {
		if got := cfg.ServiceEndpointFor(tc.path); got != tc.want {
			t.Errorf("ServiceEndpointFor(%q) = %q, want %q", tc.path, got, tc.want)
		}
	}
	if got := (Config{}).ServiceEndpointFor("/api/component/x"); got != "" {
		t.Errorf("zero Config ServiceEndpointFor = %q, want empty", got)
	}
}

func TestIsServiceFlag(t *testing.T) {
	for _, tc := range []struct {
		name string
		want bool
	}{
		{"component-endpoint-url", true},
		{"search-endpoint-url", true},
		{"robot-endpoint-url", true},
		{"guest-endpoint-url", true},
		{"integrations-endpoint-url", true},
		{"billing-endpoint-url", true},
		{"devices-endpoint-url", true},
		{"endpoint-url", false},
		{"license-plate", false},
	} {
		if got := IsServiceFlag(tc.name); got != tc.want {
			t.Errorf("IsServiceFlag(%q) = %v, want %v", tc.name, got, tc.want)
		}
	}
}

// The global flags' help text names every path the service serves.
func TestServiceFlagUsage(t *testing.T) {
	for _, tc := range []struct {
		svc  Service
		want string
	}{
		{RobotService, "Override endpoint URL for /api/robot* calls (default: the region's robot host)"},
		{SearchService, "Override endpoint URL for /api/search* and /api/eventSearchV2* calls (default: the region's search host)"},
		{GuestService, "Override endpoint URL for /api/guestmanagement*, /api/guestExternal* and /api/kiosk* calls (default: the region's guest host)"},
		{IntegrationsService, "Override endpoint URL for /api/integrations* and /api/boulevard* calls except /api/integrations/accessControl* (default: the region's integrations host)"},
		{BillingService, "Override endpoint URL for /api/billing/subscription*, /api/customer*, /api/invoice*, /api/license* and /api/export/deviceLicenses* calls (default: the region's billing host)"},
		{DevicesService, "Override endpoint URL for /api/ble*, /api/button*, /api/climate*, /api/device/health*, /api/device/label*, /api/deviceconfig*, /api/ethernettester*, /api/network*, /api/occupancy*, /api/proximity*, /api/relay*, /api/sensors*, /api/tvos*, /api/export/climateEvents*, /api/export/environmentalGatewayEvents*, /api/export/doorEvents*, /api/export/motionEvents*, /api/export/proximityEvents*, /api/export/proximityLocomotionEvents*, /api/export/uptime*, /api/export/diagnostic* and /api/export/inventory* calls (default: the region's devices host)"},
	} {
		if got := tc.svc.FlagUsage(); got != tc.want {
			t.Errorf("%s.FlagUsage() = %q, want %q", tc.svc.Name, got, tc.want)
		}
	}
}
