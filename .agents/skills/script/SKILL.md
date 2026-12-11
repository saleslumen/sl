---
name: sl-script
description: Use the public sl CLI for Apps Script projects, content, versions, deployments, and function runs.
---

# Apps Script with `sl`

Use `sl script` for the public Apps Script API. Discover supported commands and flags with `sl script --help`; use the child command's help for the exact request shape. Prefer typed commands, using `sl api script <path>` only when a documented endpoint is not represented by a typed command.

Apps Script supports projects and content, versions, deployments, libraries, and function execution. A run executes the specified function with the supplied parameters; check its process or execution result rather than treating request acceptance as completion. `sl script run` accepts a user or an API key.

Work within the user's authorized scope; ask when the project, target, or effect is unclear. `sl` does not retry requests. After an ambiguous response, inspect state before repeating a write.

## Examples

List projects, inspect one project, and read its draft content:

```sh
sl script projects list --query "support intake" --limit 20 --json
sl script projects list --limit 20 --json
sl script projects get PROJECT_ID --json
sl script content get --project PROJECT_ID --json
sl script versions list --project PROJECT_ID --limit 20 --json
sl script versions create --project PROJECT_ID --description "release note" --json
sl script deployments list --project PROJECT_ID --limit 20 --json
sl script contracts get PROJECT_ID --json
```

JSDoc-derived function contracts are JSON Schema on `inputSchema` and `outputSchema`. Human table output lists top-level input and output property names; use `--json` for the full schema documents.

Replace draft content only when authorized. Use the content guide for `content.json`:

```sh
sl script content update --project PROJECT_ID --input content.json --json
```

Create a deployment only when the user authorized publishing that project version:

```sh
sl script deployments create --project PROJECT_ID --version-number VERSION_NUMBER --deployment-type DEPLOYMENT_TYPE_EXECUTION_API --description "prod" --json
```

Run a function only when the user authorized that execution. `sl script run` accepts a user or an API key and a JSON input file. The body may include `expectedVersionNumber`. When set, Script runs only if the resolved version matches; a mismatch returns `TARGET_CHANGED` and does not execute. Human output shows DONE, VERSION_NUMBER (blank when unresolved, `0` for the draft), RELEASE_ID, and ERROR. `--json` prints the Operation. Version 0 is the mutable draft, not a pinned identity. A supplied idempotency key reaches the function as `ScriptContext.idempotency_key`. Deduplicate on that value. Script does not deduplicate the run.

```sh
sl script run SCRIPT_ID --input input.json --json
```

Check the returned process and list project processes to inspect execution status; an accepted run request does not mean the script finished.

```sh
sl script processes list --project PROJECT_ID --limit 20 --json
```

Read these docs for the API contract:

- [sl CLI](https://developers.saleslumen.com/en-US/sdk/sl.md.txt)
- [Apps Script overview](https://developers.saleslumen.com/en-US/apps-script/guides/overview.md.txt)
- [Manage project content](https://developers.saleslumen.com/en-US/apps-script/guides/manage-content.md.txt)
- [Versions and deployments](https://developers.saleslumen.com/en-US/apps-script/guides/versions-and-deployments.md.txt)
- [Run functions](https://developers.saleslumen.com/en-US/apps-script/guides/run-functions.md.txt)
