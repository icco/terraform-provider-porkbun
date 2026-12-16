# Terraform Provider for Porkbun

Manage [Porkbun](https://porkbun.com) domains from Terraform: the nameservers a domain is delegated to at the registry, and DNS records for zones still hosted at Porkbun.

`porkbun_domain_nameservers` is the reason this provider exists. If your domains are registered at Porkbun but their zones live somewhere else (Cloud DNS, Route 53, anywhere), the delegation is otherwise a manual edit in the Porkbun web UI on every change.

## Usage

```hcl
terraform {
  required_providers {
    porkbun = {
      source  = "icco/porkbun"
      version = "~> 1.0"
    }
  }
}

provider "porkbun" {
  # or PORKBUN_API_KEY / PORKBUN_SECRET_KEY
  api_key    = var.porkbun_api_key
  secret_key = var.porkbun_secret_key
}

resource "porkbun_domain_nameservers" "example" {
  domain      = "example.com"
  nameservers = google_dns_managed_zone.example.name_servers
}
```

Nameservers are a set, compared ignoring case, trailing dots and ordering, so another provider's `name_servers` output can be passed straight through without a permanent diff.

Domains already delegated by hand are adopted with `terraform import` or an `import` block rather than reapplied; see [Import](./docs/resources/domain_nameservers.md#import).

Full reference: [`docs/`](./docs). Which Porkbun API paths are shipped, planned, untriaged or out of scope is in [`docs/api-coverage.md`](./docs/api-coverage.md).

## Resources and data sources

Resources:

- [`porkbun_domain_nameservers`](./docs/resources/domain_nameservers.md)
- [`porkbun_dns_record`](./docs/resources/dns_record.md)

Data sources:

- [`porkbun_account_balance`](./docs/data-sources/account_balance.md)
- [`porkbun_api_settings`](./docs/data-sources/api_settings.md)
- [`porkbun_dns_record`](./docs/data-sources/dns_record.md)
- [`porkbun_dns_records`](./docs/data-sources/dns_records.md)
- [`porkbun_dns_scan`](./docs/data-sources/dns_scan.md)
- [`porkbun_domain`](./docs/data-sources/domain.md)
- [`porkbun_domain_availability`](./docs/data-sources/domain_availability.md)
- [`porkbun_domain_nameservers`](./docs/data-sources/domain_nameservers.md)
- [`porkbun_domains`](./docs/data-sources/domains.md)
- [`porkbun_hosting_plans`](./docs/data-sources/hosting_plans.md)
- [`porkbun_ip`](./docs/data-sources/ip.md)
- [`porkbun_marketplace_listings`](./docs/data-sources/marketplace_listings.md)
- [`porkbun_pricing`](./docs/data-sources/pricing.md)
- [`porkbun_ssl_bundle`](./docs/data-sources/ssl_bundle.md)
- [`porkbun_tld_registration_requirements`](./docs/data-sources/tld_registration_requirements.md)
- [`porkbun_webhook_event_types`](./docs/data-sources/webhook_event_types.md)


## Request concurrency

Each configured provider client sends one API request at a time, including retries and response consumption, to avoid concurrent-call HTTP 503 failures. Queued calls honor cancellation and deadlines. Other providers can still use Terraform/OpenTofu's normal parallelism; no global `-parallelism=1` workaround is needed for a single Porkbun configuration.

Separate provider aliases and processes have independent clients. This is not account-wide rate limiting, and API quota errors still use the existing retry policy.

## Before your first apply

1. **Enable API access** for the account at [porkbun.com/account/api](https://porkbun.com/account/api), then opt in per domain at [porkbun.com/account/domainsSpeedy](https://porkbun.com/account/domainsSpeedy), or account-wide with "Opt In All Domains" on the API page. A key cannot touch a domain that has not opted in, however well scoped it is. The `porkbun_domains` data source filtered on `api_access = true` lists the domains a key can actually use.
2. **Check DNSSEC.** If a DS record exists at the registry and the new nameservers do not serve the matching signed zone, every validating resolver returns SERVFAIL the moment the delegation changes. This is the only failure mode here that takes a domain completely dark rather than merely stale. Clear the DS record in the Porkbun web UI before or with the switch; this provider does not manage DNSSEC.
3. **Do not put an IP allowlist on the API key.** CI runner addresses are not stable and you will get `IP_NOT_ALLOWED`. Scope the key by domain instead.
4. **Try one low-stakes domain first**, confirm with `dig NS`, then go wide.

## Two things that will surprise you

**`terraform destroy` does not restore Porkbun's nameservers.** A registered domain always has nameservers and Porkbun publishes no endpoint that unsets them. Destroying `porkbun_domain_nameservers` removes it from state, makes no API call, and emits a warning; the domain stays delegated where it is.

**`porkbun_dns_record` does nothing for a domain delegated elsewhere.** Porkbun keeps its copy of the zone and still answers `SUCCESS` to writes against it, but no resolver asks Porkbun for that zone. The apply goes green and nothing changes. `data.porkbun_domain.<name>.not_local` tells you when you are in that state.

## Development

```sh
make build     # go build ./...
make lint      # gofmt, go vet, golangci-lint
make test      # unit tests + decode tests against Porkbun's /mock endpoint
make testacc   # full lifecycle tests against an in-process fake API
make docs      # regenerate docs/ with tfplugindocs
```

No Porkbun credentials are needed for any of it, though `make test` does reach the network for the `/mock` decode tests; `go test -short ./...` skips those. `make testacc` drives a real Terraform CLI, which the test harness downloads if one is not on `PATH`.

To try the provider against real infrastructure before it is released, use a [development override](https://developer.hashicorp.com/terraform/cli/config/config-file#development-overrides-for-provider-developers):

```hcl
# ~/.terraformrc
provider_installation {
  dev_overrides {
    "icco/porkbun" = "/Users/you/go/bin"
  }
  direct {}
}
```

`go install .` puts the binary there. With an override in place `terraform plan` and `apply` work; `terraform init` is skipped.

## License

MPL-2.0, inherited from [`cullenmcdermott/terraform-provider-porkbun`](https://github.com/cullenmcdermott/terraform-provider-porkbun), which this is a fork of. Changes are in the [release notes](https://github.com/icco/terraform-provider-porkbun/releases).
