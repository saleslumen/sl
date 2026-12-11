---
name: sl-marketplace
description: Use the public sl CLI to browse Marketplace apps, publish releases, and manage installations and connections.
---

# Marketplace with `sl`

Use `sl marketplace` for Marketplace catalog browse, publisher workflows, installation, and connection operations. Discover the exact command and flags with `sl marketplace --help`. Prefer typed commands; use `sl api marketplace <path>` only for a documented endpoint without a typed command.

Use user OAuth (`sl auth login`) for all `sl marketplace` commands; organization API keys are not supported for Marketplace. `sl` always sends the active profile credential and does not make signed-out API calls. Review the app and its current permission digest before installing. Work within the user's authorized scope; ask when the organization, namespace, app, or effect is unclear.

Installed Marketplace operations run through Apps Script and have no typed `sl` command. Run one with the Script host's raw API command and a JSON body containing the operation key and input:

```sh
sl api script /v1/installations/INSTALLATION_ID:run -X POST --input run.json
```

This call requires user OAuth. `sl` does not retry requests; inspect operation or installation state after an ambiguous response before repeating a write.

## Examples

Browse the public catalog and inspect an app:

```sh
sl marketplace list --limit 20 --json
sl marketplace get APP_ID --json
sl api marketplace /v1/apps:lookup -F slug=my-app --json
sl marketplace publisher-apps list --json
```

Inspect installations and their connections:

```sh
sl marketplace installations list --limit 20 --json
sl marketplace installations get INSTALLATION_ID --json
sl marketplace installation-operations list --installation INSTALLATION_ID --json
sl marketplace operations list --app APP_ID --json
sl marketplace connections list --installation INSTALLATION_ID --json
sl marketplace connections list --installation INSTALLATION_ID --connection-key KEY --json
sl marketplace connections get installations/INSTALLATION_ID/connections/CONNECTION_ID --json
```

`CONNECTION` is `installations/{installation_id}/connections/{connection_id}`. Connection list follows every page and has no `--limit`. `--connection-key` sets the filter `connection_key = "KEY"`.

Operation contracts on apps and installations expose `inputSchema` and `outputSchema` as JSON Schema. Human table output lists top-level input and output property names; use `--json` for the full schema documents.

```sh
sl marketplace connections create --installation INSTALLATION_ID --connection-key KEY --display-name NAME --json
sl marketplace connections update installations/INSTALLATION_ID/connections/CONNECTION_ID --display-name NAME --json
sl marketplace connections delete installations/INSTALLATION_ID/connections/CONNECTION_ID
sl marketplace connections authorize installations/INSTALLATION_ID/connections/CONNECTION_ID --json
sl marketplace connections unbind installations/INSTALLATION_ID/connections/CONNECTION_ID
sl marketplace connections set-api-key installations/INSTALLATION_ID/connections/CONNECTION_ID --api-key-file FILE
```

`set-api-key` reads the key from `--api-key-file` and never prints it. If completion fails, the error names the operation id and connection for `sl marketplace api-key-operations complete OPERATION_ID CONNECTION`.

Review the app's permission digest and request shape before installing it:

```sh
sl marketplace installations create --input install.json --json
```

Publisher workflows use submissions and releases. Check their help and the publishing guide before creating or changing a release:

```sh
sl marketplace submissions --help
sl marketplace releases create --help
sl marketplace submissions list --app APP_ID --json
sl marketplace releases list --app APP_ID --json
```

After the user approves the release details, create the release and submit it for review with the documented request bodies:

```sh
sl marketplace releases create --app APP_ID --input release.json --json
sl marketplace submissions create --app APP_ID --input submission.json --json
```

Read these docs for the API contract:

- [sl CLI](https://developers.saleslumen.com/en-US/sdk/sl.md.txt)
- [Marketplace overview](https://developers.saleslumen.com/en-US/marketplace/guides/overview.md.txt)
- [Publish an app](https://developers.saleslumen.com/en-US/marketplace/guides/publish-an-app.md.txt)
- [Catalog and install](https://developers.saleslumen.com/en-US/marketplace/guides/catalog-and-install.md.txt)
- [Install Marketplace apps with `sl`](https://developers.saleslumen.com/en-US/sdk/sl/install-marketplace-apps.md.txt)
