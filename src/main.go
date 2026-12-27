package main

import (
	"fmt"
	"os"
	"strconv"
	"time"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"k8s.io/klog/v2"

	"github.com/cert-manager/cert-manager/pkg/acme/webhook/apis/acme/v1alpha1"
	"github.com/cert-manager/cert-manager/pkg/acme/webhook/cmd"
	"github.com/cert-manager/cert-manager/pkg/issuer/acme/dns/util"
	logf "github.com/cert-manager/cert-manager/pkg/logs"
)

var (
	log       = logf.Log.WithName("webhook-ovh")
	GroupName = os.Getenv("GROUP_NAME")
)

const (
	// defaultResolverAPIErrorDelay applies when RESOLVER_API_ERROR_DELAY is
	// not set.
	defaultResolverAPIErrorDelay = 10 * time.Second
	// minResolverAPIErrorDelay is the smallest value that
	// RESOLVER_API_ERROR_DELAY accepts.
	minResolverAPIErrorDelay = 1 * time.Second
)

// ovhDNSProviderSolver implements the provider-specific logic needed to
// 'present' an ACME challenge TXT record for your own DNS provider.
// To do so, it must implement the `github.com/jetstack/cert-manager/pkg/acme/webhook.Solver`
// interface.
type ovhDNSProviderSolver struct {
	client kubernetes.Interface
	// resolverAPIErrorDelay is the time to wait before an OVH API error goes
	// back to cert-manager.
	resolverAPIErrorDelay time.Duration
}

// ovhDNSProviderConfig is a structure that is used to decode into when
// solving a DNS01 challenge.
// This information is provided by cert-manager, and may be a reference to
// additional configuration that's needed to solve the challenge for this
// particular certificate or issuer.
// This typically includes references to Secret resources containing DNS
// provider credentials, in cases where a 'multi-tenant' DNS solver is being
// created.
// If you do *not* require per-issuer or per-certificate configuration to be
// provided to your webhook, you can skip decoding altogether in favour of
// using CLI flags or similar to provide configuration.
// You should not include sensitive information here. If credentials need to
// be used by your provider here, you should reference a Kubernetes Secret
// resource and fetch these credentials using a Kubernetes clientset.
type ovhDNSProviderConfig struct {
	Endpoint                  string                   `json:"endpoint"`
	AuthenticationMethod      string                   `json:"authenticationMethod"`
	ResolutionMethod          string                   `json:"resolutionMethod"`
	ApplicationKeyRef         corev1.SecretKeySelector `json:"applicationKeyRef"`
	ApplicationSecretRef      corev1.SecretKeySelector `json:"applicationSecretRef"`
	ApplicationConsumerKeyRef corev1.SecretKeySelector `json:"applicationConsumerKeyRef"`
	Oauth2ClientIDRef         corev1.SecretKeySelector `json:"oauth2ClientIDRef"`
	Oauth2ClientSecretRef     corev1.SecretKeySelector `json:"oauth2ClientSecretRef"`
}

type ovhZoneStatus struct {
	IsDeployed bool `json:"isDeployed"`
}

type ovhZoneRecord struct {
	Id        int64  `json:"id,omitempty"`
	FieldType string `json:"fieldType"`
	SubDomain string `json:"subDomain"`
	Target    string `json:"target"`
	TTL       int    `json:"ttl,omitempty"`
}

func main() {

	if GroupName == "" {
		klog.Fatal("'GROUP_NAME' environment variable must be specified")
	}

	resolverAPIErrorDelay, err := parseResolverAPIErrorDelay(os.Getenv("RESOLVER_API_ERROR_DELAY"))
	if err != nil {
		klog.Fatalf("'RESOLVER_API_ERROR_DELAY' environment variable is invalid: %v", err)
	}

	// This will register our ovh DNS provider with the webhook serving
	// library, making it available as an API under the provided GroupName.
	// You can register multiple DNS provider implementations with a single
	// webhook, where the Name() method will be used to disambiguate between
	// the different implementations.
	cmd.RunWebhookServer(GroupName,
		&ovhDNSProviderSolver{resolverAPIErrorDelay: resolverAPIErrorDelay},
	)
}

// parseResolverAPIErrorDelay converts the value of RESOLVER_API_ERROR_DELAY to
// a duration. An empty value returns the default delay. A number without a unit
// is then expressed in seconds. Other values use the Go duration format, for
// example "1m30s". The delay must be at least 1 second.
func parseResolverAPIErrorDelay(value string) (time.Duration, error) {
	if value == "" {
		return defaultResolverAPIErrorDelay, nil
	}

	duration := value
	if _, err := strconv.ParseFloat(value, 64); err == nil {
		duration += "s"
	}

	delay, err := time.ParseDuration(duration)
	if err != nil {
		return 0, fmt.Errorf("invalid delay %q, use a number of seconds or a duration such as '10s', '1m30s' or '1h5m'", value)
	}
	if delay < minResolverAPIErrorDelay {
		return 0, fmt.Errorf("delay %q is less than the minimum of %s", value, minResolverAPIErrorDelay)
	}

	return delay, nil
}

// waitAfterResolverAPIError pauses before the webhook returns an OVH API error
// to cert-manager. Invalid OVH credentials make each request fail at once. The
// pause slows down the retries from cert-manager.
func (s *ovhDNSProviderSolver) waitAfterResolverAPIError(domain string, subDomain string) {
	log.V(logf.InfoLevel).Info("OVH API call failed, waiting before returning the error", "domain", domain, "subDomain", subDomain, "delay", s.resolverAPIErrorDelay.String())
	time.Sleep(s.resolverAPIErrorDelay)
}

// resolveFailureNames returns the domain and subdomain to log when
// `resolveZone` fails. cert-manager can resolve an empty zone when the DNS
// server hides it. In that case the name the webhook looked for in the OVH
// API zone list takes the place of the domain.
func resolveFailureNames(ch *v1alpha1.ChallengeRequest) (string, string) {
	domain := util.UnFqdn(ch.ResolvedZone)
	if domain == "" {
		domain = zoneLookupName(ch)
	}
	return domain, getSubDomain(domain, ch.ResolvedFQDN)
}

// Name is used as the name for this DNS solver when referencing it on the ACME
// Issuer resource.
// This should be unique **within the group name**, i.e. you can have two
// solvers configured with the same Name() **so long as they do not co-exist
// within a single webhook deployment**.
// For example, `cloudflare` may be used as the name of a solver.
func (s *ovhDNSProviderSolver) Name() string {
	return "ovh"
}

// Present is responsible for actually presenting the DNS record with the
// DNS provider.
// This method should tolerate being called multiple times with the same value.
// cert-manager itself will later perform a self check to ensure that the
// solver has correctly configured the DNS provider.
func (s *ovhDNSProviderSolver) Present(ch *v1alpha1.ChallengeRequest) error {
	log.V(logf.DebugLevel).Info("Entering Present() function")
	ovhClient, cfg, err := s.ovhClient(ch)
	if err != nil {
		log.V(logf.ErrorLevel).Error(err, "Failed to create OVH client")
		return err
	}

	domain, err := s.resolveZone(ovhClient, &cfg, ch)
	if err != nil {
		log.V(logf.ErrorLevel).Error(err, "Failed to resolve the DNS zone of the challenge", "dnsName", ch.DNSName, "resolvedZone", ch.ResolvedZone, "resolutionMethod", cfg.ResolutionMethod)
		// A failed OVH API call can be a rate limit or an invalid credential.
		// Pause before cert-manager retries to prevent error log storm.
		// A rejected configuration or a missing zone match is not an API failure,
		// so those errors go back to cert-manager without delay.
		if isOVHAPIError(err) {
			failDomain, failSubDomain := resolveFailureNames(ch)
			s.waitAfterResolverAPIError(failDomain, failSubDomain)
		}
		return err
	}

	subDomain := getSubDomain(domain, ch.ResolvedFQDN)
	target := ch.Key

	log.V(logf.DebugLevel).Info("Prepared present parameters", "domain", domain, "subDomain", subDomain, "target", target)

	err = addTXTRecord(ovhClient, domain, subDomain, target)
	if err != nil {
		s.waitAfterResolverAPIError(domain, subDomain)
	}

	log.V(logf.DebugLevel).Info("Exiting Present() function")
	return err
}

// CleanUp should delete the relevant TXT record from the DNS provider console.
// If multiple TXT records exist with the same record name (e.g.
// _acme-challenge.example.com) then **only** the record with the same `key`
// value provided on the ChallengeRequest should be cleaned up.
// This is in order to facilitate multiple DNS validations for the same domain
// concurrently.
func (s *ovhDNSProviderSolver) CleanUp(ch *v1alpha1.ChallengeRequest) error {
	log.V(logf.DebugLevel).Info("Entering CleanUp() function")

	ovhClient, cfg, err := s.ovhClient(ch)
	if err != nil {
		log.V(logf.ErrorLevel).Error(err, "Failed to create OVH client")
		return err
	}

	domain, err := s.resolveZone(ovhClient, &cfg, ch)
	if err != nil {
		log.V(logf.ErrorLevel).Error(err, "Failed to resolve the DNS zone of the challenge", "dnsName", ch.DNSName, "resolvedZone", ch.ResolvedZone, "resolutionMethod", cfg.ResolutionMethod)
		// A failed OVH API call can be a rate limit or an invalid credential.
		// Pause before cert-manager retries to prevent error log storm.
		// A rejected configuration or a missing zone match is not an API failure,
		// so those errors go back to cert-manager without delay.
		if isOVHAPIError(err) {
			failDomain, failSubDomain := resolveFailureNames(ch)
			s.waitAfterResolverAPIError(failDomain, failSubDomain)
		}
		return err
	}

	subDomain := getSubDomain(domain, ch.ResolvedFQDN)
	target := ch.Key

	log.V(logf.DebugLevel).Info("Prepared cleanup parameters", "domain", domain, "subDomain", subDomain, "target", target)

	err = removeTXTRecord(ovhClient, domain, subDomain, target)
	if err != nil {
		s.waitAfterResolverAPIError(domain, subDomain)
	}
	log.V(logf.DebugLevel).Info("Exiting CleanUp() function")
	return err
}

// Initialize will be called when the webhook first starts.
// This method can be used to instantiate the webhook, i.e. initialising
// connections or warming up caches.
// Typically, the kubeClientConfig parameter is used to build a Kubernetes
// client that can be used to fetch resources from the Kubernetes API, e.g.
// Secret resources containing credentials used to authenticate with DNS
// provider accounts.
// The stopCh can be used to handle early termination of the webhook, in cases
// where a SIGTERM or similar signal is sent to the webhook process.
func (s *ovhDNSProviderSolver) Initialize(kubeClientConfig *rest.Config, stopCh <-chan struct{}) error {
	log.V(logf.DebugLevel).Info("Entering Initialize() function")

	client, err := kubernetes.NewForConfig(kubeClientConfig)
	if err != nil {
		log.V(logf.ErrorLevel).Error(err, "Failed to create Kubernetes clientset")
		return err
	}

	s.client = client
	log.V(logf.DebugLevel).Info("Exiting Initialize() function")
	return nil
}
