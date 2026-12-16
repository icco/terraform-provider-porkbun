# API coverage

Every path in the [Porkbun v3 OpenAPI spec](https://porkbun.com/api/json/v3/spec) (`3.135`, 173 paths), and where it surfaces in this provider. The list is the denominator, not a summary of what was convenient.

Porkbun offers several endpoints under both `GET` and `POST` for compatibility. Those collapse to one logical operation here, keyed by path, because they do the same thing.

Status:

- **shipped**: available in the current release under the named surface.
- **planned**: the named surface is the intended design and does not exist yet.
- **untriaged**: added to the spec after `3.21`, with no decision recorded.
- **out of scope**: deliberately not implemented, with the reason given.

Kind is `resource` (managed lifecycle), `data source` (read-only), or `client` (a method on `internal/porkbun.Client` with no Terraform surface, because it is an action, not a piece of state).

## Not supported

**Cloudflare connect (`/cloudflare/*`, 17 paths).** Deferred: this provider does not manage moving domains into a customer's own Cloudflare account. DNS writes against a domain whose DNS Cloudflare already serves still return `SUCCESS` from `/dns/*` while changing nothing that resolves; the client decodes the `warnings` Porkbun attaches to those responses and `porkbun_dns_record` surfaces them, so the case is visible even though it is not manageable here.

**Credential bootstrap (`/apikey/request`, `/apikey/retrieve`).** The provider needs credentials before it can be configured, so it cannot mint its own.

**Test fixtures (`/mock*`, `/sandbox/*`).** Not infrastructure. The client exposes `MockBaseURL` for the decode tests.

## Coverage

| Path | Verbs | Status | Kind | Surface |
| --- | --- | --- | --- | --- |
| `/account/apiSettings` | `GET` | shipped | data source | `porkbun_api_settings` |
| `/account/balance` | `GET` | shipped | data source | `porkbun_account_balance` |
| `/dns/create/{domain}` | `POST` | shipped | resource | `porkbun_dns_record` |
| `/dns/delete/{domain}/{id}` | `POST` | shipped | resource | `porkbun_dns_record` |
| `/dns/edit/{domain}/{id}` | `POST` | shipped | resource | `porkbun_dns_record` |
| `/dns/retrieve/{domain}` | `GET+POST` | shipped | data source | `porkbun_dns_records` |
| `/dns/retrieve/{domain}/{id}` | `GET+POST` | shipped | data source | `porkbun_dns_record` |
| `/dns/scan/{domain}` | `GET` | shipped | data source | `porkbun_dns_scan` |
| `/domain/checkDomain/{domain}` | `POST` | shipped | data source | `porkbun_domain_availability` |
| `/domain/get/{domain}` | `GET` | shipped | data source | `porkbun_domain` |
| `/domain/getNs/{domain}` | `GET+POST` | shipped | resource | `porkbun_domain_nameservers` |
| `/domain/getRegistrationRequirements/{tld}` | `GET` | shipped | data source | `porkbun_tld_registration_requirements` |
| `/domain/listAll` | `GET+POST` | shipped | data source | `porkbun_domains` |
| `/domain/updateNs/{domain}` | `POST` | shipped | resource | `porkbun_domain_nameservers` |
| `/hosting/plans` | `GET` | shipped | data source | `porkbun_hosting_plans` |
| `/ip` | `GET+POST` | shipped | data source | `porkbun_ip` |
| `/marketplace/getAll` | `GET+POST` | shipped | data source | `porkbun_marketplace_listings` |
| `/ping` | `GET+POST` | shipped | client | `Ping` |
| `/pricing/get` | `GET+POST` | shipped | data source | `porkbun_pricing` |
| `/ssl/retrieve/{domain}` | `GET+POST` | shipped | data source | `porkbun_ssl_bundle` |
| `/webhook/eventTypes` | `GET` | shipped | data source | `porkbun_webhook_event_types` |
| `/account/invite` | `POST` | planned | resource | `porkbun_account_invite` |
| `/account/inviteStatus` | `GET` | planned | resource | `porkbun_account_invite` (read) |
| `/dns/createDnssecRecord/{domain}` | `POST` | planned | resource | `porkbun_dnssec_record` (create) |
| `/dns/deleteByNameType/{domain}/{type}/{subdomain}` | `POST` | planned | resource | `porkbun_dns_record_set` (delete) |
| `/dns/deleteDnssecRecord/{domain}/{keytag}` | `POST` | planned | resource | `porkbun_dnssec_record` (delete) |
| `/dns/editByNameType/{domain}/{type}/{subdomain}` | `POST` | planned | resource | `porkbun_dns_record_set` (write) |
| `/dns/getDnssecRecords/{domain}` | `GET+POST` | planned | data source | `porkbun_dnssec_records` + resource read |
| `/dns/import/{domain}` | `POST` | planned | resource | `porkbun_dns_records_import` |
| `/dns/retrieveByNameType/{domain}/{type}/{subdomain}` | `GET+POST` | planned | resource | `porkbun_dns_record_set` (read) |
| `/domain/addUrlForward/{domain}` | `POST` | planned | resource | `porkbun_url_forward` (create) |
| `/domain/create/{domain}` | `POST` | planned | resource | `porkbun_domain` (register; no-op delete) |
| `/domain/createGlue/{domain}/{subdomain}` | `POST` | planned | resource | `porkbun_glue_record` (create) |
| `/domain/deleteGlue/{domain}/{subdomain}` | `POST` | planned | resource | `porkbun_glue_record` (delete) |
| `/domain/deleteUrlForward/{domain}/{id}` | `POST` | planned | resource | `porkbun_url_forward` (delete) |
| `/domain/getContacts/{domain}` | `GET` | planned | resource | `porkbun_domain_contacts` (read) |
| `/domain/getGlue/{domain}` | `GET+POST` | planned | data source | `porkbun_glue_records` + resource read |
| `/domain/getTransfer/{domain}` | `GET` | planned | resource | `porkbun_domain_transfer` (read) |
| `/domain/getUrlForwarding/{domain}` | `GET+POST` | planned | data source | `porkbun_url_forwards` + resource read |
| `/domain/listTransfers` | `GET` | planned | data source | `porkbun_domain_transfers` |
| `/domain/renew/{domain}` | `POST` | planned | resource | `porkbun_domain` (renew) |
| `/domain/transfer/{domain}` | `POST` | planned | resource | `porkbun_domain_transfer` |
| `/domain/updateAutoRenew/{domain}` | `POST` | planned | resource | `porkbun_domain_auto_renew` |
| `/domain/updateContacts/{domain}` | `POST` | planned | resource | `porkbun_domain_contacts` (write) |
| `/domain/updateGlue/{domain}/{subdomain}` | `POST` | planned | resource | `porkbun_glue_record` (update) |
| `/email/setPassword` | `POST` | planned | resource | `porkbun_email_password` |
| `/hosting/create/{domain}` | `POST` | planned | resource | `porkbun_hosting` (create) |
| `/hosting/createWpCredentials/{domain}` | `POST` | planned | resource | `porkbun_hosting_wp_credential` (create) |
| `/hosting/delete/{domain}` | `POST` | planned | resource | `porkbun_hosting` (delete) |
| `/hosting/deleteFile/{domain}` | `POST` | planned | resource | `porkbun_hosting_file` (delete) |
| `/hosting/deleteWpCredentials/{domain}` | `POST` | planned | resource | `porkbun_hosting_wp_credential` (delete) |
| `/hosting/deploy/{domain}` | `POST` | planned | resource | `porkbun_hosting_file` (upload) |
| `/hosting/files/{domain}` | `GET` | planned | data source | `porkbun_hosting_files` + resource read |
| `/hosting/get/{domain}` | `GET` | planned | resource | `porkbun_hosting` (read) |
| `/hosting/getWpCredentials/{domain}` | `GET` | planned | resource | `porkbun_hosting_wp_credential` (read) |
| `/hosting/makeDir/{domain}` | `POST` | planned | resource | `porkbun_hosting_directory` |
| `/webhook/create` | `POST` | planned | resource | `porkbun_webhook` (create) |
| `/webhook/delete` | `POST` | planned | resource | `porkbun_webhook` (delete) |
| `/webhook/deliveries` | `GET` | planned | data source | `porkbun_webhook_deliveries` |
| `/webhook/delivery/{id}` | `GET` | planned | data source | `porkbun_webhook_delivery` |
| `/webhook/get/{id}` | `GET` | planned | resource | `porkbun_webhook` (read) |
| `/webhook/list` | `GET` | planned | data source | `porkbun_webhooks` |
| `/webhook/resend` | `POST` | planned | client | delivery resend helper |
| `/webhook/rotateSecret` | `POST` | planned | resource | `porkbun_webhook` (secret rotation) |
| `/webhook/test` | `POST` | planned | client | porkbun_webhook test event helper |
| `/webhook/update` | `POST` | planned | resource | `porkbun_webhook` (update) |
| `/account/autoTopup` | `GET+POST` | untriaged |  |  |
| `/account/invoice/{orderId}` | `GET` | untriaged |  |  |
| `/account/invoicePdf/{orderId}` | `GET` | untriaged |  |  |
| `/account/invoices` | `GET` | untriaged |  |  |
| `/account/topup` | `POST` | untriaged |  |  |
| `/account/topupCrypto` | `POST` | untriaged |  |  |
| `/account/topupCryptoStatus/{checkoutId}` | `GET` | untriaged |  |  |
| `/account/topupMpp` | `POST` | untriaged |  |  |
| `/account/verifyEmail/confirm` | `POST` | untriaged |  |  |
| `/account/verifyEmail/send` | `POST` | untriaged |  |  |
| `/account/verifyPhone/confirm` | `POST` | untriaged |  |  |
| `/account/verifyPhone/send` | `POST` | untriaged |  |  |
| `/aftermarket/search` | `GET` | untriaged |  |  |
| `/ans/advance/{agentId}` | `POST` | untriaged |  |  |
| `/ans/certificates/{agentId}` | `GET` | untriaged |  |  |
| `/ans/check/{agentId}` | `GET+POST` | untriaged |  |  |
| `/ans/enableDnssec/{agentId}` | `POST` | untriaged |  |  |
| `/ans/get/{agentId}` | `GET+POST` | untriaged |  |  |
| `/ans/listAll` | `GET+POST` | untriaged |  |  |
| `/ans/register` | `POST` | untriaged |  |  |
| `/ans/revoke/{agentId}` | `POST` | untriaged |  |  |
| `/ans/rotateIdentity/{agentId}` | `POST` | untriaged |  |  |
| `/ans/search` | `POST` | untriaged |  |  |
| `/ans/verifyArtifact` | `GET` | untriaged |  |  |
| `/ans/verifyHost/{host}` | `GET` | untriaged |  |  |
| `/ans/verifyManifest` | `GET` | untriaged |  |  |
| `/apikey/claim` | `POST` | untriaged |  |  |
| `/apikey/revoke` | `POST` | untriaged |  |  |
| `/apikey/revokeShare` | `POST` | untriaged |  |  |
| `/apikey/share` | `POST` | untriaged |  |  |
| `/apikey/shares` | `GET+POST` | untriaged |  |  |
| `/closeout/buy/{domain}` | `POST` | untriaged |  |  |
| `/closeout/get/{domain}` | `GET` | untriaged |  |  |
| `/closeout/search` | `GET` | untriaged |  |  |
| `/dns/diff/{domain}/{snapshotId}` | `GET` | untriaged |  |  |
| `/dns/history/{domain}` | `GET` | untriaged |  |  |
| `/dns/preflight/{domain}` | `GET` | untriaged |  |  |
| `/dns/restore/{domain}` | `POST` | untriaged |  |  |
| `/domain/cancelTransfer/{domain}` | `POST` | untriaged |  |  |
| `/domain/checkDomain` | `POST` | untriaged |  |  |
| `/domain/getTransferSetup/{domain}` | `GET` | untriaged |  |  |
| `/domain/prepareTransfer/{domain}` | `POST` | untriaged |  |  |
| `/domain/startTransfer/{domain}` | `POST` | untriaged |  |  |
| `/domain/updateTransferAuthCode/{domain}` | `POST` | untriaged |  |  |
| `/email/addForward/{domain}` | `POST` | untriaged |  |  |
| `/email/createMailbox/{domain}` | `POST` | untriaged |  |  |
| `/email/deleteForward/{domain}` | `POST` | untriaged |  |  |
| `/email/getForwards/{domain}` | `GET+POST` | untriaged |  |  |
| `/email/getMailboxes/{domain}` | `GET+POST` | untriaged |  |  |
| `/email/renewMailbox/{domain}` | `POST` | untriaged |  |  |
| `/email/setupMailbox/{domain}` | `POST` | untriaged |  |  |
| `/hosting/backups/{domain}` | `GET+POST` | untriaged |  |  |
| `/hosting/createBackup/{domain}` | `POST` | untriaged |  |  |
| `/hosting/createStaging/{domain}` | `POST` | untriaged |  |  |
| `/hosting/deleteBackup/{domain}` | `POST` | untriaged |  |  |
| `/hosting/deleteStaging/{domain}` | `POST` | untriaged |  |  |
| `/hosting/getFile/{domain}` | `POST` | untriaged |  |  |
| `/hosting/getStaging/{domain}` | `GET+POST` | untriaged |  |  |
| `/hosting/manifest/{domain}` | `POST` | untriaged |  |  |
| `/hosting/publishManifest/{domain}` | `POST` | untriaged |  |  |
| `/hosting/publishStaging/{domain}` | `POST` | untriaged |  |  |
| `/hosting/reissueSsl/{domain}` | `POST` | untriaged |  |  |
| `/hosting/resetStaging/{domain}` | `POST` | untriaged |  |  |
| `/hosting/restoreBackup/{domain}` | `POST` | untriaged |  |  |
| `/hosting/setPhpVersion/{domain}` | `POST` | untriaged |  |  |
| `/hosting/setSearchVisibility/{domain}` | `POST` | untriaged |  |  |
| `/hosting/setStagingEnvironment/{domain}` | `POST` | untriaged |  |  |
| `/hosting/setStagingGate/{domain}` | `POST` | untriaged |  |  |
| `/hosting/setStagingGuard/{domain}` | `POST` | untriaged |  |  |
| `/hosting/setWordPressVersion/{domain}` | `POST` | untriaged |  |  |
| `/hosting/updateAutoRenew/{domain}` | `POST` | untriaged |  |  |
| `/hosting/wpRequest/{domain}` | `POST` | untriaged |  |  |
| `/hosting/wpUploadMedia/{domain}` | `POST` | untriaged |  |  |
| `/linkinbio/addLink/{domain}` | `POST` | untriaged |  |  |
| `/linkinbio/create/{domain}` | `POST` | untriaged |  |  |
| `/linkinbio/deleteLink/{domain}` | `POST` | untriaged |  |  |
| `/linkinbio/editLink/{domain}` | `POST` | untriaged |  |  |
| `/linkinbio/get/{domain}` | `GET+POST` | untriaged |  |  |
| `/linkinbio/reorderLinks/{domain}` | `POST` | untriaged |  |  |
| `/linkinbio/updateAppearance/{domain}` | `POST` | untriaged |  |  |
| `/linkinbio/updateProfile/{domain}` | `POST` | untriaged |  |  |
| `/linkinbio/updateSettings/{domain}` | `POST` | untriaged |  |  |
| `/linkinbio/updateSocials/{domain}` | `POST` | untriaged |  |  |
| `/apikey/request` | `POST` | out of scope |  | credential bootstrap: provider needs keys to configure |
| `/apikey/retrieve` | `POST` | out of scope |  | credential bootstrap: provider needs keys to configure |
| `/cloudflare/connect` | `POST` | out of scope |  | deferred: Cloudflare connect is not supported by this provider for now |
| `/cloudflare/createRecord/{domain}` | `POST` | out of scope |  | deferred: Cloudflare connect is not supported by this provider for now |
| `/cloudflare/deleteRecord/{domain}/{recordId}` | `POST` | out of scope |  | deferred: Cloudflare connect is not supported by this provider for now |
| `/cloudflare/disconnect` | `POST` | out of scope |  | deferred: Cloudflare connect is not supported by this provider for now |
| `/cloudflare/editRecord/{domain}/{recordId}` | `POST` | out of scope |  | deferred: Cloudflare connect is not supported by this provider for now |
| `/cloudflare/get/{domain}` | `GET` | out of scope |  | deferred: Cloudflare connect is not supported by this provider for now |
| `/cloudflare/getConnection` | `GET` | out of scope |  | deferred: Cloudflare connect is not supported by this provider for now |
| `/cloudflare/getQueue` | `GET` | out of scope |  | deferred: Cloudflare connect is not supported by this provider for now |
| `/cloudflare/getRecords/{domain}` | `GET` | out of scope |  | deferred: Cloudflare connect is not supported by this provider for now |
| `/cloudflare/getZone/{domain}` | `GET` | out of scope |  | deferred: Cloudflare connect is not supported by this provider for now |
| `/cloudflare/getZoneSettings/{domain}` | `GET` | out of scope |  | deferred: Cloudflare connect is not supported by this provider for now |
| `/cloudflare/inventory` | `GET` | out of scope |  | deferred: Cloudflare connect is not supported by this provider for now |
| `/cloudflare/preview/{domain}` | `GET` | out of scope |  | deferred: Cloudflare connect is not supported by this provider for now |
| `/cloudflare/retry/{domain}` | `POST` | out of scope |  | deferred: Cloudflare connect is not supported by this provider for now |
| `/cloudflare/rollback/{domain}` | `POST` | out of scope |  | deferred: Cloudflare connect is not supported by this provider for now |
| `/cloudflare/setProxy/{domain}` | `POST` | out of scope |  | deferred: Cloudflare connect is not supported by this provider for now |
| `/cloudflare/setZoneSettings/{domain}` | `POST` | out of scope |  | deferred: Cloudflare connect is not supported by this provider for now |
| `/mock` | `GET` | out of scope |  | test harness; client exposes MockBaseURL |
| `/mock/{path}` | `GET` | out of scope |  | test harness; client exposes MockBaseURL |
| `/sandbox/reset` | `POST` | out of scope |  | sandbox-only test fixture, not infrastructure |
| `/sandbox/topup` | `POST` | out of scope |  | sandbox-only test fixture, not infrastructure |
| `/sandbox/triggerWebhook` | `POST` | out of scope |  | sandbox-only test fixture, not infrastructure |
