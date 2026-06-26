# terraform-provider-googlehome

A Terraform provider that manages **Google Home automations** declaratively, replacing the
Kotlin/Gradle generator in `../google_home_automations`.

## Why this exists, and the honest API situation

There is **no documented, server-side REST API** for creating Google Home automations.
Google's official Home APIs (GA 2025) create automations only through **mobile SDKs**
(Android/iOS) with an interactively signed-in user — not usable from a server, CI, or
Terraform. The only programmatic path is the **undocumented Foyer API**
(`googlehomefoyer-pa.clients6.google.com/$rpc/google.internal.home.foyer.v1.AutomationService/*`),
which is exactly what the old Kotlin app used and what this provider also wraps.

So this provider does not escape that constraint. What it buys you over the Kotlin app:

- **Declarative desired state** with `terraform plan`/`apply` diffing.
- **Idempotent per-automation updates** instead of delete-everything-then-recreate.
- **State tracking** (the Terraform state file) replacing the hand-managed `automations-ids` file.

Because the underlying API is undocumented and the bearer token is short-lived (~1h), treat
this as a personal-use tool, not production infrastructure.

## Layout

```
.
├── main.go                       # provider server entrypoint
├── internal/provider/            # provider config + googlehome_automation resource (typed schema)
├── internal/foyer/               # Foyer API client, typed→YAML encoder, CRUD
│   └── encode_test.go            # golden test: encoder output == ../../indahouse-google-home/*.yml
└── examples/indahouse/           # device model + 88 automations, ported from the Kotlin app to HCL
```

> The encoder golden test reads the sibling `../../indahouse-google-home/*.yml` checkout. If
> you cloned this provider on its own (without that sibling directory), the test **skips** the
> byte-identity check rather than failing.

## Prerequisites

- **Go ≥ 1.25** (see `go.mod`). Check with `go version`.
- **Terraform ≥ 1.0** (or OpenTofu). `dev_overrides` requires ≥ 0.14. Check with `terraform version`.

## Build & install (local, no registry)

```bash
make install          # go install .  → installs to $GOBIN (default ~/go/bin)
make test             # runs the encoder golden tests
```

Use `make install` (not `make build` — that drops the binary in the repo root, where
`dev_overrides` won't find it). Confirm where it landed and that it matches the path you'll put
in `.terraformrc`:

```bash
go env GOBIN GOPATH   # binary is at ${GOBIN:-$GOPATH/bin}/terraform-provider-googlehome
```

Then point Terraform at that directory with a `dev_overrides` CLI config. **Edit
`.terraformrc.example` first** — it hardcodes `/Users/tpreviero/go/bin`; replace it with your
own install dir from the command above.

```bash
cp .terraformrc.example ~/.terraformrc      # or: export TF_CLI_CONFIG_FILE=$PWD/.terraformrc.example
```

With `dev_overrides` active you do **not** run `terraform init` for this provider (Terraform
prints a warning that the override is in effect — that's expected).

## Credentials

Both can be supplied via provider config or environment variables:

| Setting      | Env var             | How to get it |
|--------------|---------------------|---------------|
| `auth_token` | `GOOGLE_AUTH_TOKEN` | Open <https://home.google.com>, sign in, open DevTools → Network, find a request to `googlehomefoyer-pa.clients6.google.com`, copy the `authorization: Bearer …` token (the part after `Bearer `). Expires in ~1h. |
| `house_id`   | `HOUSE_ID`          | In the same DevTools requests, the first element of the JSON request body array is the house/structure id. |

```hcl
provider "googlehome" {
  auth_token = var.google_auth_token   # or omit and set GOOGLE_AUTH_TOKEN
  house_id   = var.house_id            # or omit and set HOUSE_ID
}
```

## Resource: `googlehome_automation`

Starters and actions are typed blocks; the provider renders them into the script-DSL YAML the
Foyer API stores. Each `starter` must set exactly one of `ok_google`/`schedule`; each `action`
exactly one of `on_off`/`delay`.

```hcl
resource "googlehome_automation" "raise_office" {
  name        = "Raise office"
  description = "Raise the office shutter"
  enabled     = true

  starter { ok_google = "alza la tapparella dell'ufficio" }

  action { on_off = { on = false, devices = ["tapparella raise - ufficio"] } }
  action { on_off = { on = true,  devices = ["tapparella lower - ufficio"] } }
  action { delay  = "37s" }
  action { on_off = { on = false, devices = ["tapparella lower - ufficio"] } }
}

# Scheduled starter
resource "googlehome_automation" "neutral_night" {
  name = "Stop all @22.30"
  starter {
    schedule = { at = "22:30", weekdays = ["MON", "TUE", "WED", "THU", "FRI", "SAT", "SUN"] }
  }
  action { on_off = { on = false, devices = ["tapparella raise - ufficio", "tapparella lower - ufficio"] } }
}
```

## The `indahouse` example

`examples/indahouse/` is the full port of the Kotlin generator: a compact device model
(`shutters.tf`) drives `for_each` generation of all 88 automations (`automations.tf`). The
generated set is verified to match the legacy `../../indahouse-google-home/*.yml` files
exactly (names, descriptions, voice phrases, device order, delays).

```bash
cd examples/indahouse
export GOOGLE_AUTH_TOKEN=…   # see Credentials
export HOUSE_ID=…
terraform plan               # shows 88 to add (against an empty state)
terraform apply
```

The example also declares `google_auth_token` and `house_id` Terraform variables
(`variables.tf`), so instead of env vars you can pass `-var` flags or a `*.tfvars` file — e.g.
`terraform apply -var house_id=… -var google_auth_token=…`.

> **Bug fixed vs. the legacy automations:** in the original Kotlin, the per-shutter
> *"alza un po' \<shutter\>"* automations mistakenly used the **lower** action (a copy-paste
> bug), so they actually lowered the shutter. `automations.tf` fixes this — the `🔼🤏` set now
> raises. This is the one intentional deviation from the legacy `indahouse-google-home/*.yml`.

## Read / Update / import — current limitations

- **Update** rewrites an automation's script and re-applies its enabled state via
  `UpsertAutomation` (no destroy/recreate).
- **Read** detects deletion (re-create on next apply) by listing automations and checking the
  id is still present. It does **not** yet diff the remote script body field-by-field — the
  `ListAutomations` response shape still needs mapping to typed fields (Phase 2 follow-up). In
  practice config is treated as the source of truth.
- **Import** (`terraform import googlehome_automation.x <id>`) brings in the id only; the
  typed config must already be present. The next apply rewrites the script to match config.

## Migrating from the Kotlin app

The legacy `automations-ids` file lists ids but not which automation each one is, so a clean
per-resource `terraform import` isn't possible until the List response is mapped. Pragmatic
path for now: delete the old automations (in the Home app or via the old client), then
`terraform apply` the `indahouse` example to recreate all 88 under Terraform management.
