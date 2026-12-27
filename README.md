# OVH Webhook for Cert Manager

![OVH Webhook for Cert Manager](assets/images/cert-manager-webhook-ovh.svg "OVH Webhook for Cert Manager")

This is a webhook solver for [OVH](http://www.ovh.com) DNS. In short, if your domain has its DNS servers hosted with OVH, you can solve DNS challenges using Cert Manager and OVH Webhook for Cert Manager.

⭐ If you are using this project, please consider supporting it by starring the repository. It helps us a lot to keep maintaining and improving this project. Thank you!

## Features

- Solve DNS01 challenges using OVH DNS servers.
- Resolve the OVH DNS zone with DNS queries, with the OVH API, or with the API and a DNS fallback (`resolutionMethod`) ([doc](/charts/cert-manager-webhook-ovh#dns-zone-resolution)).
- Support both multiple Cert Manager `ClusterIssuer` and `Issuer`.
- Support both application based and OAuth2 based authentication.
- Store OVH credentials in a secret per issuer, or use secret references.
- Helm chart repository and OCI registry for ease and simplicity of deployment.
- Role based access control, across namespaces.
- Support for ACME certificate profiles such as Let's Encrypt `shortlived` profile ([doc](https://cert-manager.io/docs/configuration/acme/#acme-certificate-profiles), [doc](https://letsencrypt.org/docs/profiles/), [blog](https://letsencrypt.org/2026/01/15/6day-and-ip-general-availability)).
- Support for optional External Account Binding ([doc](https://cert-manager.io/docs/configuration/acme/#external-account-bindings)).
- Support for alternative certificate chains when fetching a certificate from an ACME server ([doc](https://cert-manager.io/docs/configuration/acme/#alternative-certificate-chains)).
- JSON schema for `values.yaml` automatic validation.
- Chart Unit tests for code quality and reliability.
- Structured logging in text or JSON format.
- Fully [documented](/charts/cert-manager-webhook-ovh) `values.yaml`.

## Documentation

The documentation is available at [https://aureq.github.io/cert-manager-webhook-ovh/](https://aureq.github.io/cert-manager-webhook-ovh/)

## Artifact details

[![Artifact Hub](https://img.shields.io/endpoint?url=https://artifacthub.io/badge/repository/cert-manager-webhook-ovh)](https://artifacthub.io/packages/helm/cert-manager-webhook-ovh/cert-manager-webhook-ovh)

## Support

We would like to inform our users that this repository is maintained by a volunteer, and as such, it is a best effort support, and not a commercial service.
While we strive to provide the best possible support to our users, we cannot guarantee immediate or comprehensive responses to all queries.
Therefore, we advise that users seeking professional support should contact the author directly.

We also want to emphasize that any form of abuse or entitlement towards our volunteer maintainers will not be tolerated.
Our volunteers work hard to provide support to the community, and we expect all users to treat them with respect and appreciation.
We appreciate your understanding and cooperation in maintaining a positive and productive environment for everyone involved in this community-driven project.

## Release workflow

- Update `charts/cert-manager-webhook-ovh/Chart.yaml`
- Run `make prepare tests`
- Commit `charts/cert-manager-webhook-ovh/values.schema.json` (if any) and `charts/cert-manager-webhook-ovh/README.md` changes
- Prepare `CHANGELOG.md` for `x.y.z`
- Commit all changes
- Push all commits
- run `bash .github/scripts/changelog.sh x.y.z`

## Maintainers

- [@aureq](https://github.com/aureq)

## Contributors

- [@munnerz](https://github.com/munnerz)
- [@Diaphteiros](https://github.com/Diaphteiros)
- [@baarde](https://github.com/baarde)
- Xaver Baun
- lcavajani
- Ricardo Pchevuzinske Katz
- [@MattiasGees](https://github.com/MattiasGees)
- Jean-Marc Andre
- [@IDerr](https://github.com/IDerr)
- Robin KERDILES
- Julian Stiller
- [@julienkosinski](https://github.com/julienkosinski)
- [@aegaeonit](https://github.com/aegaeonit)
- [@TartanLeGrand](https://github.com/TartanLeGrand)
- [@Zcool85](https://github.com/Zcool85)
- [@Yethal](https://github.com/Yethal)
- [Benjamin Maisonnas](https://github.com/Benzhaomin)
- [Kebree](https://github.com/Kebree)
- [Alissia01](https://github.com/Alissia01)
- [Mathieu Sensei](https://github.com/hyu9a)
- [Sebastien MALOT](https://github.com/smalot)
- [Rémy Jacquin](https://github.com/remyj38)
- [flodakto](https://github.com/flodakto)
- [Aurelie Vache](https://github.com/scraly)
- [Karol Stoiński](https://github.com/KarolStoinski)
- [Pierre Mahot](https://github.com/pierremahot)
- [Thomas Coudert](https://github.com/thcdrt)
- [Erwan Leboucher](https://github.com/eleboucher)
- [Paul Robertson](https://github.com/perobertson)
