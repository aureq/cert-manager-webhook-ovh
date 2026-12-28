# Changelog

## 0.9.21

⭐ If you are using this project, please consider supporting it by starring the repository. It helps me a lot to keep maintaining and improving this project. Thank you!

### Breaking changes

⚠️ The webhook now waits 10 seconds by default before it returns an OVH API error back to cert-manager. This prevents request storms, log floods and high CPU usage when the OVH API is failing or credentials are invalid. Use the `resolverApiErrorDelay` chart value to change this delay. The delay minimum is `1s`.

### Important notes

ℹ️ when using `apiOnly` or `apiThenDns` for the `resolutionMethod` option, the issuer credentials must be able to list the DNS zones of your OVH account. Add the `GET /domain/zone` rule to application credentials, or the `urn:v1:eu:resource:dnsZone:*` resource to the OAuth2 IAM policy. Without it, the OVH API will return HTTP 403.

When `resolutionMethod` is unset, it defaults to `dnsOnly` which is the default method for finding the OVH DNS zone.

See [DNS zone resolution](https://aureq.github.io/cert-manager-webhook-ovh/#dns-zone-resolution).

### Major features

- 🎉 Add the `resolutionMethod` issuer option to select how the webhook finds the OVH DNS zone of a challenge. `dnsOnly` is the default method and is the current behavior. Use `apiOnly` or `apiThenDns` to issue certificates when your DNS resolver hides the `SOA` record for the zone or returns a wrong one ([doc](https://aureq.github.io/cert-manager-webhook-ovh/#dns-zone-resolution)):
  - `dnsOnly` (default): use the zone that cert-manager resolved with the `SOA` record, as in previous releases
  - `apiOnly`: use the longest zone of your OVH account that matches the challenge name, and fail when no zone matches
  - `apiThenDns`: try the OVH API first, then fall back to the zone that cert-manager resolved

### Noteworthy changes

- 🌿 Add the `issuers[].resolutionMethod` chart value (default `dnsOnly`), and render `dnsOnly` in the issuer config when the value is empty or unset
- 🌿 Apply the `resolverApiErrorDelay` wait only when the zone resolution fails on an OVH API call, and return an invalid `resolutionMethod` or a zone list without a match to cert-manager at once
- 🌿 Wait before `Present()` and `CleanUp()` return an OVH API error, to slow down cert-manager retries and prevent request storms, log floods and high CPU usage (for example with invalid OVH credentials)
- 🌿 Add the `RESOLVER_API_ERROR_DELAY` environment variable to set this delay as a number of seconds or a Go duration such as `1m30s` (default `10s`, minimum `1s`)
- 🌿 Add the `resolverApiErrorDelay` chart value (default `10s`) and pass it to the webhook as `RESOLVER_API_ERROR_DELAY`
- 🌿 Validate `resolverApiErrorDelay` in `values.schema.json` and `validator.yaml`, and reject decimal numbers, invalid Go durations and values less than `1s`
- 🌱 Add Go unit tests for the parsing and validation of `resolutionMethod`, the zone selection, and `Present()` and `CleanUp()` with each method against a fake OVH API that serves any zone
- 🌱 Add Helm unit tests for the rendering of `resolutionMethod`, including the `dnsOnly` default when the value is empty or unset
- 🌱 Add Go unit tests for the `RESOLVER_API_ERROR_DELAY` parser and for the delay in `Present()` and `CleanUp()` against a fake OVH API
- 🌱 Add Helm unit tests for the rendering and validation of `resolverApiErrorDelay`
- 📝 Document `resolverApiErrorDelay` in the chart `README.md`
- 📝 Add a permissions validation section to the chart `README.md`, with the `ovhcloud` CLI configuration for application and OAuth2 credentials, and the commands to list the DNS zones and read the records of a zone
- 📝 Document DNS zone resolution in the chart `README.md`, with the `GET /domain/zone` permission and the IAM resource that `apiOnly` and `apiThenDns` need
- 📝 Suggest `apiOnly` or `apiThenDns` in the split DNS section of the chart `README.md` when a DNS resolver hides the `SOA` record
- 📝 Add DNS zone resolution to the feature list in the project `README.md`
- 📝 Update the link to the OVH service account guide and the name of the IAM API version (`v2 (Revision 2025-01)`) in the chart `README.md`
- 📝 Add backticks around function names in the Go doc comments of `src/ovh.go`, and add doc comments to `removeTXTRecord()`, `deleteRecord()`, `createRecord()` and `refreshRecords()`
- ⚙️ Add the release tag and its immutability status to the comment of each pinned action in all workflows
- ⚙️ Run the `prepare` target first in `make tests`, so the chart `values.schema.json` and `README.md` are regenerated before the tests and lint run
- ⚙️ Pin the `azure/setup-helm`, `docker/*`, `actions/upload-artifact` and `actions/download-artifact` actions in the release workflow to full commit SHAs

### Fixes

- 🐛 Correct the `docker/metadata-action` version comment in the release workflow from `v6.5.0` to `v6.2.0`, the tag of the pinned commit
- 🐛 Fix the IAM policy example in the chart `README.md`, so each `urn` has its own object in `resources` and the code block uses `jsonc` so comments are rendered correctly
- 🐛 Add the missing `dnsZone:apiovh:get` action to the IAM policy example in the chart `README.md`

### Dependencies

- ⏩ upgrade github.com/cert-manager/cert-manager to v1.22.0
- ⏩ upgrade k8s.io/api to v0.37.4
- ⏩ upgrade k8s.io/apiextensions-apiserver to v0.37.4
- ⏩ upgrade k8s.io/apimachinery to v0.37.4
- ⏩ upgrade k8s.io/client-go to v0.37.4
- ⏩ upgrade Go build image to golang 1.27-alpine3.25 in Dockerfile
- ⏩ upgrade Alpine base image to 3.25
- ⏩ upgrade azure/setup-helm to v5.1.0 in the release workflow
- ⏩ upgrade step-security/harden-runner to v2.23.0 in the release and tests workflows
- ⏩ upgrade actions/checkout to v7.0.1 in the release and tests workflows

## 0.9.21-alpha.1

⭐ If you are using this project, please consider supporting it by starring the repository. It helps me a lot to keep maintaining and improving this project. Thank you!

### Important notes

ℹ️ when using `apiOnly` or `apiThenDns` for the `resolutionMethod` option, the issuer credentials must be able to list the DNS zones of your OVH account. Add the `GET /domain/zone` rule to application credentials, or the `urn:v1:eu:resource:dnsZone:*` resource to the OAuth2 IAM policy. Without it, the OVH API will return HTTP 403.

When `resolutionMethod` is unset, it defaults to `dnsOnly` which is the default method for finding the OVH DNS zone.

See [DNS zone resolution](https://aureq.github.io/cert-manager-webhook-ovh/#dns-zone-resolution).

### Major features

- 🎉 Add the `resolutionMethod` issuer option to select how the webhook finds the OVH DNS zone of a challenge. `dnsOnly` is the default method and is the current behavior. Use `apiOnly` or `apiThenDns` to issue certificates when your DNS resolver hides the `SOA` record for the zone or returns a wrong one ([doc](https://aureq.github.io/cert-manager-webhook-ovh/#dns-zone-resolution)):
  - `dnsOnly` (default): use the zone that cert-manager resolved with the `SOA` record, as in previous releases
  - `apiOnly`: use the longest zone of your OVH account that matches the challenge name, and fail when no zone matches
  - `apiThenDns`: try the OVH API first, then fall back to the zone that cert-manager resolved

### Noteworthy changes

- 🌿 Add the `issuers[].resolutionMethod` chart value (default `dnsOnly`), and render `dnsOnly` in the issuer config when the value is empty or unset
- 🌿 Apply the `resolverApiErrorDelay` wait only when the zone resolution fails on an OVH API call, and return an invalid `resolutionMethod` or a zone list without a match to cert-manager at once
- 🌱 Add Go unit tests for the parsing and validation of `resolutionMethod`, the zone selection, and `Present()` and `CleanUp()` with each method against a fake OVH API that serves any zone
- 🌱 Add Helm unit tests for the rendering of `resolutionMethod`, including the `dnsOnly` default when the value is empty or unset
- 📝 Document DNS zone resolution in the chart `README.md`, with the `GET /domain/zone` permission and the IAM resource that `apiOnly` and `apiThenDns` need
- 📝 Suggest `apiOnly` or `apiThenDns` in the split DNS section of the chart `README.md` when a DNS resolver hides the `SOA` record
- 📝 Add DNS zone resolution to the feature list in the project `README.md`
- 📝 Update the link to the OVH service account guide and the name of the IAM API version (`v2 (Revision 2025-01)`) in the chart `README.md`
- 📝 Add backticks around function names in the Go doc comments of `src/ovh.go`, and add doc comments to `removeTXTRecord()`, `deleteRecord()`, `createRecord()` and `refreshRecords()`
- ⚙️ Add the release tag and its immutability status to the comment of each pinned action in all workflows

### Fixes

- 🐛 Correct the `docker/metadata-action` version comment in the release workflow from `v6.5.0` to `v6.2.0`, the tag of the pinned commit
- 🐛 Fix the IAM policy example in the chart `README.md`, so each `urn` has its own object in `resources` and the code block uses `jsonc` so comments are rendered correctly

### Dependencies

- ⏩ upgrade step-security/harden-runner to v2.23.0 in the release and tests workflows
- ⏩ upgrade actions/checkout to v7.0.1 in the release and tests workflows

## 0.9.21-alpha.0

⭐ If you are using this project, please consider supporting it by starring the repository. It helps me a lot to keep maintaining and improving this project. Thank you!

### Breaking changes and important notes

⚠️ The webhook now waits 10 seconds by default before it returns an OVH API error back to cert-manager. This prevents request storms, log floods and high CPU usage when the OVH API is failing or credentials are invalid. Use the `resolverApiErrorDelay` chart value to change this delay. The delay minimum is `1s`.

### Noteworthy changes

- 🌿 Wait before `Present()` and `CleanUp()` return an OVH API error, to slow down cert-manager retries and prevent request storms, log floods and high CPU usage (for example with invalid OVH credentials)
- 🌿 Add the `RESOLVER_API_ERROR_DELAY` environment variable to set this delay as a number of seconds or a Go duration such as `1m30s` (default `10s`, minimum `1s`)
- 🌿 Add the `resolverApiErrorDelay` chart value (default `10s`) and pass it to the webhook as `RESOLVER_API_ERROR_DELAY`
- 🌿 Validate `resolverApiErrorDelay` in `values.schema.json` and `validator.yaml`, and reject decimal numbers, invalid Go durations and values less than `1s`
- 🌱 Add Go unit tests for the `RESOLVER_API_ERROR_DELAY` parser and for the delay in `Present()` and `CleanUp()` against a fake OVH API
- 🌱 Add Helm unit tests for the rendering and validation of `resolverApiErrorDelay`
- 📝 Document `resolverApiErrorDelay` in the chart `README.md`
- ⚙️ Run the `prepare` target first in `make tests`, so the chart `values.schema.json` and `README.md` are regenerated before the tests and lint run
- ⚙️ Pin the `azure/setup-helm`, `docker/*`, `actions/upload-artifact` and `actions/download-artifact` actions in the release workflow to full commit SHAs

### Dependencies

- ⏩ upgrade azure/setup-helm to v5.1.0 in the release workflow

## 0.9.20

### Noteworthy changes

- 🌿 Re-enable the log calls that were commented out in 0.9.19
- 🌱 Log function enter/exit messages at debug level instead of trace level
- 🌱 Move the Go sources into a `src/` directory
- 🌱 Improve running pod under restricted pod security standards. [#75](https://github.com/aureq/cert-manager-webhook-ovh/pull/95) by [@perobertson](https://github.com/perobertson).
- ⚙️ Pre-build Go dependencies in a separate `Dockerfile` layer from `assets/example.go`, so changes under `src/` don't recompile every dependency
- ⚙️ Point the `Dockerfile` build and the `local-build` Makefile target at `./src/`

### Fixes

- 🐛 Fix the default image repository fallback in the `cert-manager-webhook-ovh.image` helper
- 🐛 Require `name` and `value` in each `pod.securityContext.pod.sysctls` item in `values.schema.json`, to match the schema annotations in `values.yaml`

### Dependencies

- ⏩ upgrade the `go` directive in `go.mod` to Go 1.27.4
- ⏩ upgrade github.com/cert-manager/cert-manager to v1.21.3
- ⏩ upgrade github.com/ovh/go-ovh to v1.10.0
- ⏩ upgrade k8s.io/api to v0.37.2
- ⏩ upgrade k8s.io/apimachinery to v0.37.2
- ⏩ upgrade k8s.io/client-go to v0.37.2
- ⏩ upgrade indirect dependency k8s.io/streaming to v0.37.2
- ⏩ upgrade indirect dependencies go.opentelemetry.io/otel, go.opentelemetry.io/otel/metric, go.opentelemetry.io/otel/sdk and go.opentelemetry.io/otel/trace to v1.47.0, and add go.opentelemetry.io/otel/log v1.47.0
- ⏩ upgrade indirect dependencies golang.org/x/crypto to v0.59.0, golang.org/x/net to v0.63.0, golang.org/x/sync to v0.25.0, golang.org/x/sys to v0.50.0, golang.org/x/term to v0.48.0 and golang.org/x/text to v0.44.0
- ⏩ prune stale `go.sum` checksums for superseded `golang.org/x/*` module versions

## 0.9.19

### Noteworthy changes

- 🌿 Break down code into separate files so it's easier to manage
- 🌿 Give every log call an explicit verbosity level so it works with `loggingVerbosity`
- 🌿 Add trace enter/exit logs to each function
- 🌱 The ambient-credentials notice, which skips config validation, is now logged as a warning
- 🌱 Move the OVH client builders and DNS zone/record helpers to `ovh.go`
- 🌱 Move the Kubernetes secret lookup plus config decoding to `k8s.go`
- 🔥 Comment out every logging as it appears to be broken upstream
- 📝 Point the `pod.loggingVerbosity` docs at the cert-manager `pkg/logs` verbosity constants, alongside the upstream Kubernetes logging conventions link
- 📝 Regenerate the chart `README.md` and `values.schema.json` so the `pod.loggingVerbosity` description includes the cert-manager `pkg/logs` constants link
- ⚙️ Optimize `Dockerfile` for local development

### Fixes

- 🐛 fix spelling of "authentication" in error message for invalid authentication method
- 🐛 Quote both allowed values (`application`, `oauth2`) in the invalid authentication method error returned by `ovhClient`

## 0.9.18

### Noteworthy changes

- ⚙️ Use `$(REGISTRY_URL)/cert-manager-webhook-ovh` as the Makefile image name when `REGISTRY_URL`, `REGISTRY_USER` and `REGISTRY_PASSWORD` are all set, so images can be built and pushed to a private registry

### Dependencies

- ⏩ upgrade k8s.io/api to v0.37.1
- ⏩ upgrade k8s.io/apiextensions-apiserver to v0.37.1
- ⏩ upgrade k8s.io/apimachinery to v0.37.1
- ⏩ upgrade k8s.io/client-go to v0.37.1
- ⏩ upgrade golang.org/x/net to v0.61.0 to address [CVE-2026-78659](https://nvd.nist.gov/vuln/detail/CVE-2026-78659), [CVE-2026-78660](https://nvd.nist.gov/vuln/detail/CVE-2026-78660), [CVE-2026-78669](https://nvd.nist.gov/vuln/detail/CVE-2026-78669), [CVE-2026-78663](https://nvd.nist.gov/vuln/detail/CVE-2026-78663) and [CVE-2026-97032](https://nvd.nist.gov/vuln/detail/CVE-2026-97032)
- ⏩ refresh indirect Go module dependencies

## 0.9.17

### Noteworthy changes

- 🌿 Validate labels produced by the `cert-manager-webhook-ovh.labels` template against the Kubernetes label value syntax, failing the rendering with a descriptive error
- 🌿 Validate user-supplied `pod.podLabels` against the Kubernetes label value syntax (63 character limit, alphanumeric start and end, allowed characters), failing the rendering with a descriptive error
- 🌱 Add unit tests for `image.tag` handling and generated chart labels in `deployment.yaml`
- 🌱 Add unit tests covering `pod.podLabels` validation in `validator.yaml`
- 🌱 Add a sample `pod.podLabels` entry to the `values-full.yaml` test fixture
- 🌱 Bump chart `appVersion` and `version` to 0.9.17
- 📝 Add `CONTRIBUTING.md` with contributor guidelines and a reference to the Code of Conduct generative AI policy
- 📝 Rewrite the Code of Conduct generative AI section to prohibit AI-authored contributions
- 📝 Update README version badges to 0.9.17
- ⚙️ Bump envtest Kubernetes version to 1.37.0 in the Makefile

### Fixes

- 🐛 Derive the `app.kubernetes.io/version` label from `.Chart.AppVersion` only, so a custom `image.tag` can no longer render an invalid label value

### Dependencies

- ⏩ upgrade Go to 1.27.1
- ⏩ upgrade build image to Go 1.27.1
- ⏩ upgrade k8s.io/api to v0.37.0
- ⏩ upgrade k8s.io/apiextensions-apiserver to v0.37.0
- ⏩ upgrade k8s.io/apimachinery to v0.37.0
- ⏩ upgrade k8s.io/client-go to v0.37.0
- ⏩ upgrade github.com/cert-manager/cert-manager to v1.21.2
- ⏩ add a `replace` directive redirecting `github.com/google/cel-go` to `github.com/cel-expr/cel-go` at v0.31.0
- ⏩ refresh indirect Go module dependencies

## 0.9.16

### Noteworthy changes

- 🌱 Bump chart `appVersion` and `version` to 0.9.16
- 📝 Update README version badges to 0.9.16

### Dependencies

- ⏩ refresh indirect Go module dependencies

## 0.9.15

### Noteworthy changes

- 🌱 Bump chart `appVersion` and `version` to 0.9.15
- 📝 Update README version badges to 0.9.15

### Dependencies

- ⏩ upgrade google.golang.org/grpc to v1.83.0 to address [GHSA-hrxh-6v49-42gf](https://github.com/grpc/grpc-go/security/advisories/GHSA-hrxh-6v49-42gf)
- ⏩ upgrade k8s.io/api to v0.36.3
- ⏩ upgrade k8s.io/apiextensions-apiserver to v0.36.3
- ⏩ upgrade k8s.io/apimachinery to v0.36.3
- ⏩ upgrade k8s.io/client-go to v0.36.3
- ⏩ upgrade github.com/cert-manager/cert-manager to v1.21.1
- ⏩ refresh indirect Go module dependencies

## 0.9.14

### Noteworthy changes

- 🌱 Bump chart `appVersion` and `version` to 0.9.14
- 📝 Update README version badges to 0.9.14
- ⚙️ add `go-updates` Makefile target to upgrade Go module dependencies (including `k8s.io/client-go` and `k8s.io/apiextensions-apiserver`) and run `go mod tidy`

### Dependencies

- ⏩ upgrade k8s.io/api to v0.36.2
- ⏩ upgrade k8s.io/apiextensions-apiserver to v0.36.2
- ⏩ upgrade k8s.io/apimachinery to v0.36.2
- ⏩ upgrade k8s.io/client-go to v0.36.2
- ⏩ upgrade github.com/cert-manager/cert-manager to v1.21.0
- ⏩ upgrade Go to 1.26.5
- ⏩ refresh indirect Go module dependencies

## 0.9.13

### Dependencies

- ⏩ upgrade `azure/setup-helm` action to v5.0.0 in chart release job and drop explicit Helm version pin

## 0.9.12

This is a maintenance release to address 30 security issues in the underlying container image. No functional changes have been made in this release.

### Dependency

- ⏩ upgrade Go to 1.26.4
- ⏩ upgrade Go build image to golang 1.26-alpine3.24 in Dockerfile
- ⏩ upgrade Alpine base image to 3.24

## 0.9.11

### Noteworthy changes

- 🌿 Add new `preferredChain` field to ACME issuer configuration. See [documentation](https://cert-manager.io/docs/configuration/acme/#alternative-certificate-chains).
- 📝 Expand `preferredChain` documentation in `values.yaml` to reference both the cert-manager `alternative-certificate-chains` configuration guide and the ACME issuer API reference.
- 📝 Document support for alternative certificate chains in `README.md` features list.

### Dependency

- ⏩ upgrade golang.org/x/net to v0.55.0 to address CVE-2026-42506, CVE-2026-39821, CVE-2026-42502, CVE-2026-25680, CVE-2026-25681 and CVE-2026-27136
- ⏩ upgrade golang.org/x/crypto to v0.52.0 to address CVE-2026-46598, CVE-2026-46597, CVE-2026-39828, CVE-2026-39835, CVE-2026-39833, CVE-2026-39832, CVE-2026-39827, CVE-2026-39830, CVE-2026-39829, CVE-2026-39831, CVE-2026-39834, CVE-2026-42508 and CVE-2026-46595
- ⏩ rebuild app to address security issues in intermediate dependencies. Fixes CVE-2026-42504, CVE-2026-27145 and CVE-2026-42507
- ⏩ upgrade step-security/harden-runner to v2.19.4 in release and tests workflows
- ⏩ upgrade actions/checkout to v6.0.3 in release and tests workflows and pin to SHA

## 0.9.10

### Noteworthy changes

- 🌱 Bump chart appVersion and version to 0.9.10
- 📝 Update README version badges to 0.9.10
- 📝 Add generative AI usage guidelines to Code of Conduct
- 📝 Add Contributor Covenant 3.0 Code of Conduct
- ⚙️ Bump envtest Kubernetes version to 1.36.0
- ⚙️ Add Helm Chart lint step to CI workflows
- ⚙️ Add pull request template
- ⚙️ Add Helm lint target and include it in tests

### Dependencies

- ⏩ upgrade k8s.io/api to v0.36.1
- ⏩ upgrade k8s.io/apiextensions-apiserver to v0.36.1
- ⏩ upgrade k8s.io/apimachinery to v0.36.1
- ⏩ upgrade k8s.io/client-go to v0.36.1

## 0.9.9

### Noteworthy changes

- 🌿 Add comprehensive unit tests for `Name`, `loadConfig`, `getSubDomain`, `validate` edge cases, `secret` retrieval, and config JSON field names
- 🌿 Add fake-clientset based test helpers (`jsonRaw`, `makeSecret`, `solverWithSecrets`) to support secret retrieval tests
- 🌱 Remove redundant `required: false` annotations from `@schema` blocks across `values.yaml`
- 🌱 Use single-quoted strings in `@schema` default annotations and actual default values across `values.yaml` for YAML quoting consistency
- 🌱 Allow `null` values in `@schema` enum annotations for `profile`, `cnameStrategy`, `imagePullPolicy`, and `loggingVerbosity` fields in `values.yaml`
- 🌱 Allow `null` values in `@schema` type annotations for OVH authentication, image tag, priority class, and name override fields in `values.yaml`
- 🌱 Remove redundant `type: string` from `loggingFormat` `@schema` block in `values.yaml`
- 🌱 Use single-quoted strings in `@schema` enum annotations across `values.yaml` for YAML quoting consistency
- 🌱 Regenerate `values.schema.json` to reflect `@schema` annotation changes from `values.yaml`
- 🌱 Switch `ovhDNSProviderSolver.client` field to `kubernetes.Interface` to enable injecting a fake clientset in tests
- 🌱 Add `@schema.root` title and description annotations to `values.yaml` for JSON schema metadata
- 🌱 Remove file header preamble from `groupName` description in `values.schema.json`
- 🌱 Bump chart appVersion and version to 0.9.9
- 🔥 Remove commented-out `go-test` job stub from CI tests workflow
- 📝 Update README to use single-quoted strings in `pod.loggingFormat` description
- 📝 Add file header comments with repository and chart information to `values.yaml`
- 📝 Update README version badges to 0.9.9
- ⚙️ Use `$(GO)` variable instead of hardcoded `go` command throughout Makefile for consistency
- ⚙️ Enable Go unit tests in CI tests workflow alongside Helm chart unit tests
- ⚙️ Align CI tests workflow with renamed Makefile targets (`install-go-tests`, `go-tests`, `install-helm-unittests`, `helm-unittests`)
- ⚙️ Rename Makefile targets for consistency (`go-test` to `go-tests`, `setup-envtest` to `install-go-tests`, `helm-unittest` to `helm-unittests`, `install-helm-unittest` to `install-helm-unittests`) and sort `.PHONY` declaration alphabetically
- ⚙️ Align release workflow with renamed Makefile targets and separate Go and Helm test steps
- ⚙️ Add `GOPATH` variable and use fully qualified paths for `helm-docs` and `helm-schema` binaries in Makefile
- ⚙️ Update `helm-schema` flags: replace `--keep-full-comment` with `--no-dependencies` and normalize flag syntax
- ⚙️ Add `helm-schema` as a dependency of `helm-unittests` Makefile target to ensure schema is up-to-date before running tests

### Fixes

- 🐛 Add missing `type: object` annotation to `ovhAuthenticationRef` schema block

### Dependency

- ⏩ upgrade go to 1.26.2
- ⏩ upgrade Go build image to golang 1.26 in Dockerfile
- ⏩ upgrade github.com/cert-manager/cert-manager to v1.20.2
- ⏩ upgrade k8s.io/api to v0.35.4
- ⏩ upgrade k8s.io/apiextensions-apiserver to v0.35.4
- ⏩ upgrade k8s.io/apimachinery to v0.35.4
- ⏩ upgrade k8s.io/client-go to v0.35.4
- ⏩ upgrade `azure/setup-helm` action to v5.0.0 in release and tests workflows

## 0.9.8

### Noteworthy changes

- 🌱 Default `profile` and `cnameStrategy` to empty string instead of explicit values.
- 🌱 Allow empty string in `pullPolicy`, `loggingFormat`, and `loggingVerbosity` enums.
- 🌱 Add issuer test case for no-profile scenario
- 🐛 fix test numbering.

## 0.9.7

### Dependency

- ⏩ upgrade go.opentelemetry.io/otel to v1.43.0 to address [CVE-2026-24051](https://nvd.nist.gov/vuln/detail/CVE-2026-24051)

## 0.9.6

### Noteworthy changes

- 🎉 Add configurable logging format with JSON support `pod.loggingFormat`
- 🌿 Add `pod.loggingVerbosity` option to control webhook log verbosity
- 🌿 Replace `charmbracelet/log` with cert-manager's built-in logging
- 🌿 Add 7 new helm unit tests to validate logging options
- ⚙️ Add 'local-build' Makefile target for native binary compilation
- 🌱 Bump chart appVersion and version to 0.9.6

### Dependency

- ⏩ upgrade github.com/cert-manager/cert-manager to v1.20.1
- 🔥 drop `charmbracelet/log` dependency

## 0.9.6-alpha.1

### Noteworthy changes

- 🌱 Improve loggingFormat and loggingVerbosity test coverage
- 🌱 Switch `pod.loggingVerbosity` to `enum` type
- 🌱 Adjust unit tests since verbosity doesn't appear when not specified

## 0.9.6-alpha.0

### Noteworthy changes

- 🎉 Add configurable logging format with JSON support `pod.loggingFormat`
- 🌿 Add `pod.loggingVerbosity` option to control webhook log verbosity
- 🌿 Replace `charmbracelet/log` with cert-manager's built-in logging
- ⚙️ Add 'local-build' Makefile target for native binary compilation
- 🌱 Bump chart appVersion and version to 0.9.6-alpha.0

### Dependency

- ⏩ upgrade github.com/cert-manager/cert-manager to v1.20.1

## 0.9.5

### Dependencies

- ⏩ upgrade go to 1.25.8
- ⏩ upgrade github.com/cert-manager/cert-manager to v1.20.0
- ⏩ upgrade k8s.io/api to v0.35.3
- ⏩ upgrade k8s.io/apiextensions-apiserver to v0.35.3
- ⏩ upgrade k8s.io/apimachinery to v0.35.3
- ⏩ upgrade k8s.io/client-go to v0.35.3
- ⏩ upgrade google.golang.org/grpc to v1.79.3 to address [CVE-2026-33186](https://github.com/grpc/grpc-go/security/advisories/GHSA-p77j-4mvh-x3m3)

## 0.9.4

### Noteworthy changes

- ⏩ upgrade base container image to grab latest security updates

## 0.9.4-alpha.0

### Noteworthy changes

- ⏩ upgrade base container image to grab latest security updates

## 0.9.3

⭐ If you are using this project, please consider supporting it by starring the repository. It helps me a lot to keep maintaining and improving this project. Thank you!

❤️ In loving memory of my mom. She was my biggest supporter. This release is dedicated to her memory. I miss you mom, and I love you. April 27th, 1948 ~ February 19th, 2026.

### Noteworthy changes

- 🌿 make `secret-reader` RoleBinding `roleRef` kind configurable via `rbac.roleType` to address a permission issue.
- 🌿 add unit tests to validate `rbac.roleType` option in Helm templates
- 🐛 fix template indentation (Fixes [#83](https://github.com/aureq/cert-manager-webhook-ovh/issues/83), Thanks to [Sébastien de Melo](https://github.com/sde-melo) for the report and the initial suggestion)
- 🌿 add `pod.tolerations` support
- 📝 document `pod.tolerations` parameter in README
- 🌱 add unit tests for `nodeSelector`, `affinity` and `tolerations`
- ⚙️ publish chart to the OCI registry, thanks to [Erwan Leboucher](https://github.com/eleboucher)
- ⚙️ set explicit Helm version v4.1.1 in both build jobs
- 📄 document secret namespace requirement for credential secrets
- ⚙️ add harden-runner step to docker and helm jobs in release workflow
- 🐛 fix changelog extraction to match exact version strings

### Dependencies

- ⏩ update github.com/cert-manager/cert-manager to v1.19.4
- ⏩ update go.opentelemetry.io/otel/sdk to v1.40.0 to address [CVE-2026-24051](https://nvd.nist.gov/vuln/detail/CVE-2026-24051)
- ⏩ upgrade step-security/harden-runner to v2.15.1
- ⏩ upgrade actions/checkout to v6
- ⏩ upgrade docker/setup-qemu-action to v4
- ⏩ upgrade docker/setup-buildx-action to v4
- ⏩ upgrade docker/login-action to v4
- ⏩ upgrade docker/metadata-action to v6
- ⏩ upgrade docker/build-push-action to v7
- ⏩ upgrade actions/upload-artifact to v7
- ⏩ upgrade actions/download-artifact to v8

## 0.9.3-alpha.3

### Noteworthy changes

- ⚙️ add harden-runner step to docker and helm jobs in release workflow

### Dependencies

- ⏩ upgrade step-security/harden-runner to v2.15.1
- ⏩ upgrade actions/checkout to v6
- ⏩ upgrade docker/setup-qemu-action to v4
- ⏩ upgrade docker/setup-buildx-action to v4
- ⏩ upgrade docker/login-action to v4
- ⏩ upgrade docker/metadata-action to v6
- ⏩ upgrade docker/build-push-action to v7
- ⏩ upgrade actions/upload-artifact to v7
- ⏩ upgrade actions/download-artifact to v8

## 0.9.3-alpha.2

⭐ If you are using this project, please consider supporting it by starring the repository. It helps me a lot to keep maintaining and improving this project. Thank you!

❤️ In loving memory of my mom. She was my biggest supporter. This release is dedicated to her memory. I miss you mom, and I love you. April 27th, 1948 ~ February 19th, 2026.

### Noteworthy changes

- ⚙️ publish chart to the OCI registry, thanks to [Erwan Leboucher](https://github.com/eleboucher)
- ⚙️ set explicit Helm version v4.1.1 in both build jobs
- 📄 document secret namespace requirement for credential secrets

## 0.9.3-alpha.1

⭐ If you are using this project, please consider supporting it by starring the repository. It helps me a lot to keep maintaining and improving this project. Thank you!

❤️ In loving memory of my mom. She was my biggest supporter. This release is dedicated to her memory. I miss you mom, and I love you. April 27th, 1948 ~ February 19th, 2026.

### Noteworthy changes

- 🐛 fix template indentation (Fixes [#83](https://github.com/aureq/cert-manager-webhook-ovh/issues/83), Thanks to [Sébastien de Melo](https://github.com/sde-melo) for the report and the initial suggestion)
- 🌿 add `pod.tolerations` support
- 📝 document `pod.tolerations` parameter in README
- 🌱 add unit tests for `nodeSelector`, `affinity` and `tolerations`

## 0.9.3-alpha.0

⭐ If you are using this project, please consider supporting it by starring the repository. It helps me a lot to keep maintaining and improving this project. Thank you!

❤️ In loving memory of my mom. She was my biggest supporter. This release is dedicated to her memory. I miss you mom, and I love you. April 27th, 1948 ~ February 19th, 2026.

### Noteworthy changes

- 🌿 make `secret-reader` RoleBinding `roleRef` kind configurable via `rbac.roleType` to address a permission issue.
- 🌿 add unit tests to validate `rbac.roleType` option in Helm templates

### Dependencies

- ⏩ update github.com/cert-manager/cert-manager to v1.19.4
- ⏩ update go.opentelemetry.io/otel/sdk to v1.40.0 to address [CVE-2026-24051](https://nvd.nist.gov/vuln/detail/CVE-2026-24051)

## 0.9.2

⭐ If you are using this project, please consider supporting it by starring the repository. It helps me a lot to keep maintaining and improving this project. Thank you!

❤️ In loving memory of my mom. She was my biggest supporter. This release is dedicated to her memory. I miss you mom, and I love you. April 27th, 1948 ~ February 19th, 2026.

### Noteworthy changes

- 🌿 add external account binding validation in Helm templates (fixes [#79](https://github.com/aureq/cert-manager-webhook-ovh/issues/79))
- 🌿 add unit tests to validate external account binding validation
- 🌿 add `groupName` empty value validation in Helm templates
- 🌿 add default value for cert-manager namespace in RBAC binding
- 📝 add helm-docs template and generate comprehensive README
- 📝 publish generated documentation to GitHub pages instead of using static page

### Dependencies

- ⏩ update to alpine 3.23 for main container, and make it consistent with build container
- ⏩ update k8s.io/api to v0.34.4
- ⏩ update k8s.io/apiextensions-apiserver to v0.34.4
- ⏩ update k8s.io/apimachinery to v0.34.4
- ⏩ update k8s.io/client-go to v0.34.4

## 0.9.1

⭐ If you are using this project, please consider supporting it by starring the repository. It helps me a lot to keep maintaining and improving this project. Thank you!

❤️ In loving memory of my mom. She was my biggest supporter. This release is dedicated to her memory. I miss you mom, and I love you. April 27th, 1948 ~ February 19th, 2026.

### Noteworthy changes

- 🐛 explicitly declare `ovhAuthenticationRef` as optional in issuer schema
- 🐛 add `nil` guards for authentication objects in Helm template helpers (fixes [#79](https://github.com/aureq/cert-manager-webhook-ovh/issues/79))
- 🌱 add new unit tests to cover nil guards in Helm template helpers

## 0.9.0

⭐ If you are using this project, please consider supporting it by starring the repository. It helps me a lot to keep maintaining and improving this project. Thank you!

### Breaking changes and important notes

🚀 Overall, this release gets us closer to a more robust, polished and user-friendly Helm chart. The time and quality invested in this release aim to bring it close to what you'd expect from a commercial product.

🚀 The `values.yaml` is now fully documented and it now supports JSON schema validation. A lot of time has gone into rewriting unit tests to catch potential issues and ensure the stability of this Helm chart. The new validator template and the JSON schema validation helps catch configuration errors early and provides much better feedback to users.

⚠️ Due to the refactor of the Helm chart structure, the `values.yaml` file has been reorganized and some configuration keys have been moved. Please refer to the updated [`values.yaml`](/charts/cert-manager-webhook-ovh/values.yaml) and the new [`README.md`](/charts/cert-manager-webhook-ovh/README.md) for details on the new structure and configuration options.

⚠️ ️Temporarily remove support for deployment `tolerations` due to a problem with the Helm Chart template rendering.

❤️ In loving memory of my mom. She was my biggest supporter. This release is dedicated to her memory. I miss you mom, and I love you. April 27th, 1948 ~ February 19th, 2026.

### Major features

- 🚀 add JSON schema for Helm chart `values.yaml` validation when deploying the Chart
- 🚀 rewrite the Chart unit tests to validate the Chart rendering and error handling
- 🎉 add JSON schema annotations to all options in `values.yaml`
- 🎉 refactor/reorganize the Helm chart `values.yaml` structure (⚠️ see breaking changes above)
- 🎉 add dedicated `validator.yaml` template for issuer authentication
- 📄 add inline documentation to `values.yaml`, including JSON schema for schema generation
- 📄 add Helm chart [`README.md`](/charts/cert-manager-webhook-ovh/README.md) with values documentation

### Noteworthy changes

- 🌿 add unit tests for `groupName`, `certManager`, `rbac`, `image`, `service` and `pod` options
- 🌿 refactor authentication helper functions in \_helpers.tpl
- 🌿 update helm unit tests for refactored authentication helpers
- 🌿 update test values for refactored authentication validation
- 🌿 add `annotations` support for `service`
- 🌿 add validation to enforce single authentication method per issuer
- 🌿 add unit tests for validator template with dual authentication rejection
- 🌿 add issuer authentication method field validation
- 🌿 add unit tests for issuer authentication method validation
- 🌱 add YAML language server schema annotation to `values.yaml`
- 🌱 remove redundant fail check and add inline comments in issuer.yaml
- 🌱 remove redundant fail check in secret.yaml
- 🌱 add default value schema annotations for ovhAuthenticationRef key fields
- 📄 improve `profile` option comments in `values.yaml`
- 📄 update release workflow with `helm-docs` and `helm-schema` steps in `README.md`
- 📄 update feature list in `README.md`
- 📄 clarify image.tag accepts version numbers or digests
- ⚙️ add `-trimpath` flag to go build in `Dockerfile` to support reproducible builds
- ⚙️ add `helm-docs`, `helm-schema`, and `helm-unittest` targets in `Makefile`
- 🔥 temporarily remove deployment `tolerations` due to a problem with the Helm template rendering.
- 🔥 remove legacy test files and test value fixtures
- 📝 update README feature list with unit tests entry and wording fixes

### Dependencies

- ⏩ upgrade github.com/cert-manager/cert-manager to v1.19.3

## 0.9.0-alpha.3

### Noteworthy changes

- 🌿 add issuer authentication method field validation
- 🌿 add unit tests for issuer authentication method validation

## 0.9.0-alpha.2

### Noteworthy changes

- 🌿 expand issuer test suite with oauth2 and application ref test cases
- 📝 update README feature list with unit tests entry and wording fixes
- 🌿 add validation to enforce single authentication method per issuer
- 🌿 add unit tests for validator template with dual authentication rejection
- ⚙️ add `-trimpath` flag to go build in `Dockerfile` to support reproducible builds

## 0.9.0-alpha.1

### Noteworthy changes

- 🎉 add dedicated validator template for issuer authentication
- 🌿 refactor authentication helper functions in \_helpers.tpl
- 🌿 update helm unit tests for refactored authentication helpers
- 🌿 update test values for refactored authentication validation
- 🌱 remove redundant fail check and add inline comments in issuer.yaml
- 🌱 remove redundant fail check in secret.yaml
- 🌱 add default value schema annotations for ovhAuthenticationRef key fields

## 0.9.0-alpha.0

⭐ If you are using this project, please consider supporting it by starring the repository. It helps us a lot to keep maintaining and improving this project. Thank you!

### Major features

- 🎉 refactor/reorganize Helm chart `values.yaml` structure
- 🎉 add JSON schema annotations to all options in `values.yaml`
- 🚀 add JSON schema for Helm chart `values.yaml` validation
- 📄 add Helm chart `README.md` with values documentation
- 🌿 rewrite unit tests to fully unit test the Helm Chart

### Breaking changes

⚠️ Due to the refactor of the Helm chart structure, the `values.yaml` file has been reorganized and some configuration keys have been moved. Please refer to the updated [`values.yaml`](/charts/cert-manager-webhook-ovh/values.yaml) and the new [`README.md`](/charts/cert-manager-webhook-ovh/README.md) for details on the new structure and configuration options.

⚠️ ️Remove support for deployment `tolerations` due to a problem with the Helm template rendering.

### Noteworthy changes

- 🌿 add unit tests for `groupName`, `certManager`, `rbac`, `image`, `service` and `pod` options
- 🌱 add YAML language server schema annotation to `values.yaml`
- 🌿 add `annotations` support for `service`
- 📄 add inline documentation to `values.yaml`, including JSON schema for schema generation
- 📄 improve `profile` option comments in `values.yaml`
- 📄 update release workflow with `helm-docs` and `helm-schema` steps in `README.md`
- 📄 update feature list in `README.md`
- 📄 clarify image.tag accepts version numbers or digests
- ⚙️ add `helm-docs`, `helm-schema`, and `helm-unittest` targets in `Makefile`
- 🔥 remove deployment `tolerations` due to a problem with the Helm template rendering.
- 🔥 remove legacy test files and test value fixtures

### Dependencies

- ⏩ upgrade github.com/cert-manager/cert-manager to v1.19.3

## 0.8.1-alpha.1

### Noteworthy changes

- 🐛 fix ACME challenge subdomain parsing for multi-level subdomains. [#75](https://github.com/aureq/cert-manager-webhook-ovh/pull/75) (by [Karol Stoiński](https://github.com/KarolStoinski))
- 🌱 Add optional `priorityClassName` to deployment template. [#71](https://github.com/aureq/cert-manager-webhook-ovh/pull/71) (by [Pierre Mahot](https://github.com/pierremahot))
- 🌿 Add cluster issuer disableAccountKeyGeneration option. [#68](https://github.com/aureq/cert-manager-webhook-ovh/pull/68) (by [Thomas Coudert](https://github.com/thcdrt))
- 📝 add helpful post-install notes to Helm chart
- 📄 improved documentation so readers have instructions on how to perform the setup with the [OVH cli](https://github.com/ovh/ovhcloud-cli)

### Dependencies

- ⏩ upgrade alpine to 3.23
- ⏩ upgrade golang to 1.25.5
- ⏩ upgrade golang toolchain to 1.25.5
- ⏩ upgrade github.com/cert-manager/cert-manager to v1.19.2
- ⏩ upgrade k8s.io/api to v0.34.3
- ⏩ upgrade k8s.io/apiextensions-apiserver to v0.34.3
- ⏩ upgrade k8s.io/apimachinery to v0.34.3
- ⏩ upgrade k8s.io/client-go to v0.34.3
- ⏩ upgrade Helm to v3.19.5 in tests workflow
- ⏩ upgrade step-security/harden-runner to v2.14.1

## 0.8.1-alpha.0

### Noteworthy changes

- 🐛 trim `"` around TXT records when checking value before deciding to delete (by [flodakto](https://github.com/flodakto))
- 🌿 add warning log when skipping TXT record deletion due to values mismatch
- 🌿 improve error logging throughout the entire webhook
- 🌿 add charmbracelet/log v0.4.2 to perform structured logging functions

### Dependencies

- ⏩ add charmbracelet/log v0.4.2
- ⏩ upgrade golang to 1.25.0
- ⏩ upgrade golang toolchain to 1.25.0
- ⏩ upgrade github.com/cert-manager/cert-manager to v1.19.1
- ⏩ upgrade k8s.io/api to v0.34.1
- ⏩ upgrade k8s.io/apimachinery to v0.34.1
- ⏩ upgrade k8s.io/client-go to v0.34.1

## 0.8.0

### Major features

- 🎉 add support for OAuth2 authentication when communicating with OVH API (by [Rémy Jacquin](https://github.com/remyj38))
- 🎉 add support for ACME profiles paving the way to shortlived certificates ([docs](https://letsencrypt.org/docs/profiles/))

### Breaking changes

- ⚠️ renamed configuration key `consumerKey` to `applicationConsumerKey` to prevent confusion with OAuth2 authentication. See [documentation](https://aureq.github.io/cert-manager-webhook-ovh/#configuration).
- ⚠️ renamed `ConsumerKeyRef` to `ApplicationConsumerKeyRef` to prevent confusion with OAuth2 authentication. See [documentation](https://aureq.github.io/cert-manager-webhook-ovh/#configuration).
- ⚠️ due to the breaking changes described above, the new value for `configVersion` field is `0.0.2`.

### Noteworthy changes

- 🎉 add unit tests to validate the Chart (by [Rémy Jacquin](https://github.com/remyj38))
- 🎉 add unit tests to validate the webhook (by [Rémy Jacquin](https://github.com/remyj38))
- 🌿 add 4 end-to-end tests to fully test the webhook (combination of app/oauth2 and direct/secret references)
- 🌿 improve some error messages when `configVersion` is invalid or missing
- 📄 document how to configure and use the new OAuth2 authentication (by [Rémy Jacquin](https://github.com/remyj38), with modification from [Aurélien Requiem](https://github.com/aureq))
- 📄 expand documentation on how to create IAM policy
- 🐛 add missing permissions for the IAM policy

### Dependencies

- ⏩ upgrade golang to 1.24.7
- ⏩ upgrade golang toolchain to 1.24.7

## 0.8.0-alpha.1

### Major features

- 🎉 add support for OAuth2 authentication when communicating with OVH API (by [Rémy Jacquin](https://github.com/remyj38))

### Breaking changes

- ⚠️ renamed configuration key `consumerKey` to `applicationConsumerKey` to prevent confusion with OAuth2 authentication. See [documentation](https://aureq.github.io/cert-manager-webhook-ovh/#configuration).
- ⚠️ renamed `ConsumerKeyRef` to `ApplicationConsumerKeyRef` to prevent confusion with OAuth2 authentication. See [documentation](https://aureq.github.io/cert-manager-webhook-ovh/#configuration).
- ⚠️ due to the breaking changes described above, the new value for `configVersion` field is `0.0.2`.

### Noteworthy changes

- 🎉 add unit tests to validate the Chart (by [Rémy Jacquin](https://github.com/remyj38))
- 🎉 add unit tests to validate the webhook (by [Rémy Jacquin](https://github.com/remyj38))
- 🌿 improve some error messages when `configVersion` is invalid or missing
- 📄 document how to configure and use the new OAuth2 authentication (by [Rémy Jacquin](https://github.com/remyj38), with modification from [Aurélien Requiem](https://github.com/aureq))

### Dependencies

- ⏩ upgrade golang to 1.24.7
- ⏩ upgrade golang toolchain to 1.24.7

## 0.7.6

### Noteworthy changes

- 🎉 both the build image and base image are using Alpine Linux 3.22
- 🎉 allow creation of extra manifests via `values.yaml` (by [Rémy Jacquin](https://github.com/remyj38))
- 🐛 fix `app.kubernetes.io/version` label when using SHA in image tag (by [Rémy Jacquin](https://github.com/remyj38))

### Dependencies

- ⏩ upgrade golang build image to 1.24-alpine3.22
- ⏩ upgrade alpine base image to 3.22
- ⏩ upgrade github.com/cert-manager/cert-manager to v1.18.2
- ⏩ upgrade github.com/ovh/go-ovh to v1.9.0

## 0.7.5

### Noteworthy changes

- 🎉 add support for External Account Binding (by [Sebastien MALOT](https://github.com/smalot))

### Dependencies

- ⏩ upgrade github.com/cert-manager/cert-manager to v1.17.3
- ⏩ upgrade github.com/ovh/go-ovh to v1.8.0
- ⏩ upgrade k8s.io/api to v0.33.2
- ⏩ upgrade k8s.io/apimachinery to v0.33.2
- ⏩ upgrade k8s.io/client-go to v0.33.2

## 0.7.4

### Noteworthy changes

- 🧹 maintenance release, updated dependenies only.
- 🐛 fix minor casing issue in `Dockerfile`
- 🙈 ignore .aider\* files

### Dependencies

- ⏩ upgrade github.com/cert-manager/cert-manager to v1.17.2
- ⏩ upgrade github.com/ovh/go-ovh to v1.7.0
- ⏩ upgrade k8s.io/api to v0.32.5
- ⏩ upgrade k8s.io/apiextensions-apiserver to v0.32.5
- ⏩ upgrade k8s.io/apimachinery to v0.32.5
- ⏩ upgrade k8s.io/client-go to v0.32.5
- ⏩ upgrade golang to 1.24
- ⏩ upgrade alpine to 3.21

## 0.7.3

### Noteworthy changes

- 🧹 maintenance release, only updated dependenies.

### Dependencies

- ⏩ update golang.org/x/net v0.33.0 to address [CVE-2024-45338](https://github.com/advisories/GHSA-w32m-9786-jp63)

## 0.7.2

### Noteworthy changes

- 🧹 maintenance release, only updated dependenies.

### Dependencies

- ⏩ update golang.org/x/crypto v0.31.0

## 0.7.1

### Noteworthy changes

- 🧹 maintenance release, only updated dependenies.

### Dependencies

- ⏩ update go 1.23.3
- ⏩ update github.com/cert-manager/cert-manager v1.16.2
- ⏩ update k8s.io/api v0.31.3
- ⏩ update k8s.io/apiextensions-apiserver v0.31.3
- ⏩ update k8s.io/apimachinery v0.31.3
- ⏩ update k8s.io/client-go v0.31.3

## 0.7.0

### Noteworthy changes

- ✨ Add new `configVersion` to assist with breaking change
- 🌿 Prefix Helm Chart error messages with 'Error:'
- 🐛 Address minor typography issues in documentation.
- 🌿 support adding customer labels to pod
- 📄 slightly improve documentation in values.yaml

### Dependencies

- ⏩ Use Alpine to 3.20 and Golang 1.23 as build image
- ⏩ Use Alpine to 3.20 as base image
- ⏩ Use Go 1.23.0 to build webhook
- ⏩ Bump github.com/cert-manager/cert-manager 1.14.1 to 1.15.3
- ⏩ Bump github.com/ovh/go-ovh from 1.4.3 to 1.6.0
- ⏩ Bump k8s.io/api from 0.29.1 to 0.30.1
- ⏩ Bump k8s.io/apiextensions-apiserver from 0.29.1 to 0.30.1
- ⏩ Bump golang.org/x/net from 0.20.0 to 0.23.0

## 0.7.0-alpha.3

### Noteworthy changes

- 🌿 rename schemaVersion to configVersion
- 🐛 fix error when handling commented configVersion
- 🌿 improve version check

## 0.7.0-alpha.2

### Noteworthy changes

- 🌿 support adding customer labels to pod
- 📄 slightly improve documentation in values.yaml

## 0.7.0-alpha.1

### Noteworthy changes

- ✨ Add new `schemaVersion` to assist with breaking change
- 🌿 Prefix error messages with 'Error:'
- 🐛 Address minor typography issues in documentation.

### Dependencies

- ⏩ Use Alpine to 3.20 and Golang 1.23 as build image
- ⏩ Use Alpine to 3.20 as base image
- ⏩ Use Go 1.23.0 to build webhook
- ⏩ Bump github.com/cert-manager/cert-manager 1.14.1 to 1.15.3
- ⏩ Bump github.com/ovh/go-ovh from 1.4.3 to 1.6.0
- ⏩ Bump k8s.io/api from 0.29.1 to 0.30.1
- ⏩ Bump k8s.io/apiextensions-apiserver from 0.29.1 to 0.30.1
- ⏩ Bump golang.org/x/net from 0.20.0 to 0.23.0

## 0.6.0

### Noteworthy changes

- ⚠️ Separate `securityContext` for both `container` and `pod`. See `values.yaml` for more details. See [#32](https://github.com/aureq/cert-manager-webhook-ovh/pull/32). Authored by [Mathieu Sensei](https://github.com/hyu9a).
- ✨ Support `podAnnotations`. See [#32](https://github.com/aureq/cert-manager-webhook-ovh/pull/32). Authored by [Mathieu Sensei](https://github.com/hyu9a).
- 🌿 Comment out `image.tag` as it's not needed unless someone wants to override the container image version

### Dependencies

- ⏩ Use Alpine to 3.19.1 as base image
- ⏩ Use Go 1.21.6 to build webhook
- ⏩ Bump github.com/cert-manager/cert-manager 1.13.0 to 1.14.1
- ⏩ Bump github.com/ovh/go-ovh from 1.4.2 to 1.4.3
- ⏩ Bump golang.org/x/crypto from 0.14.0 to 0.18.0
- ⏩ Bump golang.org/x/net from 0.17.0 to 0.20.0
- ⏩ Bump k8s.io/api from 0.29.0 to 0.29.1
- ⏩ Bump k8s.io/apiextensions-apiserver from 0.29.0 to 0.29.1

## 0.5.2

### Dependencies

- ⏩ Bump google.golang.org/grpc from 1.58.2 to 1.58.3. See [Dependabot](https://github.com/aureq/cert-manager-webhook-ovh/pull/34)
- ⏩ Bump go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc from 0.35.0 to 0.46.0. See [Dependabot](https://github.com/aureq/cert-manager-webhook-ovh/pull/35)
- ⏩ Bump go.opentelemetry.io/otel/exporters/otlp/otlptrace from 1.19.0 to 1.20.0
- ⏩ Bump go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc from 1.19.0 to 1.20.0
- ⏩ Bump go.opentelemetry.io/otel/sdk from 1.19.0 to 1.20.0
- ⏩ Bump golang.org/x/sys from 0.13.0 to 0.14.0

### Known issues

- 🔥 Alpine 3.18.4 is vulnerable to the following CVEs. Should be fixed in [3.18.5 release](https://gitlab.alpinelinux.org/groups/alpine/-/milestones/5#tab-issues).
  - [CVE-2023-5363](https://avd.aquasec.com/nvd/cve-2023-5363)
  - [CVE-2023-5678](https://avd.aquasec.com/nvd/cve-2023-5678)
  - [CVE-2023-5363](https://avd.aquasec.com/nvd/cve-2023-5363)
  - [CVE-2023-5678](https://avd.aquasec.com/nvd/cve-2023-5678)

## 0.5.1

### Dependencies

- ⏩ bump go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp to v0.45.0 to address CVE-2023-45142. See [Dependabot](https://github.com/aureq/cert-manager-webhook-ovh/security/dependabot/6).
- ⏩ bump golang.org/x/net from 0.15.0 to 0.17.0. See [Dependabot PR](https://github.com/aureq/cert-manager-webhook-ovh/pull/33).

## 0.5.0

### Noteworthy changes

- ✨ add support for `readOnlyRootFilesystem` on the deployment (thanks @Benzhaomin)
- ✨ add Deployment annotation support (thanks @Benzhaomin)
- ✨ add ref link about `nodeSelector`, `tolerations`, `affinity` and `annotations`
- ✨ choose rbac role type (default `Role`) (thanks @Alissia01)
- 📄 document 3 more configuration entries in `values.yaml`
- 🌿 make this chart compatible with helm 3 by settings `apiVersion` to `v2`
- 🌿 drop `v` in `appVersion` and `version` fields, set `"0.5.0"`
- 🌿 udpate `image.tag` value to use SemVer 2.0 and set its values to `"0.5.0"`
- 🐛 typo fix
- ⏩ update k8s.io/apiserver to v0.28.2 due to security (dependabot)

### Dependencies

- ⏩ upgrade github.com/cert-manager/cert-manager to v1.13.0
- ⏩ build with go 1.20
- ⏩ upgrade k8s dependencies to 0.28.1
- ⏩ use alpine 3.18 as base image
- ⏩ update dependency for github.com/ovh/go-ovh to v1.4.2
- ⏩ Bump google.golang.org/grpc from 1.51.0 to 1.53.0

## 0.5.0-alpha.2

### Noteworthy changes

- ✨ add support for `readOnlyRootFilesystem` on the deployment (thanks @Benzhaomin)
- 🐛 typo fix
- ✨ add annotation support (thanks @Benzhaomin)
- ✨ add ref link about `nodeSelector`, `tolerations`, `affinity` and `annotations`
- ✨ choose rbac role type (default `Role`)
- ⏩ build with go 1.20
- ⏩ upgrade k8s dependencies to 0.28.1
- ⏩ upgrade github.com/cert-manager/cert-manager to v1.13.0
- ⏩ use alpine 3.18 as base image

## 0.5.0-alpha.1

### Noteworthy changes

- ⏩ Bump google.golang.org/grpc from 1.51.0 to 1.53.0
- 📄 document 3 more configuration entries in `values.yaml`
- 🌿 make this chart compatible with helm 3 by settings `apiVersion` to `v2`
- 🌿 drop `v` in `appVersion` and `version` fields, set `"0.5.0"`
- 🌿 udpate `image.tag` value to use SemVer 2.0 and set its values to `"0.5.0"`
- ⏩ update dependency for github.com/ovh/go-ovh to v1.4.2

## v0.4.2

### Noteworthy changes

- ✨ build images for amd64, arm64 and armv7 architectures
- 🐙 add issue templates for bugs and feature requests
- 🤖 configure dependabot to get alerts on vulnerabilities
- 📄 add disclaimer about support and code of conduct
- ✨ integration with [artifacthub.io](https://artifacthub.io/packages/helm/cert-manager-webhook-ovh/cert-manager-webhook-ovh)
- 📄 minor inconsistency fix in README.md
- 📄 add steps to make a release
- ⏩ update cert-manager dependency to v1.11.0
- ⏩ update k8s dependency to v0.26.0
- ⏩ build image using Go 1.19.7
- ⏩ upgrade alpine to 3.17
- ⏩ update Chart.yaml and `values.yaml` to use latest container image

## v0.4.2-alpha.1

### Noteworthy changes

- 📄 minor consistency fix in README.md
- ✨ start work to integrade with artifacthub.io

## v0.4.2-alpha.0

### Noteworthy changes

- ⏩ update cert-manager dependency to v1.11.0
- ⏩ update k8s dependency to v0.26.0
- ✨ build image using Go 1.19.5
- ✨ initial work to build arm64 and armv7 images

## v0.4.1

### Noteworthy changes

- 🐛 include minutes and seconds in certificates duration fields. see [argoproj/argo-cd#6008](https://github.com/argoproj/argo-cd/issues/6008) for details. via [@aegaeonit](https://github.com/aegaeonit)
- ✨ optimize Dockerfile for better builds
- ✨ explicitly use Alpine 3.16 throughout the Dockerfile
- ✨ run the webhook as `nobody`/`nogroup`
- ✨ reduce container image from 107MB down to 56.2MB
- ✨ add CNAME strategy to issuers in [#8](https://github.com/aureq/cert-manager-webhook-ovh/pull/8). Thanks ([@Zcool85](https://github.com/Zcool85))
- ✨ build image using Go 1.19.4

## v0.4.0

### Major features

- ⚠️ breaking changes ahead if comming from previous version
- 📄 documentation and helm chart hosted at [https://aureq.github.io/cert-manager-webhook-ovh/](https://aureq.github.io/cert-manager-webhook-ovh/)
- ✨ deploy multiple `Issuer` (namespaced) and `ClusterIssuer` via chart
- ✨ either specify your OVH credentials, or use an existing secret
- ✨ OVH credential are all stored in a secret (ApplicationKey, ApplicaitonSecret, ConsumerKey)
- ✨ deploy necessary permissions to access the OVH credentials
- ✨ role based access control to access secrets across namespaces
- 🚀 publish container image on GitHub Container Registry
- 🚀 publish Helm Chart on GitHub pages
- ⬆️ upgrade dependencies to reduce warnings
- ✨ drop root privileges
- ✨ add support for HTTP/HTTPS proxy

### Noteworthy changes

- 🚀 use kubernetes recommended labels
- ✨ move some helm logic in \_helpers.tpl
- ✨ completely rework `values.yaml` to support creating issuers and ovh credentials
- ✨ create role and bind it so the webhook can access necessary secrets
- ⬆️ upgrade dependencies to reduce warnings
  - cert-manager `v1.5.3` to `v1.9.1`
  - go-ovh `v1.1.0` to `v1.3.0`
  - client-go `v0.22.1` to `v0.24.2`
- build webhook using golang `1.18`
- ✨ add image pull secrets to helm chart by Julian Stiller)
- 🐛 fix base64 encoded secrets by [@julienkosinski](https://github.com/julienkosinski)
- 🔥 drop root privilges (missing attribution)
- 🐛 fix how security context is checked
- ✨ add RBAC (missing attribution)
- ⬆️ upgrade to Alpine Linux 3.16 container image
- 🐛 fix `Makefile` references and enable HTTP proxy to local build environment
- ✨ set `CAP_NET_BIND_SERVICE` to binary to bind on privileged ports without root privileges (missing attribution)
- 🐛 add `libpcap` to container image
- ✨ create logo based on cert-manager logo and [icons8](https://icons8.com/icon/92/link)
- ✨ more fields populated in `Chart.yaml`
- 🌱 some ground work to automate the release process via GitHub Actions and GitHub packages

## v0.4.0-alpha.1

### Major features

- ⚠️ breaking changes ahead
- ✨ major helm chart improvements
- ✨ deploy multiple `Issuer` (namespaced) and `ClusterIssuer` via chart
- ✨ either specify your OVH credentials, or use an existing secret
- ✨ OVH credential are all stored in a secret (ApplicationKey, ApplicaitonSecret, ConsumerKey)
- ✨ deploy necessary permissions to access the OVH credentials
- ✨ role based access control to access secrets across namespaces

### Note worthy changes

- ✨ move some helm logic in \_helpers.tpl
- ✨ completely rework `values.yaml` to support creating issuers and ovh credentials
- ✨ create role and bind it so the webhook can access necessary secrets
- 📄 documentation and helm chart hosted at [https://aureq.github.io/cert-manager-webhook-ovh/](https://aureq.github.io/cert-manager-webhook-ovh/)

## v0.4.0-alpha.0

### Major features

- 🚀 publish container image on GitHub Container Registry
- 🚀 publish Helm Chart on GitHub pages
- ⬆️ upgrade dependencies to reduce warnings
- ✨ drop root privileges
- 🌱 some ground work to automate the release process via GitHub Actions

### Noteworthy changes

- ✨ add support for HTTP proxy
- ⬆️ upgrade dependencies to reduce warnings
  - cert-manager `v1.5.3` to `v1.9.1`
  - go-ovh `v1.1.0` to `v1.3.0`
  - client-go `v0.22.1` to `v0.24.2`
- build webhook using golang `1.18`
- ✨ add image pull secrets to helm chart by Julian Stiller)
- 🐛 fix base64 encoded secrets by [@julienkosinski](https://github.com/julienkosinski)
- 🔥 drop root privilges (missing attribution)
- 🐛 fix how security context is checked
- ✨ add RBAC (missing attribution)
- ⬆️ upgrade to Alpine Linux 3.16 container image
- 🐛 fix `Makefile` references and enable HTTP proxy to local build environment
- ✨ set `CAP_NET_BIND_SERVICE` to binary to bind on privileged ports without root privileges (missing attribution)
- 🐛 add `libpcap` to container image
- ✨ create logo based on cert-manager logo and [icons8](https://icons8.com/icon/92/link)
- ✨ more fields populated in `Chart.yaml`
- 🌱 some ground work to automate the release process via GitHub Actions and GitHub packages

## 0.3.0

- Initial work by [@baarde](https://github.com/baarde)
- [cert-manager-webhook-ovh](https://github.com/baarde/cert-manager-webhook-ovh/)
- Commit [`ab4d192`](https://github.com/baarde/cert-manager-webhook-ovh/commit/ab4d192358ed7048091e1788e7256fc4fbf5e767)
