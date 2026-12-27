package main

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/cert-manager/cert-manager/pkg/acme/webhook/apis/acme/v1alpha1"
	"github.com/cert-manager/cert-manager/pkg/issuer/acme/dns/util"
	logf "github.com/cert-manager/cert-manager/pkg/logs"
	"github.com/ovh/go-ovh/ovh"
)

func (s *ovhDNSProviderSolver) validateProviderConfig(cfg *ovhDNSProviderConfig, allowAmbientCredentials bool) error {
	log.V(logf.DebugLevel).Info("Entering validateProviderConfig() function")

	var err error

	if allowAmbientCredentials {
		// When allowAmbientCredentials is true, OVH client can load missing config
		// values from the environment variables and the ovh.conf files.
		// Ambient configuration should be located in ./ovh.conf, ~/.ovh.conf or /etc/ovh.conf
		// Note: This method isn't tested, and probably not widely used.
		// log.V(logf.WarnLevel).Info("Ambient credentials allowed, skipping config validation.")
		return nil
	}
	if cfg.Endpoint == "" {
		err = errors.New("no endpoint provided in OVH config")
		log.V(logf.ErrorLevel).Error(err, "No endpoint provided in OVH config")
		return err
	}
	// Reject an unknown resolution method here, so the error reaches cert-manager
	// before the webhook makes any OVH API call.
	if _, err := parseResolutionMethod(cfg.ResolutionMethod); err != nil {
		return err
	}
	switch cfg.AuthenticationMethod {
	case "application":
		if cfg.ApplicationKeyRef.Name == "" {
			err = errors.New("no application key provided in OVH config")
			log.V(logf.ErrorLevel).Error(err, "No application key provided in OVH config")
			return err
		}
		if cfg.ApplicationSecretRef.Name == "" {
			err = errors.New("no application secret provided in OVH config")
			log.V(logf.ErrorLevel).Error(err, "No application secret provided in OVH config")
			return err
		}
		if cfg.ApplicationConsumerKeyRef.Name == "" {
			err = errors.New("no application consumer key provided in OVH config")
			log.V(logf.ErrorLevel).Error(err, "No application consumer key provided in OVH config")
			return err
		}
	case "oauth2":
		if cfg.Oauth2ClientIDRef.Name == "" {
			err = errors.New("no oauth2 client ID provided in OVH config")
			log.V(logf.ErrorLevel).Error(err, "No oauth2 client ID provided in OVH config")
			return err
		}
		if cfg.Oauth2ClientSecretRef.Name == "" {
			err = errors.New("no oauth2 client secret provided in OVH config")
			log.V(logf.ErrorLevel).Error(err, "No oauth2 client secret provided in OVH config")
			return err
		}
	default:
		err = errors.New("invalid value for authentication method, allowed values: 'application' and 'oauth2'")
		log.V(logf.ErrorLevel).Error(err, "Invalid value for authentication method, allowed values: 'application' and 'oauth2'", "ovhAuthenticationMethod", cfg.AuthenticationMethod)
		return err
	}

	log.V(logf.DebugLevel).Info("Provider config: passed.")
	log.V(logf.DebugLevel).Info("Exiting validateProviderConfig() function")
	return nil
}

// `ovhClientApplication` creates an OVH client using Application credentials.
// These credentials consist of an Application Key, Application Secret, and
// Consumer Key, which are used to authenticate API requests.
func (s *ovhDNSProviderSolver) ovhClientApplication(ch *v1alpha1.ChallengeRequest, cfg *ovhDNSProviderConfig) (*ovh.Client, error) {
	log.V(logf.DebugLevel).Info("Entering ovhClientApplication() function")

	applicationKey, err := s.secret(cfg.ApplicationKeyRef, ch.ResourceNamespace)
	if err != nil {
		log.V(logf.ErrorLevel).Error(err, "Error retrieving application key from secret", "namespace", ch.ResourceNamespace, "secret", cfg.ApplicationKeyRef.Name, "key", cfg.ApplicationKeyRef.Key)
		return nil, err
	}

	applicationSecret, err := s.secret(cfg.ApplicationSecretRef, ch.ResourceNamespace)
	if err != nil {
		log.V(logf.ErrorLevel).Error(err, "Error retrieving application secret from secret", "namespace", ch.ResourceNamespace, "secret", cfg.ApplicationSecretRef.Name, "key", cfg.ApplicationSecretRef.Key)
		return nil, err
	}

	applicationConsumerKey, err := s.secret(cfg.ApplicationConsumerKeyRef, ch.ResourceNamespace)
	if err != nil {
		log.V(logf.ErrorLevel).Error(err, "Error retrieving application consumer key from secret", "namespace", ch.ResourceNamespace, "secret", cfg.ApplicationConsumerKeyRef.Name, "key", cfg.ApplicationConsumerKeyRef.Key)
		return nil, err
	}

	client, err := ovh.NewClient(cfg.Endpoint, applicationKey, applicationSecret, applicationConsumerKey)
	log.V(logf.DebugLevel).Info("Exiting ovhClientApplication() function")
	return client, err
}

// `ovhClientOAuth2` creates an OVH client using OAuth2 credentials.
// These credentials consist of a Client ID and Client Secret, which are used
// to authenticate API requests.
func (s *ovhDNSProviderSolver) ovhClientOAuth2(ch *v1alpha1.ChallengeRequest, cfg *ovhDNSProviderConfig) (*ovh.Client, error) {
	log.V(logf.DebugLevel).Info("Entering ovhClientOAuth2() function")

	oauth2ClientID, err := s.secret(cfg.Oauth2ClientIDRef, ch.ResourceNamespace)
	if err != nil {
		log.V(logf.ErrorLevel).Error(err, "Error retrieving OAuth2 client ID from secret", "namespace", ch.ResourceNamespace, "secret", cfg.Oauth2ClientIDRef.Name, "key", cfg.Oauth2ClientIDRef.Key)
		return nil, err
	}

	oauth2ClientSecret, err := s.secret(cfg.Oauth2ClientSecretRef, ch.ResourceNamespace)
	if err != nil {
		log.V(logf.ErrorLevel).Error(err, "Error retrieving OAuth2 client secret from secret", "namespace", ch.ResourceNamespace, "secret", cfg.Oauth2ClientSecretRef.Name, "key", cfg.Oauth2ClientSecretRef.Key)
		return nil, err
	}

	client, err := ovh.NewOAuth2Client(cfg.Endpoint, oauth2ClientID, oauth2ClientSecret)
	log.V(logf.DebugLevel).Info("Exiting ovhClientOAuth2() function")
	return client, err
}

// `ovhClient` creates and returns an OVH client based on the provided configuration.
// It also returns the decoded configuration, so a caller doesn't decode it twice.
func (s *ovhDNSProviderSolver) ovhClient(ch *v1alpha1.ChallengeRequest) (*ovh.Client, ovhDNSProviderConfig, error) {
	log.V(logf.DebugLevel).Info("Entering ovhClient() function")
	cfg, err := loadConfig(ch.Config)
	if err != nil {
		return nil, cfg, err
	}

	log.V(logf.DebugLevel).Info("Resource namespace", "namespace", ch.ResourceNamespace)

	err = s.validateProviderConfig(&cfg, ch.AllowAmbientCredentials)
	if err != nil {
		log.V(logf.ErrorLevel).Error(err, "Failed to validate OVH config")
		return nil, cfg, err
	}

	switch cfg.AuthenticationMethod {
	case "application":
		log.V(logf.DebugLevel).Info("Exiting ovhClient() function", "method", cfg.AuthenticationMethod)
		client, err := s.ovhClientApplication(ch, &cfg)
		return client, cfg, err
	case "oauth2":
		log.V(logf.DebugLevel).Info("Exiting ovhClient() function", "method", cfg.AuthenticationMethod)
		client, err := s.ovhClientOAuth2(ch, &cfg)
		return client, cfg, err
	default:
		log.V(logf.DebugLevel).Info("Exiting ovhClient() function", "method", cfg.AuthenticationMethod)
		return nil, cfg, fmt.Errorf("invalid value for authentication method, allowed values: 'application', 'oauth2'")
	}
}

// `getSubDomain` extracts the subdomain from the fully qualified domain name (FQDN)
// by removing the main domain part. If the main domain is not found in the FQDN,
// it returns the FQDN without the trailing dot.
func getSubDomain(domain, fqdn string) string {
	log.V(logf.DebugLevel).Info("Entering getSubDomain() function", "domain", domain, "fqdn", fqdn)

	// Ensure both domain and fqdn are in unfqdn format for comparison
	domain = util.UnFqdn(domain)
	fqdn = util.UnFqdn(fqdn)

	// Check if fqdn ends with the domain
	if strings.HasSuffix(fqdn, "."+domain) {
		// Remove the domain part and the dot before it
		subDomain := strings.TrimSuffix(fqdn, "."+domain)
		log.V(logf.DebugLevel).Info("Exiting getSubDomain() function", "subdomain", subDomain)
		return subDomain
	}

	// If the fqdn equals the domain exactly, return empty string
	if fqdn == domain {
		log.V(logf.DebugLevel).Info("Exiting getSubDomain() function", "subdomain == fqdn", fqdn)
		return ""
	}

	log.V(logf.DebugLevel).Info("Exiting getSubDomain() function", "subdomain", fqdn)
	return fqdn
}

// `addTXTRecord` adds a TXT record to the OVH DNS zone for the specified domain and subdomain.
func addTXTRecord(ovhClient *ovh.Client, domain, subDomain, target string) error {
	log.V(logf.DebugLevel).Info("Entering addTXTRecord() function", "domain", domain, "subdomain", subDomain, "target", target)

	err := validateZone(ovhClient, domain)
	if err != nil {
		log.V(logf.ErrorLevel).Error(err, "Failed to validate DNS zone", "domain", domain, "subdomain", subDomain)
		return err
	}

	_, err = createRecord(ovhClient, domain, "TXT", subDomain, target)
	if err != nil {
		log.V(logf.ErrorLevel).Error(err, "Failed to create TXT record", "domain", domain, "subdomain", subDomain)
		return err
	}
	err = refreshRecords(ovhClient, domain)
	if err != nil {
		log.V(logf.ErrorLevel).Error(err, "Failed to refresh DNS records", "domain", domain)
		return err
	}

	log.V(logf.DebugLevel).Info("Exiting addTXTRecord() function", "domain", domain, "subdomain", subDomain, "target", target)
	return nil
}

// `removeTXTRecord` removes a TXT record from the OVH DNS zone for the specified domain and subdomain.
func removeTXTRecord(ovhClient *ovh.Client, domain, subDomain, target string) error {
	log.V(logf.DebugLevel).Info("Entering removeTXTRecord() function", "domain", domain, "subdomain", subDomain, "target", target)

	ids, err := listRecords(ovhClient, domain, "TXT", subDomain)
	if err != nil {
		log.V(logf.ErrorLevel).Error(err, "Failed to list TXT records", "domain", domain, "subdomain", subDomain)
		return err
	}

	for _, id := range ids {
		record, err := getRecord(ovhClient, domain, id)
		if err != nil {
			log.V(logf.ErrorLevel).Error(err, "Failed to get TXT record", "domain", domain, "subdomain", subDomain, "recordID", id)
			return err
		}
		// Remove surrounded quotes as OVH seems to implicitly add them for a TXT record
		if strings.Trim(record.Target, "\"") != target {
			log.V(logf.WarnLevel).Info("Skipping deletion of TXT record as target does not match", "domain", domain, "subdomain", subDomain, "recordID", id, "recordTarget", record.Target, "expectedTarget", target)
			continue
		}
		err = deleteRecord(ovhClient, domain, id)
		if err != nil {
			log.V(logf.ErrorLevel).Error(err, "Failed to delete TXT record", "domain", domain, "subdomain", subDomain, "recordID", id)
			return err
		}
	}

	err = refreshRecords(ovhClient, domain)
	if err != nil {
		log.V(logf.ErrorLevel).Error(err, "Failed to refresh DNS records", "domain", domain)
		return err
	}

	log.V(logf.DebugLevel).Info("Exiting removeTXTRecord() function", "domain", domain, "subdomain", subDomain, "target", target)
	return nil
}

// A `ResolutionMethod` tells the webhook how to find the OVH DNS zone of a challenge.
type ResolutionMethod string

const (
	// `resolutionMethodDNSOnly` uses the zone that cert-manager resolved with DNS
	// queries. This is the historic behaviour of the webhook.
	resolutionMethodDNSOnly ResolutionMethod = "dnsOnly"
	// `resolutionMethodAPIOnly` uses the DNS zone list of the OVH API.
	resolutionMethodAPIOnly ResolutionMethod = "apiOnly"
	// `resolutionMethodAPIThenDNS` uses the OVH API, and falls back to the zone
	// that cert-manager resolved when the API gives no answer.
	resolutionMethodAPIThenDNS ResolutionMethod = "apiThenDns"
	// `defaultResolutionMethod` applies when an issuer sets no resolutionMethod.
	defaultResolutionMethod = resolutionMethodDNSOnly
)

// `parseResolutionMethod` turns the resolutionMethod value of an issuer into a
// ResolutionMethod. An empty value gives dnsOnly, so an issuer written before
// this option existed keeps behaving as before. Any other unknown value is an
// error, because a typo would silently change how the DNS zone is resolved.
func parseResolutionMethod(method string) (ResolutionMethod, error) {
	if method == "" {
		return defaultResolutionMethod, nil
	}

	switch ResolutionMethod(method) {
	case resolutionMethodDNSOnly, resolutionMethodAPIOnly, resolutionMethodAPIThenDNS:
		return ResolutionMethod(method), nil
	default:
		// The callers log this error, so it stays quiet here.
		return "", errors.New("invalid value for resolution method, allowed values: 'dnsOnly', 'apiOnly' and 'apiThenDns'")
	}
}

// `zoneLookupName` returns the name to look for in the DNS zone list of the OVH
// API. ResolvedFQDN already follows the CNAME records of the challenge, so it
// gives the zone the TXT record belongs to. DNSName is there as a fallback for
// a request without a resolved FQDN.
func zoneLookupName(ch *v1alpha1.ChallengeRequest) string {
	if ch.ResolvedFQDN != "" {
		return util.UnFqdn(ch.ResolvedFQDN)
	}
	return util.UnFqdn(ch.DNSName)
}

// `resolveZone` returns the OVH DNS zone that holds the TXT record of a challenge.
// The `resolutionMethod` of the issuer selects the source of the zone:
//   - dnsOnly: the zone resolved by cert-manager using DNS SOA query.
//   - apiOnly: the zone read only from the OVH API.
//   - apiThenDns: the zone read from the OVH API, or the zone resolved by
//     cert-manager when the API call fails.
//
// The zone of an unknown method is rejected here too, because ambient
// credentials skip the provider config validation.
func (s *ovhDNSProviderSolver) resolveZone(ovhClient *ovh.Client, cfg *ovhDNSProviderConfig, ch *v1alpha1.ChallengeRequest) (string, error) {
	log.V(logf.DebugLevel).Info("Entering resolveZone() function", "dnsName", ch.DNSName, "resolvedZone", ch.ResolvedZone, "resolutionMethod", cfg.ResolutionMethod)

	method, err := parseResolutionMethod(cfg.ResolutionMethod)
	if err != nil {
		return "", err
	}

	dnsZone := util.UnFqdn(ch.ResolvedZone)

	switch method {
	case resolutionMethodAPIOnly:
		zone, err := zoneFromAPI(ovhClient, zoneLookupName(ch))
		if err != nil {
			log.V(logf.ErrorLevel).Error(err, "Failed to resolve the DNS zone with the OVH API", "dnsName", ch.DNSName)
			return "", err
		}
		log.V(logf.DebugLevel).Info("Exiting resolveZone() function", "zone", zone, "resolutionMethod", method)
		return zone, nil

	case resolutionMethodAPIThenDNS:
		zone, err := zoneFromAPI(ovhClient, zoneLookupName(ch))
		if err == nil {
			log.V(logf.DebugLevel).Info("Exiting resolveZone() function", "zone", zone, "resolutionMethod", method)
			return zone, nil
		}
		if dnsZone == "" {
			// cert-manager gave no zone either, so there is nothing to fall back on.
			log.V(logf.ErrorLevel).Error(err, "Failed to resolve the DNS zone, and no DNS zone was resolved by cert-manager", "dnsName", ch.DNSName)
			return "", err
		}
		log.V(logf.WarnLevel).Info("Falling back to the DNS zone resolved by cert-manager", "dnsName", ch.DNSName, "zone", dnsZone, "error", err.Error())
		log.V(logf.DebugLevel).Info("Exiting resolveZone() function", "zone", dnsZone, "resolutionMethod", method)
		return dnsZone, nil

	default:
		// dnsOnly, the historic behaviour, and the method an unset option gives.
		log.V(logf.DebugLevel).Info("Exiting resolveZone() function", "zone", dnsZone, "resolutionMethod", resolutionMethodDNSOnly)
		return dnsZone, nil
	}
}

// `ovhAPIError` marks an error that comes from a failed OVH API call. The
// webhook waits before it returns this error to cert-manager, so an invalid
// credential or a rate limit does not turn into a storm of fast retries.
// Errors that come from the configuration, or from a zone list without a
// match, stay unwrapped, because a wait does not help those cases.
type ovhAPIError struct {
	err error
}

func (e ovhAPIError) Error() string {
	return e.err.Error()
}

func (e ovhAPIError) Unwrap() error {
	return e.err
}

// `newOVHAPIError` wraps a failed OVH API call in an ovhAPIError.
func newOVHAPIError(format string, args ...interface{}) error {
	return ovhAPIError{fmt.Errorf(format, args...)}
}

// `isOVHAPIError` reports whether err comes from a failed OVH API call, even
// when a caller wrapped it further.
func isOVHAPIError(err error) bool {
	var apiErr ovhAPIError
	return errors.As(err, &apiErr)
}

// `listZones` retrieves the DNS zones of the authenticated OVH account.
func listZones(ovhClient *ovh.Client) ([]string, error) {
	log.V(logf.DebugLevel).Info("Entering listZones() function")

	url := "/domain/zone"
	zones := []string{}
	err := ovhClient.Get(url, &zones)
	if err != nil {
		log.V(logf.ErrorLevel).Error(err, "Failed to list DNS zones", "url", url)
		return nil, newOVHAPIError("OVH API call failed: GET %s - %v", url, err)
	}

	log.V(logf.DebugLevel).Info("Exiting listZones() function", "zoneCount", len(zones))
	return zones, nil
}

// `zoneFromAPI` returns the DNS zone of the OVH account that contains name.
func zoneFromAPI(ovhClient *ovh.Client, name string) (string, error) {
	log.V(logf.DebugLevel).Info("Entering zoneFromAPI() function", "name", name)

	zones, err := listZones(ovhClient)
	if err != nil {
		return "", err
	}

	zone := longestZone(zones, name)
	if zone == "" {
		err := fmt.Errorf("no OVH DNS zone found for %q", name)
		log.V(logf.ErrorLevel).Error(err, "No OVH DNS zone found for name", "name", name, "zoneCount", len(zones))
		return "", err
	}

	log.V(logf.DebugLevel).Info("Exiting zoneFromAPI() function", "name", name, "zone", zone)
	return zone, nil
}

// `longestZone` returns the longest zone of the list that contains name. A zone
// contains name when both are equal, or when name ends with a dot followed by
// the zone. The longest match wins because it is the most specific zone, and
// the only one that holds the record of the challenge.
//
// A returned zone is always a suffix of name. An unexpected value in the API
// answer therefore cannot end up in the path of a later OVH API call.
// An empty name, an empty list, and a list with no match all give an empty result.
func longestZone(zones []string, name string) string {
	if name == "" {
		return "" // Nothing to match against, so no zone can be selected.
	}

	match := ""
	for _, zone := range zones {
		zone = util.UnFqdn(zone)
		// A zone shorter than the current match cannot be more specific.
		if zone == "" || len(zone) <= len(match) {
			continue
		}
		if name == zone || strings.HasSuffix(name, "."+zone) {
			match = zone
		}
	}

	return match
}

// `validateZone` checks if the DNS zone for the given domain is deployed in OVH.
func validateZone(ovhClient *ovh.Client, domain string) error {
	log.V(logf.DebugLevel).Info("Entering validateZone() function", "domain", domain)

	url := "/domain/zone/" + domain + "/status"
	zoneStatus := ovhZoneStatus{}

	err := ovhClient.Get(url, &zoneStatus)
	if err != nil {
		log.V(logf.ErrorLevel).Error(err, "Failed to get DNS zone status", "domain", domain)
		return fmt.Errorf("OVH API call failed: GET %s - %v", url, err)
	}
	if !zoneStatus.IsDeployed {
		log.V(logf.ErrorLevel).Error(nil, "DNS zone not deployed", "domain", domain)
		return fmt.Errorf("DNS zone not deployed for domain %s", domain)
	}

	log.V(logf.DebugLevel).Info("Exiting validateZone() function", "domain", domain)
	return nil
}

// `listRecords` retrieves the IDs of DNS records for the specified domain, field type, and subdomain.
func listRecords(ovhClient *ovh.Client, domain, fieldType, subDomain string) ([]int64, error) {
	log.V(logf.DebugLevel).Info("Entering listRecords() function", "domain", domain, "fieldType", fieldType, "subDomain", subDomain)

	url := "/domain/zone/" + domain + "/record?fieldType=" + fieldType + "&subDomain=" + subDomain
	ids := []int64{}
	err := ovhClient.Get(url, &ids)
	if err != nil {
		log.V(logf.ErrorLevel).Error(err, "Failed to list DNS records", "domain", domain, "fieldType", fieldType, "subDomain", subDomain, "url", url)
		return nil, fmt.Errorf("OVH API call failed: GET %s - %v", url, err)
	}

	log.V(logf.DebugLevel).Info("Exiting listRecords() function", "domain", domain, "fieldType", fieldType, "subDomain", subDomain, "ids", ids)
	return ids, nil
}

// `getRecord` retrieves the details of a DNS record for the specified domain and record ID.
func getRecord(ovhClient *ovh.Client, domain string, id int64) (*ovhZoneRecord, error) {
	log.V(logf.DebugLevel).Info("Entering getRecord() function", "domain", domain, "recordID", id)

	url := "/domain/zone/" + domain + "/record/" + strconv.FormatInt(id, 10)
	record := ovhZoneRecord{}
	err := ovhClient.Get(url, &record)
	if err != nil {
		log.V(logf.ErrorLevel).Error(err, "Failed to get DNS record", "domain", domain, "recordID", id, "url", url)
		return nil, fmt.Errorf("OVH API call failed: GET %s - %v", url, err)
	}

	log.V(logf.DebugLevel).Info("Exiting getRecord() function", "domain", domain, "recordID", id)
	return &record, nil
}

// `deleteRecord` deletes a DNS record for the specified domain and record ID.
func deleteRecord(ovhClient *ovh.Client, domain string, id int64) error {
	log.V(logf.DebugLevel).Info("Entering deleteRecord() function", "domain", domain, "recordID", id)

	url := "/domain/zone/" + domain + "/record/" + strconv.FormatInt(id, 10)
	err := ovhClient.Delete(url, nil)
	if err != nil {
		log.V(logf.ErrorLevel).Error(err, "Failed to delete DNS record", "domain", domain, "recordID", id, "url", url)
		return fmt.Errorf("OVH API call failed: DELETE %s - %v", url, err)
	}

	log.V(logf.DebugLevel).Info("Exiting deleteRecord() function", "domain", domain, "recordID", id)
	return nil
}

// `createRecord` creates a DNS record for the specified domain, field type, subdomain, and target.
func createRecord(ovhClient *ovh.Client, domain, fieldType, subDomain, target string) (*ovhZoneRecord, error) {
	log.V(logf.DebugLevel).Info("Entering createRecord() function", "domain", domain, "fieldType", fieldType, "subDomain", subDomain, "target", target)

	url := "/domain/zone/" + domain + "/record"
	params := ovhZoneRecord{
		FieldType: fieldType,
		SubDomain: subDomain,
		Target:    target,
		TTL:       60,
	}
	record := ovhZoneRecord{}
	err := ovhClient.Post(url, &params, &record)
	if err != nil {
		log.V(logf.ErrorLevel).Error(err, "Failed to create DNS record", "domain", domain, "subDomain", subDomain, "url", url)
		return nil, fmt.Errorf("OVH API call failed: POST %s - %v", url, err)
	}

	log.V(logf.DebugLevel).Info("Exiting createRecord() function", "domain", domain, "fieldType", fieldType, "subDomain", subDomain, "target", target)
	return &record, nil
}

// `refreshRecords` refreshes the DNS records for the specified domain.
func refreshRecords(ovhClient *ovh.Client, domain string) error {
	log.V(logf.DebugLevel).Info("Entering refreshRecords() function", "domain", domain)

	url := "/domain/zone/" + domain + "/refresh"
	err := ovhClient.Post(url, nil, nil)
	if err != nil {
		log.V(logf.ErrorLevel).Error(err, "Failed to refresh DNS records", "domain", domain, "url", url)
		return fmt.Errorf("OVH API call failed: POST %s - %v", url, err)
	}

	log.V(logf.DebugLevel).Info("Exiting refreshRecords() function", "domain", domain)
	return nil
}
