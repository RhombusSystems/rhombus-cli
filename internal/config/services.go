package config

import (
	"strings"
)

// Service is an API service that runs apart from the main API and has its own
// public host per region. The CLI calls those hosts directly: a call to a path
// the service serves goes to Config.ServiceEndpoints[Name] rather than to
// EndpointURL (see Config.ServiceEndpointFor).
type Service struct {
	Name string // short name: the key in Config.ServiceEndpoints

	// Prefixes are the API paths the service serves, each matched on whole path
	// segments: "/api/search" covers "/api/search" and "/api/search/x" but not
	// "/api/searchFoo".
	Prefixes []string

	// Excludes are paths under Prefixes that the service does not serve
	// (another service's, which stay on the main endpoint), matched the same
	// way: "/api/integrations/accessControl" takes "/api/integrations/accessControl/x"
	// out of "/api/integrations" but not "/api/integrations/accessControlFoo".
	Excludes []string

	USEndpoint string // the service's public host in the US region (and unknown regions)
	EUEndpoint string // the service's public host in the EU region

	// Explicit overrides of the host, in order of precedence.
	Flag       string // global flag
	EnvVar     string // environment variable
	ProfileKey string // key in the profile's section of ~/.rhombus/config
}

var (
	ComponentService = Service{
		Name:       "component",
		Prefixes:   []string{"/api/component"},
		USEndpoint: "https://api-component.rhombussystems.com",
		EUEndpoint: "https://api-component.eu.rhombussystems.com",
		Flag:       "component-endpoint-url",
		EnvVar:     "RHOMBUS_COMPONENT_ENDPOINT_URL",
		ProfileKey: "component_endpoint_url",
	}
	SearchService = Service{
		Name:       "search",
		Prefixes:   []string{"/api/search", "/api/eventSearchV2"},
		USEndpoint: "https://api-search.rhombussystems.com",
		EUEndpoint: "https://api-search.eu.rhombussystems.com",
		Flag:       "search-endpoint-url",
		EnvVar:     "RHOMBUS_SEARCH_ENDPOINT_URL",
		ProfileKey: "search_endpoint_url",
	}
	RobotService = Service{
		Name:       "robot",
		Prefixes:   []string{"/api/robot"},
		USEndpoint: "https://api-robot.rhombussystems.com",
		EUEndpoint: "https://api-robot.eu.rhombussystems.com",
		Flag:       "robot-endpoint-url",
		EnvVar:     "RHOMBUS_ROBOT_ENDPOINT_URL",
		ProfileKey: "robot_endpoint_url",
	}
	GuestService = Service{
		Name:       "guest",
		Prefixes:   []string{"/api/guestmanagement", "/api/guestExternal", "/api/kiosk"},
		USEndpoint: "https://api-guest.rhombussystems.com",
		EUEndpoint: "https://api-guest.eu.rhombussystems.com",
		Flag:       "guest-endpoint-url",
		EnvVar:     "RHOMBUS_GUEST_ENDPOINT_URL",
		ProfileKey: "guest_endpoint_url",
	}
	IntegrationsService = Service{
		Name:     "integrations",
		Prefixes: []string{"/api/integrations", "/api/boulevard"},
		// The access control integrations belong to the access control
		// service, which has no host of its own yet: they stay on the main API.
		Excludes:   []string{"/api/integrations/accessControl"},
		USEndpoint: "https://api-integrations.rhombussystems.com",
		EUEndpoint: "https://api-integrations.eu.rhombussystems.com",
		Flag:       "integrations-endpoint-url",
		EnvVar:     "RHOMBUS_INTEGRATIONS_ENDPOINT_URL",
		ProfileKey: "integrations_endpoint_url",
	}
	BillingService = Service{
		Name: "billing",
		// Only the device licenses export is billing's: the rest of
		// /api/export stays on the main API.
		Prefixes: []string{"/api/billing/subscription", "/api/customer", "/api/invoice", "/api/license",
			"/api/export/deviceLicenses"},
		USEndpoint: "https://api-billing.rhombussystems.com",
		EUEndpoint: "https://api-billing.eu.rhombussystems.com",
		Flag:       "billing-endpoint-url",
		EnvVar:     "RHOMBUS_BILLING_ENDPOINT_URL",
		ProfileKey: "billing_endpoint_url",
	}
	DevicesService = Service{
		Name: "devices",
		// Of /api/device only health and label are devices', and of
		// /api/export only these nine exports: the rest of /api/device and
		// /api/export (billing's /api/export/deviceLicenses included) is not.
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
	}

	// Services lists every service the CLI calls at its own host. No path is
	// served by two of them (TestServicePrefixesDisjoint), so the order does
	// not matter to ServiceEndpointFor.
	Services = []Service{ComponentService, SearchService, RobotService, GuestService, IntegrationsService,
		BillingService, DevicesService}
)

// Serves reports whether path is one of the service's paths: under one of its
// Prefixes and none of its Excludes.
func (s Service) Serves(path string) bool {
	return underAny(path, s.Prefixes) && !underAny(path, s.Excludes)
}

// underAny reports whether path is one of prefixes or below one of them on a
// "/" boundary.
func underAny(path string, prefixes []string) bool {
	for _, p := range prefixes {
		if path == p || strings.HasPrefix(path, p+"/") {
			return true
		}
	}
	return false
}

// EndpointForRegion returns the service's public host for the given region.
// Unknown regions fall back to the US host.
func (s Service) EndpointForRegion(region string) string {
	if region == RegionEU {
		return s.EUEndpoint
	}
	return s.USEndpoint
}

// FlagUsage is the help text of the service's global flag.
func (s Service) FlagUsage() string {
	usage := "Override endpoint URL for " + pathPatterns(s.Prefixes) + " calls"
	if len(s.Excludes) > 0 {
		usage += " except " + pathPatterns(s.Excludes)
	}
	return usage + " (default: the region's " + s.Name + " host)"
}

// pathPatterns renders prefixes for help text, e.g. "/api/search* and /api/eventSearchV2*" or
// "/api/guestmanagement*, /api/guestExternal* and /api/kiosk*".
func pathPatterns(prefixes []string) string {
	patterns := make([]string, len(prefixes))
	for i, p := range prefixes {
		patterns[i] = p + "*"
	}
	if len(patterns) < 2 {
		return strings.Join(patterns, "")
	}
	return strings.Join(patterns[:len(patterns)-1], ", ") + " and " + patterns[len(patterns)-1]
}

// IsServiceFlag reports whether name is one of the services' global endpoint flags.
func IsServiceFlag(name string) bool {
	for _, s := range Services {
		if s.Flag == name {
			return true
		}
	}
	return false
}

// ServiceEndpointFor returns the host for a call to path when a service in
// Services serves it and has a resolved endpoint, or "" when the call goes to
// EndpointURL. It takes the first service that serves path, which is the only
// one: services' paths never overlap.
func (c Config) ServiceEndpointFor(path string) string {
	for _, s := range Services {
		if s.Serves(path) {
			return c.ServiceEndpoints[s.Name]
		}
	}
	return ""
}

// setServiceOverride records an explicitly configured endpoint for s. Empty
// values are ignored, so a lower-precedence override still applies.
func (c *Config) setServiceOverride(s Service, endpoint string) {
	if endpoint == "" {
		return
	}
	if c.serviceOverrides == nil {
		c.serviceOverrides = make(map[string]string, len(Services))
	}
	c.serviceOverrides[s.Name] = endpoint
}

// resolveServiceEndpoints sets ServiceEndpoints. Each service gets its explicit
// override if there is one; otherwise its host for the main endpoint's region,
// or no entry when the main endpoint is custom (not one of the regional
// defaults): a custom deployment's calls stay on that deployment.
func (c *Config) resolveServiceEndpoints() {
	region := RegionForEndpoint(c.EndpointURL)
	c.ServiceEndpoints = make(map[string]string, len(Services))
	for _, s := range Services {
		switch {
		case c.serviceOverrides[s.Name] != "":
			c.ServiceEndpoints[s.Name] = c.serviceOverrides[s.Name]
		case region != "":
			c.ServiceEndpoints[s.Name] = s.EndpointForRegion(region)
		}
	}
}
