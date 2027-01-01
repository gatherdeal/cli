# gatherdeal CLI

`gatherdeal` lets you, or an AI agent working for you, read and manage your
GatherDeal business data from a terminal. It reads outlets and opening hours and manages CRM
contacts, tags, contact logs, appointment bookings, and WhatsApp API agents and messages within the
outlets and access you approve. Each invocation operates in one organization.
Use named profiles (`--profile`) for separate organizations.

You log in by approving a code on the GatherDeal approval page in your
browser. The CLI never sees your password.

## Quick start

### Run it yourself

```sh
npm install -g @gatherdeal/cli@latest --ignore-scripts
gatherdeal auth login
gatherdeal outlets list
gatherdeal crm contacts list --limit 10
gatherdeal crm contact-tags list --search VIP --limit 10

# Optional: let your AI agent use it (Claude Code, Codex and others)
gatherdeal skills install --target claude --scope user
gatherdeal skills install --target agents --scope user
```

`auth login` prints an approval page address and a code; open the page,
check the code and approve. Other ways to install are under
[Install](#install).

### Hand it to your AI agent

Paste this prompt into your agent (Claude Code, Codex or another agent):

```text
Install the GatherDeal CLI and its agent skill for me, then help me log in.

1. Install the CLI: npm install -g @gatherdeal/cli@latest --ignore-scripts
   (without npm, follow https://github.com/gatherdeal/cli#install).
2. Check it: gatherdeal version
3. Install the agent skill for yourself, for all my projects:
   - Claude Code: gatherdeal skills install --target claude --scope user
   - Codex or another agent that reads ~/.agents/skills:
     gatherdeal skills install --target agents --scope user
4. Read the usage rules: gatherdeal agent-context
5. Log me in: run gatherdeal auth login --no-wait and show me the approval
   link and code exactly as printed. I approve it myself in my browser; never
   approve it for me and never ask for my password. When I say it is done,
   run gatherdeal auth login --continue, then gatherdeal auth status, and tell
   me which organization, outlets and permissions I granted.
```

## Install

**npm** (Linux, macOS and Windows on x64 and arm64). To pin an exact
version, install it with lifecycle scripts disabled (the packages have none):

```sh
npm install -g @gatherdeal/cli@<version> --ignore-scripts
```

**Release archive.** Download the archive for your platform from the
[releases page](https://github.com/gatherdeal/cli/releases) and put the
`gatherdeal` binary in the documented location:

- Linux and macOS: `~/.local/bin/gatherdeal` (make sure `~/.local/bin` is on
  your `PATH`);
- Windows: `%LOCALAPPDATA%\Programs\gatherdeal\gatherdeal.exe`.

**From source** (Go 1.27.5 or newer):

```sh
go install github.com/gatherdeal/cli/cmd/gatherdeal@<version>
```

### Verify a release

Download the archive, `release.json` and `release.json.sigstore.json` from
the same release. Verify the archive attestation with the GitHub CLI and the
manifest signature with Cosign. Substitute the release version and your
archive's filename in the commands below. The manifest lists the SHA-256
hash and size of each archive, plus the SHA-256 hash of the binary inside it.
Releases also provide a signed `checksums.txt`, and npm packages include
provenance.

```sh
gh attestation verify gatherdeal_<version>_linux_amd64.tar.gz --repo gatherdeal/cli
cosign verify-blob release.json --bundle release.json.sigstore.json \
  --certificate-identity "https://github.com/gatherdeal/cli/.github/workflows/release.yml@refs/tags/v<version>" \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com
```

## Update

The CLI never checks for updates on its own. Every form of `update` is
read-only: it writes no local or remote state.
It only reports installation instructions; there is no `--yes` flag. Ask it:

```sh
gatherdeal update --check                   # is there a newer release? (read-only)
gatherdeal update                           # show how to install the latest release
gatherdeal update --version <version>       # an exact release (pre-releases too)
gatherdeal update --version <version> --allow-downgrade
```

Before it says anything about a release, the CLI verifies that release's
signed `release.json` against the pinned release identity above: the
signature must come from the release workflow at exactly the tag of the
version it describes. A release that fails verification is reported as
`CLI_UPDATE_VERIFY_FAILED` (exit 1) and nothing else.

How you update depends on how you installed; `data.install_method` and
`data.action` in the JSON output say which applies:

| Install | What `gatherdeal update` does |
|---|---|
| npm, global (`npm_global`) | Prints the exact `npm install -g …` command (`action.argv`); exit 9. The CLI never runs npm. |
| npm, project dependency (`npm_local`) | Prints the command and the project directory; exit 9. |
| npx (`npx`) | Nothing to do: `npx @gatherdeal/cli@<version>` runs that version. |
| `go install` (`go_install`) | Prints the `go install …@v<version>` command; exit 9. |
| Release archive in the documented location (`release_binary`) | Prints the verified download URL and SHA-256; exit 9. |
| Anything else (`unknown`, `unwritable`, `dev`) | Prints instructions; exit 9. It never uses `sudo` or changes permissions. |

Every install action's `instructions` end with a reminder to reinstall any
installed agent skill afterwards (see [Install an agent skill](#install-an-agent-skill)).

This version never replaces its own binary. If a server answers
`CLIENT_UPGRADE_REQUIRED` (exit 9), this version is too old for it: run
`gatherdeal update`.

## Log in

```sh
gatherdeal auth login
```

The CLI prints an approval page address and a code, for example:

```
To approve this login, open the approval page on PASSPORT.GATHERDEAL.AI:
    https://passport.gatherdeal.ai/device
and check that it shows this code:
    BCDF-GHJK
```

Open the page, sign in, check that the code matches, then choose the
organization, the outlets, what the access may do and how long it lasts (30,
90, 180 or 365 days, or "never"). The CLI suggests **View only**. Choose
**View and edit** to manage WhatsApp agents or to enable individual CRM write
approval. To run CRM writes, also select **Create and edit contacts**. To send
WhatsApp messages, turn on **Send messages to customers**. Commands outside the
approved permissions return exit 4. Every access also stops working after 30
days without use.
Only approve a code you started yourself; never approve a code someone sent
you.

Useful flags:

| Flag | Meaning |
|---|---|
| `--lifetime 30d\|90d\|180d\|365d\|never` | Suggest a lifetime; you choose the final one on the approval page. |
| `--device-name <label>` | Label shown on the approval page (default: this machine's name). |
| `--credential-store keyring\|file` | Where to keep the credential (see below). Default `keyring`. |
| `--profile <name>` | Keep several logins side by side. |
| `--no-wait` / `--continue` | Two-step login for AI agents: `--no-wait` prints the code in the JSON output and returns (exit 9); after approval, `--continue` stores the credential. |

Logging in again renews the access: the new access is stored and the old one
is revoked.

## Check and end the access

```sh
gatherdeal auth status   # organization, outlets, permissions, expiry, server
gatherdeal auth logout   # revoke on the server, then delete locally
```

`auth status` shows only a hint of the token (for example `gd_dat_…a1b2`),
never the token itself. You can also see and revoke accesses on the approval
site under Security › Sessions & devices.

A successful `auth logout` reports `data.logged_in: false` for the local
profile. The `revoked` and `credential_deleted` fields report the actions taken.

## Uninstall

`gatherdeal uninstall` removes everything the CLI keeps on this machine.
Look at the plan first; it changes nothing:

```sh
gatherdeal uninstall            # show the plan (exit 9; --dry-run: exit 0)
gatherdeal uninstall --yes      # carry it out
```

With `--yes` it, in this order:

1. revokes the access of every profile on its server, then deletes the
   profile and its credential (OS keyring entry or credential file);
2. deletes the agent skill directories `skills install` wrote, and
   `~/.claude/skills/gatherdeal` and `~/.agents/skills/gatherdeal`, but only
   a directory that holds exactly the generated skill (its `SKILL.md` and
   `references/<app>.md`, no other files and no symlinks). Any other
   directory is skipped and reported, never deleted;
3. deletes the config directory (`$XDG_CONFIG_HOME/gatherdeal`,
   `~/.config/gatherdeal` or `%APPDATA%\gatherdeal`). Files the CLI did not
   create stay, and so does the directory then.

Revocation fails closed: if an access cannot be revoked (for example the
server is unreachable), uninstall stops before deleting that profile and
everything after it, reports the access as still valid and exits non-zero
with `CLI_REVOKE_FAILED`. Run it again later, or revoke the access at
passport › Security › Sessions & devices and run
`gatherdeal uninstall --yes --local-only`, which contacts no server, deletes
the local state anyway and lists the accesses that stay valid
(`data.accesses_still_valid`). A profile without a credential, or an access
the server already reports revoked or expired, counts as revoked.
`GATHERDEAL_TOKEN` is never revoked.

The output reports every step in `data.profiles` (`revoke` and `delete`),
`data.skills` and `data.config_dir`, each with a `status`: `planned`,
`revoked`, `already_inactive`, `no_credential`, `deleted`, `kept`, `skipped`
(with a `reason`), `absent`, `failed` or `not_attempted`. A local step that
fails stops the run with `CLI_UNINSTALL_INCOMPLETE`.

The CLI never deletes its own executable. Remove it last, as `data.binary`
says for your install:

| Install | Remove the binary |
|---|---|
| npm, global | `npm uninstall -g @gatherdeal/cli` |
| Release archive | Delete `~/.local/bin/gatherdeal` or `%LOCALAPPDATA%\Programs\gatherdeal\gatherdeal.exe`. |
| `go install` | Delete `gatherdeal` from `$(go env GOPATH)/bin` (or `GOBIN`). |

## Opening hours

```sh
gatherdeal outlets opening-days get <outlet-id> --from 2027-01-01 --to 2027-01-31
gatherdeal organizations opening-days get <organization-id> --from 2027-01-01 --to 2027-01-31
```

Each date of the range (at most 62 days) comes back with its opening times.
An outlet's special day goes before the organization's, and both go before the
weekly hours.
`gatherdeal auth status` shows the organization id.

## CRM contacts, tags and logs

App API commands follow `gatherdeal <app> <resource> <verb>`. CRM contacts
live under `crm`; `auth`, `commands`, `agent-context`, `skills`, `update`, `uninstall` and `version`
stay top-level, as do the `outlets` and `organizations` commands. Use `gatherdeal --help`, `gatherdeal crm --help`, or
`gatherdeal crm contacts --help` to explore each level. The `commands` JSON
includes an `app` field for API commands, and `gatherdeal commands crm contacts`
limits it to one resource (see [Command catalog](#command-catalog)).

```sh
gatherdeal crm contacts list --search ali --page 1 --page-size 20
gatherdeal crm contacts list --search ali --after <next_cursor>
gatherdeal crm contact-tags list --search VIP --fields id,name
gatherdeal crm contacts list --tag VIP --limit 500
gatherdeal crm contacts list --tag VIP --all
gatherdeal crm contacts list --sort -create_at --limit 50
gatherdeal crm contacts get <contact-id> --with-emails --with-tags
```

`--sort` takes one or more comma-separated fields. A field sorts ascending;
prefix it with `-` to sort descending, for example `--sort -create_at,name`.
Each list command's `--help` names the fields it can sort by.

Use `--dry-run` on `crm contacts list` to preview the selection, walk limit and output fields without reading any contacts.

`crm contacts list` returns one page. `meta.page_info` carries the API's page
fields: `page_size`, `has_next_page`, `has_prev_page`, and when present
`next_cursor`, `prev_cursor`, `page`, `total_items` and `total_pages`. Get
the next page with `--page N` or, cheaper and past the page-number depth
limit, with `--after <next_cursor>` and otherwise unchanged flags. Stop when
`has_next_page` is `false`, not on a short or empty page. `--total exact`
or `--total none` asks for, or skips, the row count (by default it is
counted with page numbers and not with cursors).

`--all` walks forward through every page with cursors (100 contacts per
request unless `--page-size` is given; `--after` resumes a walk) and returns
all contacts in one `data` array. `--limit N` (1 to 10,000) returns at most N
contacts, following cursors across pages as needed; it walks on its own and
caps `--all` when both are given. Without `--limit`, `--all` stops at the
hard cap of 10,000 contacts. A walk that stops at its cap sets
`meta.page_info.has_next_page` to `true` if more exist. Each request uses
the smaller of the page size and remaining allowance. At a page boundary,
`meta.page_info.next_cursor` is the server's last next cursor; resume with
`--limit N --after <next_cursor>` (or `--all --after <next_cursor>`) and the
same filters and sort. Walks cannot be combined with `--page` or `--total`.
If the server ignores the requested size and the cap cuts a page, the
result contains only N contacts and omits next_cursor: the server cursor
would skip unseen rows. Such a result cannot be resumed safely; restart
the traversal instead of guessing a cursor.
A walk allows at most N + 8 page requests (10,008 for an uncapped `--all`).
This bounds empty pages even with advancing cursors; exceeding the budget
fails with `CLI_PROTOCOL_ERROR` (exit 1), returning no contacts. **The walk is a live
traversal, not a snapshot:** contacts created, changed or deleted while it
runs may be missed or returned out of order. If a page fails, the command
fails and returns no contacts.

`crm contacts list` and `crm contacts get` accept `--outlet <id>` to read from one of
the approved outlets, and `--with-phones`, `--with-emails` and `--with-tags` to
include those details. A contact outside your approved outlets is reported as
not found.

Use `--contact-id` to list notes for one contact. CRM writes use `--yes` to
execute or `--dry-run` to preview the request.

```sh
gatherdeal crm contact-logs list --contact-id <contact-id> --limit 20
gatherdeal crm contacts create --input '{"kind":"personal","name":"Amina"}' --yes
gatherdeal crm contacts update <contact-id> --input '{"remark":"Met at the launch"}' --yes
gatherdeal crm contact-tags create --input '{"name":"VIP"}' --yes
gatherdeal crm contact-tag-assignments add <contact-id> <tag-id> --yes
gatherdeal crm contact-tag-assignments remove <contact-id> <tag-id> --yes
gatherdeal crm contact-logs create --input '{"contact_id":"<contact-id>","content":"Called to follow up"}' --yes
```

Contact updates accept `name`, `phone`, `email`, `remark` and
`preferred_language`. Tag assignment and removal require `crm.contact.write`
and take both IDs in the order shown above.

`crm contact-tags list` requires `crm.contact.read` or `crm.contact_tag.read`.
`crm contact-tags create` and `crm contact-tags batch-create` require
`crm.contact_tag.write`. Each created tag has an ID.
`CRM_CONTACT_TAG_ALREADY_EXISTS` means the name is taken.

Contact, contact-log and tag creation generate an idempotency key and
report it in `meta.write.idempotency_key`. When retrying the same request,
pass its original key with `--idempotency-key`. Tag assignment and removal
take no key, and a late repeat can undo a newer change: read the contact's
tags (`crm contacts get <contact-id> --with-tags`) before repeating one.

### Batch writes

Batch commands write many records from a file:

| Command | One item |
| --- | --- |
| `gatherdeal crm contacts batch-create` | a contact, as for `contacts create` (no profile image) |
| `gatherdeal crm contact-logs batch-create` | `{"contact_id":"…","content":"…"}` (no attachments) |
| `gatherdeal crm contact-tags batch-create` | `{"name":"…","description":"…"}` |
| `gatherdeal crm contact-tag-assignments batch-add` | `{"contact_id":"…","tag_id":"…"}` |
| `gatherdeal crm contact-tag-assignments batch-remove` | `{"contact_id":"…","tag_id":"…"}` |

```sh
gatherdeal crm contact-tag-assignments batch-add --outlet <outlet-id> --file tags.jsonl --dry-run
gatherdeal crm contact-tag-assignments batch-add --outlet <outlet-id> --file tags.jsonl --yes
jq -c '.[]' contacts.json | gatherdeal crm contacts batch-create --file - --yes
```

`--file` reads JSON Lines (one item per line) or one JSON array of items;
`-` reads standard input. Every item is checked against the operation's
schema before anything is sent. The items are sent in input order in
chunks of the operation's limit (100 for these commands). **Each chunk is
atomic: all of its items are written or none is. Chunks are independent,
so a batch of more than one chunk can end partly written.**

Chunk `n` (from 0) is sent with the idempotency key `<key>.<n>`, where
`<key>` is `--idempotency-key` or a generated key reported in
`meta.write.idempotency_key` and on stderr. A chunk is sent at most three
times, always unchanged and with the same key: after a network error, a
timeout or a server error, and after a rate limit (429). Before a resend it
waits for at least the server's hint (`Retry-After` or the problem's
`retry_after_ms`) plus a random spread. A hint above 10 seconds is not waited
out: the chunk ends at once. A rate-limited chunk is also not resent later
than 15 seconds after its first send. A chunk still rate limited when the
resends end is uncommitted, and a rate limit marked `retryable: false` is not
resent. Any other refusal ends the chunk at once. Every chunk is sent
even when an earlier one fails; `--stop-on-error` stops after the first
chunk that does not commit and leaves the rest unsent and uncommitted.
`--dry-run` prints each chunk's key and request body without sending
anything.

`data` holds one entry per input item, `{index, state, data?, problem?}`:

| `state` | Meaning |
| --- | --- |
| `succeeded` | Written; `data` is the item's result, such as `{"id":"…"}` or `{"outcome":"added"}` |
| `errored` | Its chunk was rejected (`BATCH_REJECTED`) because of this item; `problem` says why |
| `uncommitted` | Not written: its chunk was rejected for another item, refused or stayed rate limited, or was not sent (`--stop-on-error`) |
| `unknown` | May have been written: the server's answer was lost or unclear |

Print one line per item with `--jq '.[]'`. The command exits 0 only when
every item succeeded. When some chunks committed and others did not, it
fails with `CLI_BATCH_INCOMPLETE` (exit 10); when nothing committed, it
fails with the first chunk's error, for example `BATCH_REJECTED` (exit 6).
`error.details` counts the states and lists each chunk's index range, key,
state, attempts and error. Items left `uncommitted` are never resent
automatically: fix or drop the errored items and send the rest as a new
batch with a new key.

Any `unknown` item makes the command fail with `CLI_WRITE_OUTCOME_UNKNOWN`
(exit 8). Rerun it with the same `--file`, unedited, and the same
`--idempotency-key`: committed chunks replay their results and unknown
chunks resolve. Or check the records with a read command. The CLI keeps no
record of a batch between runs.

When the server answers `IDEMPOTENCY_KEY_CONFLICT`, the key was already
used with a different input and nothing was written for this one. The
chunk's items stay `unknown`, each with that problem, because the earlier
run under the key may have written them. If every unknown chunk is such a
conflict, the command fails with `IDEMPOTENCY_KEY_CONFLICT` (exit 6, as for
a single write) instead of `CLI_WRITE_OUTCOME_UNKNOWN`. To finish the
earlier run, resend its original file, unedited, with that key; for a new
import, use a new `--idempotency-key`.

## Leads

Reading leads requires `crm.lead.read`; changing them requires `crm.lead.write`.
`crm leads list` covers the permitted outlets and filters by `--status`,
`--invalid-reason`, `--resolution`, `--owner-id`, `--is-unassigned`,
`--outlet-id`, `--contact-id` and `--source-definition-id`.

```sh
gatherdeal crm leads list --status new --is-unassigned
gatherdeal crm leads get <lead-id>
gatherdeal crm leads claim <lead-id> --yes
gatherdeal crm leads update <lead-id> --input '{"status":"qualified"}' --yes
gatherdeal crm leads resolve-contact <lead-id> --input '{"link":{"contact_id":"<contact-id>"}}' --yes
gatherdeal crm leads convert <lead-id> --input '{"name":"Website enquiry","pipeline_id":"<pipeline-id>","stage_id":"<stage-id>"}' --yes
```

To change leads, choose **View and edit** at login and add `crm.lead.write`
under **Allow more**; **View and edit** alone does not include it.

`leads get` and `leads list` show a linked contact's ID, name and phone only
with `crm.contact.read`, and the linked deal only with `crm.deal.read`.
`resolve-contact` with `link` also needs `crm.contact.read`, and with `create`
also needs `crm.contact.write`.

`convert` creates a deal for a qualified lead, or returns the deal the lead
already has. It also requires `crm.deal.read` and `crm.deal.write`, so add
`crm.deal.write` too; creating the deal also needs read access to the lead's
contact.

## Duplicate contacts and account links

`crm contact-duplicates get` shows one duplicate candidate.
`crm contact-link-conflicts list` shows customer accounts without a contact that
wait for a decision (`crm.contact_merge.read`).
`crm contact-link-conflicts resolve` and `crm contacts unlink-account` require
`crm.contact_merge.write`; unlinking needs a reason:

```sh
gatherdeal crm contacts unlink-account <contact-id> --input '{"reason":"Wrong person"}' --yes
```

## Read sales pipelines and deals

Deal reads require `crm.deal.read`. Listing sales pipelines requires
`crm.deal.read` or `crm.sales_pipeline.read`. Use `--search` to match names
and `--outlet` on deal reads to select one approved outlet.

```sh
gatherdeal crm sales-pipelines list --with-stages
gatherdeal crm deals list --pipeline-id <pipeline-id> --stage-id <stage-id>
gatherdeal crm deals get <deal-id>
gatherdeal crm deal-contacts list <deal-id>
```

`deals get` and `deals list` show a deal's outcome (open, won or lost) and,
when set, its amount, expected close date, lost reason, close time, owner and
outlet. The amount is a decimal string in the deal's `currency`.
`deal-contacts list` shows the contacts linked to a deal that the access may
read; it requires `crm.deal.read` and `crm.contact.read`.

If a pipeline has more than 50 stages, `--with-stages` returns HTTP 422
(`CRM_SALES_PIPELINE_STAGE_LIMIT`). Omit the flag to read the pipeline list.

## Create and update deals

These commands require `crm.deal.write`. Creation needs a pipeline and one of
its stages; CRM names the deal and returns its `id`. Name the deal's outlet
with `--outlet` or `outlet_id` in the input; if you give both, they must not
differ. With neither, the deal belongs to the access's only deal-write outlet
(otherwise `CRM_DEAL_OUTLET_REQUIRED`). Creation uses an idempotency key like
the other CRM creates.

```sh
gatherdeal crm deals create --outlet <outlet-id> --input '{"pipeline_id":"<pipeline-id>","stage_id":"<stage-id>","priority":"high"}' --yes
gatherdeal crm deals get <deal-id> --jq .revision
gatherdeal crm deals update <deal-id> --input '{"stage_id":"<stage-id>"}' --if-match '<revision>' --yes
gatherdeal crm deals update <deal-id> --input '{"remark":null,"type":"existing"}' --if-match '<revision>' --yes
```

Updates require `--if-match` with the deal's `revision` from the latest
`deals get`, passed unchanged. The value includes its own double quotes, so
wrap it in single quotes for the shell as shown. Each successful change
returns the next `revision`. If the deal changed in between, the command
fails with `PRECONDITION_FAILED` (HTTP 412, exit 6); read the deal again
before deciding whether to repeat the change. Updates accept `stage_id`,
`priority`, `type` and `remark`; an omitted member stays unchanged and `null`
clears it. `stage_id` moves the deal to another stage of its own pipeline.

## Appointments

Use `gatherdeal commands appointment` to list the commands. An access needs one
of the listed permissions for each command:

| Command (`gatherdeal appointment …`) | What it does | Permission |
|---|---|---|
| `offerings list/get`, `offering-categories list/get`, `resources list/get` | Services, their categories, and staff, rooms and equipment | `appointment.booking.read`, `appointment.schedule.read`, or `appointment.offering.read`, `appointment.offering_category.read` or `appointment.resource.read` for that kind of record |
| `availability get`, `effective-weeks get` | Free times, and the opening hours of a week | `appointment.availability.read`, `appointment.booking.read` or `appointment.schedule.read` |
| `settings get` | The booking rules in effect | `appointment.settings.read` or `appointment.booking.read` |
| `bookings list/get` | Bookings | `appointment.booking.read` |
| `bookings create`, `reschedule`, `cancel` and their `preview-*` commands | Create, move and cancel bookings | `appointment.booking.write` |
| `bookings record`, `preview-record` | Record an appointment that already took place | `appointment.booking.administer` |

To create, move or cancel bookings, choose **View and edit** at login, turn on
**Send messages to customers** and select **Create and manage bookings**. To record
past appointments, choose **View and edit** and select **Administer
bookings**. If a permission is not on the approval page, ask your organization
administrator.

```sh
gatherdeal appointment offerings list --fields id,name
gatherdeal appointment availability get --offering-id <offering-id> \
  --from-date 2027-01-05 --until-date 2027-01-09 --duration-minutes 60 --place-count 1
gatherdeal appointment bookings list --status confirmed --status pending --limit 50
gatherdeal appointment bookings get <booking-id> --with-allocations
```

### Create, move and cancel bookings

**Customers may be sent a message** when a booking is created, moved or
cancelled. The preview lists the messages that will be queued.

Each of these commands takes only your own inputs, shows the server's preview
on stderr and asks before it writes. Without a terminal it writes only with
`--send`; `--dry-run` stops after the preview.

```sh
gatherdeal appointment bookings create --input booking.json
gatherdeal appointment bookings reschedule <booking-id> --input move.json
gatherdeal appointment bookings cancel <booking-id> \
  --input '{"requested_by":"customer","reason":"Cannot make it"}'
```

`booking.json`, with an example service and time:

```json
{"contact_id":"11111111-1111-4111-8111-111111111111","places":[{"quantity":1}],
 "destination":{"kind":"on_demand","offering_id":"22222222-2222-4222-8222-222222222222",
                "start_at":"2027-01-05T10:00:00+08:00","duration_minutes":60}}
```

`move.json` has the new `destination` in the same form and `requested_by`
(`customer` or `business`).

### Record a past appointment

Recording takes two steps. Put the appointment in `visit.json`:

```json
{"contact_id":"11111111-1111-4111-8111-111111111111","places":[{"quantity":1}],
 "destination":{"kind":"on_demand","offering_id":"22222222-2222-4222-8222-222222222222",
                "start_at":"2026-12-01T10:00:00+08:00","duration_minutes":60,
                "is_staff_unknown":true}}
```

`is_staff_unknown` records that nobody knows who served. When you do know,
leave it out and name the staff in `destination.choices`.

```sh
gatherdeal appointment bookings preview-record --input visit.json --jq .write_inputs.accepted_terms
```

Copy the file to `record.json` and add what it printed as `accepted_terms`, with
`outcome` (`attended` or `no_show`) and a `note` saying why it is recorded
afterwards. Then record it:

```sh
gatherdeal appointment bookings record --input record.json --yes
```

## Stream CRM events

```sh
gatherdeal crm events subscribe \
  --types crm.contact.created,crm.contact.updated,crm.contact.deleted,crm.contact.merged \
  --max-events 10
```

Select all lifecycle types for each entity you want to follow:

- contacts: `crm.contact.created`, `crm.contact.updated`,
  `crm.contact.deleted` and `crm.contact.merged`
- deals: `crm.deal.created`, `crm.deal.updated` and `crm.deal.deleted`
- segment memberships: `crm.segment_membership.created`,
  `crm.segment_membership.updated` and `crm.segment_membership.deleted`

Pass a comma-separated list or repeat `--types`. Contact events and
snapshots require `crm.contact.read` or `crm.contact_snapshot.read`. Deal
events and snapshots require `crm.deal.read` or `crm.deal_snapshot.read`.

Each stdout line is a JSON object with `frame`, `cursor`, and `event`.
A `checkpoint` has `"event":null`. A `data` frame carries the typed event
envelope, including its `id`, `type`, `timestamp`, `organization_id`, and
`data`. Only data frames count toward `--max-events`. Omit the limit or set
it to zero to keep streaming until Ctrl-C or a terminal failure.

Delivery is at least once. Deduplicate by `event.id` and save the cursor
after processing each line. The CLI resumes automatically after a transient
disconnect. To resume in a new invocation, pass `--cursor <cursor>` with the
same event types, credential, and outlet selection. The replay window is 72
hours.

To bootstrap or recover from `FEED_RESYNC_REQUIRED`, open the stream without
`--cursor` and wait for its opening checkpoint. While keeping the stream open,
read the appropriate pages with `crm contact-snapshots list` and
`crm deal-snapshots list`. Buffer events after the checkpoint and reconcile by
entity revision after loading the snapshots. Ctrl-C exits successfully.
Terminal failures, including `FEED_RESYNC_REQUIRED`, HTTP 403, and a failed
stdout write, exit nonzero and report the error on stderr.

## Read outlets

```sh
gatherdeal outlets list --all
gatherdeal outlets list --code HQ --with-owner --with-organization
gatherdeal outlets get HQ
gatherdeal outlets get <outlet-id>
```

`outlets list` reads the authorized outlets through the identity API's outlet
list. It supports the same bounded pagination as CRM, plus repeatable
`--id` and `--code` filters, `--name`, `--search`, `--is-master` and `--sort`.
`--is-master=false` selects non-master outlets.

`outlets get` reads one outlet by UUID. A code is first looked up with the
outlet list's exact code selector. `--with-owner` and `--with-organization`
add those details. An absent or out-of-scope outlet returns
`IDENTITY_OUTLET_NOT_FOUND` for a UUID and `CLI_OUTLET_NOT_FOUND` for a code
(exit 5 for both).
Keep the same profile; never retry a denial or not-found in another organization.

## Files

```sh
gatherdeal storage files upload ./report.pdf --yes
gatherdeal storage files download <file-id> --output ./report.pdf
gatherdeal storage files read --input '{"items":[{"file_id":"<file-id>"}]}'
```

`upload` sends a file of at most 200 MiB, waits until it is ready and prints its
`file_id`. Uploaded files cannot be deleted and count against the storage quota.
`upload -` reads standard input and needs `--filename`; `download --output -`
writes the file to standard output. Upload needs `storage.file.upload` and
`storage.file.read`; download needs `storage.file.read`.

## WhatsApp API

Use `gatherdeal commands whatsapp` to find broadcast, recipient,
suppression, chat and message-template commands. For example,
`gatherdeal whatsapp broadcasts recipients list <broadcast-id> --limit 20`
lists recipients. Use `whatsapp broadcasts recipients remove` to remove a
recipient and `whatsapp broadcast-suppressions delete <suppression-id>` to remove
a suppression. Use `whatsapp broadcast-suppressions create --to <number>`
with an optional `--note` to add one number and return its suppression ID.
For several numbers, use `whatsapp broadcast-suppressions batch-create --file
<items.jsonl>` with `to` and optional `note` in each item.
Write commands accept `--dry-run`. Starting or resuming a broadcast requires
`--send`. Resume now sends an idempotency key automatically and no longer
fails for a missing key. You can supply `--idempotency-key`.

### WhatsApp agents and messages

These commands manage WhatsApp API agents. They do not create messaging inbox
channels; those are a separate system. Registered agents consume paid quota
slots. Deleting an agent unlinks its device and releases
its slot asynchronously.

```sh
gatherdeal whatsapp agents list --all
gatherdeal whatsapp agents get <agent-id>
gatherdeal whatsapp agents create --outlet <outlet-id-or-code> --phone +60123456789 --yes --no-wait
gatherdeal whatsapp agents pairing get <agent-id>
gatherdeal whatsapp agents update <agent-id> --input update.json --if-match '<revision>' --yes
gatherdeal whatsapp agents delete <agent-id> --yes
gatherdeal whatsapp messages list --agent <agent-id> --limit 100
gatherdeal whatsapp messages get <message-id>
gatherdeal whatsapp messages create --input message.json --send
```

Create creates the agent, then reads its pairing and returns the
instructions under `data.action`, the agent ID, `expires_at`, `pairing_url`
and an optional `pairing_code` formatted XXXX-XXXX. If that read fails, the
agent still exists: the result carries `data.agent_id`, and
`agents pairing get` reads the instructions. With `--no-wait` it returns
immediately, exit 9 while pending. Otherwise it waits at most five minutes or
until expiry. `agents pairing get` checks once:
pending → 9, connected → 0, expired/failed → 6. A bounded wait that ends while
still pending returns the same instructions and exit 9. It never requests a
replacement code. The QR code refreshes on the pairing page.

The page URL uses the passport origin from discovery and the organization code
from the profile: `/whatsapp/pairing/<agent_id>?org=<code>`. Missing context
stops creation before dispatch; log in to establish the profile. Environment
tokens have no cached profile binding.

An update takes `--if-match` with the agent's `revision` from the latest
`agents get`, passed unchanged with its double quotes. Set `outlet_id` to a
UUID or null to remove the assignment. Set `is_group_inbox_enabled` to true
or false to keep or discard group messages, or null to inherit the outlet
or organization setting. Either change updates the revision. If the agent changed in
between, the update fails with `PRECONDITION_FAILED` (exit 6). For example:

```json
{"outlet_id":"55555555-5555-4555-8555-555555555555"}
```

`whatsapp message-templates replace` sends the complete template. Each
variant carries an `id`: an existing variant's ID keeps it, a new UUID you
generate adds one, and variants left out are removed. Template creation takes
an idempotency key like the other creates.

A new text or template message takes `agent_id` and `to` for a phone send,
or `chat_id` for a direct or group chat. With `chat_id`, omit `to`, `strategy`
and `reply_to_id`. A group message can have no `to` field.
Replies, reactions, edits and revocations also work in groups.
**Breaking:** Message operation refusals no longer use `group_chat`.
Handle `not_member` and `announce_only` instead.

A reply can use
`reply_to_id` for its chat, and a reaction, edit, or revoke uses its payload’s
`target_id`. For example, this body sends a new text message.

```json
{"agent_id":"55555555-5555-5555-5555-555555555555","to":"+60123456789","type":"text","text":{"body":"Hello"}}
```

Message status describes runtime acceptance, not recipient delivery.
`--input` accepts inline JSON (starting with `{` or `[` after whitespace), a file path, or `-` for stdin. Writes accept `--dry-run` for a validated
preview without dispatch. Configuration writes require `--yes`; message
creation requires `--send` and the `whatsapp.message.send` permission.
Agent, message, group request and template creation accept `--idempotency-key`.
Keys must match `^[A-Za-z0-9._:-]{8,128}$` and may
not contain a credential, even within a longer key or with different casing.
When the key is omitted the CLI generates one and reports it in
`meta.write`. Before dispatch with a generated key, the CLI prints an invocation
ID on stderr and saves the key in `write-<invocation_id>.json` in the CLI config
directory. If the process stops before printing its result, recover
`idempotency_key` from that file. The file contains only the format version
and key. It stays until you remove it or uninstall. After reconciling an
uncertain outcome, pass that same key with `--idempotency-key` for a deliberate
retry of the same request. Preserve caller-supplied keys yourself. `CLI_WRITE_OUTCOME_UNKNOWN` (exit 8) means the
write may have succeeded: reconcile before retrying. There are no automatic
write retries.

Paginated record lists support `--all`, `--limit`, and `--after`. Keep the same
profile, outlet, and filters when continuing a list.

### Send files

Add `--file` to send an image, video, audio or document; the CLI uploads it,
waits until it is ready and sends the message:

```sh
gatherdeal whatsapp messages create --send \
  --input '{"chat_id":"<chat-id>","type":"document"}' --file ./report.pdf
cat a.png | gatherdeal whatsapp messages create --send \
  --input '{"chat_id":"<chat-id>","type":"image"}' --file - --filename a.png
```

`type` selects where the file goes, so leave `file_id` out; add `caption` or a
document's `file_name` under the member of that name. For a phone send, give
`agent_id` and `to` instead of `chat_id`. `-` reads standard input and needs
`--filename`; it cannot be combined with `--input -`. Besides
`whatsapp.message.send`, the access needs `storage.file.upload` and
`storage.file.read`. `--dry-run` uploads nothing.

The file goes to `--outlet`, which must then be the agent's outlet. Without it
the file belongs to the organization, which needs `storage.file.upload` for
every outlet.

If the command fails, run it again with the same file and `--idempotency-key`:
the file is not uploaded twice.

### WhatsApp groups

**Breaking:** Chat lists now include groups. Group chats have no phone number.
Scripts must allow for a missing phone number. Group messages now appear
alongside direct messages.
Check `group.inbox` on a group chat for the effective setting and its source.
Listing members requires `whatsapp.chat.read`. To preview or change groups,
choose **View and edit** at login and turn on **Send messages to customers**,
which includes `whatsapp.chat.write`. Login suggests **View only** by default.
Either permission lets you read a request.

```sh
gatherdeal whatsapp chats list --agent-id <agent-id>
gatherdeal whatsapp chats members list <chat-id> --all
gatherdeal whatsapp group-requests preview-create --agent <agent-id> --name Team --member +60123456789
gatherdeal whatsapp group-requests create --agent <agent-id> --name Team --member +60123456789 --member +60123456780
gatherdeal whatsapp group-requests create --chat <chat-id> --member +60123456789
gatherdeal whatsapp group-requests create --chat <chat-id> --name "Sales team"
gatherdeal whatsapp group-requests get <request-id>
```

Supply 1 to 20 distinct numbers in E.164 format, excluding the agent's
number. Names take 1 to 25 characters. You can also use `--input` alone.

```sh
gatherdeal whatsapp group-requests create --input '{"type":"rename","rename":{"chat_id":"<chat-id>","name":"Sales"}}' --dry-run
```

Create shows the operation, agent, current and requested names where
applicable, and every number. It marks opted-out numbers that will be
skipped. Check the preview before confirming. Use `--dry-run` to stop
after the preview. Scripts need `--yes`. If the members or their opt-out
status change between preview and write, `REVIEW_CHANGED` stops the write.
A change to the group name does not trigger this check.

Create waits up to five minutes. Use `--no-wait` to return the receipt
immediately. While pending (exit 9), use `group-requests get` with
`data.id`. Check each entry in `data.members` even when `data.status` is
`completed`. A member can still be `not_added`. A failed request changes
nothing (create exits 6). For `unknown` (create exits 8), the group may
already exist or the change may be complete. **Check the WhatsApp app
before trying again.** A new key can create a duplicate group.

### Read WhatsApp chats

`whatsapp chats list` and `whatsapp chat-messages list` require
`--agent-id <uuid>`. Use `gatherdeal whatsapp agents list` to find the agent ID.

`gatherdeal whatsapp chat-messages list --agent-id <uuid> --after-rev 0 --count 100`
polls the agent's chat messages from the beginning. `--count` sets the maximum
messages per poll (default 100). The `data` object contains `messages`,
`after_rev`, and `has_more`. Save `data.after_rev` and pass it to `--after-rev`
on the next poll with the same agent and outlet. Poll again immediately while
`data.has_more` is true. Use `--jq '.messages[]'` to select individual messages.

Agent creation accepts an outlet UUID or code with `--outlet`. An offline preview shows the unresolved code in `outlet_code`. Execution
resolves it through the authorized outlets list and uses that UUID for
the request body, outlet selection and pairing
polls. A missing or out-of-scope code stops creation with exit 5. JSON input
`outlet_id` remains a UUID; when combined with `--outlet`, both must resolve to
the same outlet.
Custom discovery must advertise identity and WhatsApp; the CLI never guesses
missing paths.

## AI agent changesets

Create drafts through the Agentic API. The server must advertise the Agentic
API for these commands to run. GatherDeal servers advertise it starting with
0.11.0.

Use `gatherdeal commands agentic agent-changesets` to list the commands.
Pass the changeset ID and its current revision to `publish`, `resume-publish`
or `discard`. Use `rollback` with the ID of the published changeset.

```sh
gatherdeal agentic agent-changesets publish <id> --input '{"expected_revision":3}' --dry-run
```

All four commands require `--yes` to execute. If you retry the same publish,
resume-publish or rollback after reconciling its outcome, reuse the original input
and `--idempotency-key` from `meta.write.idempotency_key`. Discard uses the
revision in its input.

Command help lists individual permissions that may be required, for example
to delete AI agent configuration or to publish a changeset. If the CLI names
a missing permission, run `gatherdeal auth login` again and grant it on the
approval page. If the permission is unavailable there, ask your organization
administrator to grant it.

## Output

Commands with JSON output print one document on stdout for success or failure.
`agent-context`, `skills show`, and `--help` print text.
`crm events subscribe` streams NDJSON as described above.

```json
{"schema_version":1,"status":"success","data":[…],
 "meta":{"server":"https://api.gatherdeal.ai","profile":"default","correlation_id":"…",
         "page_info":{"page_size":20,"has_next_page":true,"has_prev_page":false,
                      "next_cursor":"…","page":1,"total_items":42,"total_pages":3},
         "credential_expires_at":"2027-01-22T10:00:00Z"},
 "exit_code":0}
```

```json
{"schema_version":1,"status":"error","data":null,"meta":{…},
 "error":{"code":"CRM_CONTACT_NOT_FOUND","message":"Contact not found.",
          "details":{"contact_id":"…"},"http_status":404,"correlation_id":"…","retryable":false,
          "problem":{"type":"https://docs.gatherdeal.ai/errors/CRM_CONTACT_NOT_FOUND",
                     "title":"Contact not found.","status":404,"code":"CRM_CONTACT_NOT_FOUND",
                     "retryable":false,"correlation_id":"…","details":{"contact_id":"…"}}},
 "exit_code":5,"hint":"The contact does not exist or is outside the outlets this access may read."}
```

Server failures arrive as RFC 9457 problem documents
(`application/problem+json`). `error.problem` is the document as received
(credentials redacted). `error.code`, `error.details` and `error.retryable`
come from it, and `error.message` and `error.detail` are its `title` and
`detail`, printed as the server wrote them, with control characters and
terminal escape sequences removed. Branch on `error.code` and read
`error.details`; never parse `message` or `detail`. A failure without a
problem document (a gateway page, an empty body) has the code
`CLI_UPSTREAM_ERROR` and no `problem`.

`meta.credential_expires_at` is `null` for an access that never expires.
Within 7 days of expiry, `meta.credential_expiry_warning` is `true` and a
renewal reminder is printed on stderr. Human-readable messages and login
instructions go to stderr only.

### Shaping the output

Every command that prints a JSON envelope takes `--jq <expr>`. Commands with
`record_fields` in the catalog also take `--fields a,b,c`. Both apply only to a successful result.

```sh
gatherdeal crm contacts list --search ali --fields id,name
gatherdeal crm contacts list --limit 50 --jq '.[].id'
gatherdeal outlets get HQ --jq '{id, name}'
gatherdeal whatsapp messages list --agent <agent-id> --fields id,status --jq '.[] | select(.status == "error") | .id'
```

- `--fields` keeps only the named top-level members of each record: the
  `data` object of a get, or each element of the `data` array of a list. The
  envelope (`meta`, `page_info` and so on) stays. Absent fields stay absent, and explicit nulls stay null. An unknown name is a usage
  error (exit 2) that lists the available names; `record_fields` in
  `gatherdeal commands` lists them too.
- `--jq` evaluates a [jq](https://jqlang.org/manual/) expression against
  `data`. Its
  results replace the envelope: one per line, strings raw (like `jq -r`;
  terminal control characters are escaped, line feeds and tabs kept) and
  other values as compact JSON. The expression cannot read the environment.
- With both, `--fields` applies first, then `--jq`.
- Failures are never filtered: a command that fails prints its normal error
  envelope and exit code, whatever `--jq` or `--fields` say. Check the exit
  code before reading `--jq` output.
- An invalid `--jq` expression or `--fields` list is a usage error (exit 2,
  `CLI_USAGE`) before any request is sent.
- If the expression fails on a successful result (for example `.name` on an
  array), the command exits 2 with `CLI_JQ_FAILED`. The error envelope
  includes the unfiltered result in `data` and the full `meta`. Apply the
  corrected expression to the returned data. Any write has already succeeded.

### Language

Server error text (`error.message`, `error.detail`) comes in English, Malay,
Simplified or Traditional Chinese. Every command that talks to the server
takes `--lang <tag>` (`en`, `ms`, `zh-Hans`, `zh-Hant`, a regional tag such
as `ms-MY` or `zh-TW`, or an Accept-Language list such as `fr, ms;q=0.9`).
Without it the CLI uses the first of `LC_ALL`, `LC_MESSAGES` and `LANG` that
is set (`ms_MY.UTF-8` means Malay; `C` and `POSIX` mean English), and English
otherwise. Error codes, details and the rest of the output never change with
the language.

`gatherdeal agent-context` prints short instructions for AI agents, and
`gatherdeal agent-context <app>` prints one app's notes and resource index.
`gatherdeal version` works offline.

### Command catalog

`gatherdeal commands` prints every command, flag, exit code and environment
variable as JSON. Narrow it instead of reading the whole catalog:

```sh
gatherdeal commands crm                       # every command of an app
gatherdeal commands crm contacts              # one resource
gatherdeal commands whatsapp agents create    # one command
gatherdeal commands --search pairing          # by text, across apps
gatherdeal commands whatsapp --search send    # by text, within an app
```

A command that takes `--input` has an `input_schema`: the JSON Schema of the
body, with shared definitions under `$defs`.

```sh
gatherdeal commands crm contacts create --jq '.commands[0].input_schema'
```

Multi-word command segments use hyphens, as in `contact-tags` and
`chat-messages`. A path prefix matches whole segments. An unknown prefix exits 2
and lists the valid next segments. `--search` matches the command path,
the command summary and the summary of the resource that holds the command,
ignoring case; no match is a success with an empty `commands` array. The
filtered output keeps the same envelope and schema, including the complete
`exit_codes` and `environment` sections.

## Exit codes

| Code | Meaning |
|---|---|
| 0 | Success |
| 1 | Unclassified failure or protocol violation, including any HTTP redirect |
| 2 | Invalid command, flag or input; `CLI_SKILL_PATH_INVALID` for a symlink or unexpected kind at a skill path (`error.details.path`: absolute path); `CLI_JQ_FAILED` when a `--jq` expression fails on a successful result (`data` holds the unfiltered result) |
| 3 | Not logged in, or the access expired, went unused for 30 days or was revoked: log in again |
| 4 | Not allowed by this access (permission, outlet, scope); retrying does not help |
| 5 | Not found, or outside the approved outlets |
| 6 | Conflict or other business error; `CLI_SKILL_CONFLICT` for differing skill files without `--force` (`error.details.paths`: all relative conflicting file paths; `error.details.dir`: absolute install directory). Re-run with `--force` to overwrite only if the person agrees. |
| 7 | Rate limited; try again later |
| 8 | Network, TLS or timeout failure, or a server error |
| 9 | A person must act first: approve the login, confirm a server, choose a credential store, pair WhatsApp, confirm a write or an uninstall, or install an update. A group request also exits 9 if still pending after the wait or with `--no-wait`. |
| 10 | Partial completion: a batch command committed some chunks and not others (`CLI_BATCH_INCOMPLETE`); `data` lists each item's state |
| 130 | Interrupted |

For a server failure, the exit code derives from the HTTP status of the
problem: 400 → 2, 401 → 3, 403 → 4, 404 → 5, 409, 412, 422 and other 4xx →
6, 429 → 7, 5xx → 8. One code overrides its status: `CLIENT_UPGRADE_REQUIRED`
(this CLI version is too old) → 9, with the hint to run `gatherdeal update`.
`retryable` means the failure condition is transient; it never means that
repeating a command that changes state is safe. For a server problem it
is the server's own verdict (rate limiting and temporary
unavailability); without a problem document only 502, 503 and 504 are
retryable. A response that breaks the problem contract (for example a
problem with a success status) is a protocol violation, exit 1.

## For AI agents

Run `gatherdeal agent-context` and follow it, and run
`gatherdeal agent-context <app>` before using an app. In short: start the login with
`gatherdeal auth login --no-wait`, show the person the approval page and code
exactly as printed, and run `gatherdeal auth login --continue` after they
approve. Never pass `--server` or `--accept-server-risk` unless the person
typed them, and never paste a token into a chat. Never run `gatherdeal
update` unless the person asked; it only reports the command to run, which
you show rather than execute. Never run `gatherdeal uninstall --yes` unless
the person asked to remove the CLI; show them the plan from
`gatherdeal uninstall` first. To set everything up for a person, use the
[Quick start prompt](#hand-it-to-your-ai-agent).

For WhatsApp, use `whatsapp agents create --outlet <id-or-code> --yes --no-wait`.
Add `--phone +60123456789` for phone-number pairing. Show the person
`data.pairing_url`, `data.expires_at` and `data.pairing_code` (when present),
with the **Link with phone number instead** instruction. Phones require the
leading `+`. Never request a new code or repeat create while they type it.
Afterward use `whatsapp agents pairing get <agent_id>` to check once.

### Install an agent skill

Choose an explicit location; there is no default:

```sh
gatherdeal skills install --dir /path/to/skills
gatherdeal skills install --target claude --scope project
gatherdeal skills install --target claude --scope user
gatherdeal skills install --target agents --scope project
gatherdeal skills install --target agents --scope user
gatherdeal skills show
```

`--dir PATH` writes to `PATH/gatherdeal/`. The targets write to a directory
relative to the current directory (`--scope project`) or to the OS home
directory (`--scope user`):

| Target | Project scope | User scope | Read by |
|---|---|---|---|
| `claude` | `./.claude/skills/gatherdeal/` | `$HOME/.claude/skills/gatherdeal/` | Claude Code |
| `agents` | `./.agents/skills/gatherdeal/` | `$HOME/.agents/skills/gatherdeal/` | Codex and other agents that read the shared agent-skills directory |

Use exactly one of `--dir` or `--target`. `--scope project|user` is required
with `--target` and cannot be used with `--dir`. Target destinations resolve
ancestor symlinks and must stay inside the resolved project/home directory,
otherwise they fail with `CLI_SKILL_PATH_INVALID`. A symlinked base is allowed.
Explicit `--dir` follows ancestor symlinks.

Installation writes only `SKILL.md` and one `references/<app>.md` per app
(for example `references/crm.md`). It makes
no network requests. Identical files are unchanged; differing files cause
an error before any files are written unless `--force` is supplied. It
refuses symlinked skill directories and target files. New directories use
0755 and files use 0644. Other files in the directory are left alone.
[`gatherdeal uninstall`](#uninstall) can remove recorded skill installs.

The success envelope contains the absolute `dir`, `cli_version`, and a
`files` array with each relative `path` and `action` (`created`, `updated`,
or `unchanged`). `skills show` prints the same `SKILL.md` as plain text.

`SKILL.md` holds the guidance that applies to every app, an app index (each
app, what it does and its reference file) and the core commands; it is the
same text `gatherdeal agent-context` prints. Each `references/<app>.md` holds
the app's notes and its resources with a summary and their verbs, the same
text `gatherdeal agent-context <app>` prints. Exact arguments, flags and
record fields come from `gatherdeal commands <app> <resource>` at the moment
they are needed.

The skill records the CLI version it was made for in its metadata
(`cli_version`). After the CLI changes version, re-run the same install
command (same `--target` and `--scope`, or `--dir`) with `--force` to refresh
the skill; the skill tells agents to do this when `gatherdeal version` reports
a different version. Otherwise agents run `gatherdeal skills install` only
when the person asks for it.

## Credentials and security

- **Default store: the OS keyring** (macOS Keychain, Windows Credential
  Manager, Linux Secret Service), service `gatherdeal-cli`. The CLI checks the
  keyring works *before* starting the login. If it does not, the CLI stops
  and tells you how to choose the file store; it never falls back silently.
- **File store** (`--credential-store file`): one file per login under
  `$XDG_CONFIG_HOME/gatherdeal/credentials/` (default
  `~/.config/gatherdeal/credentials/`) or `%APPDATA%\gatherdeal\credentials\`
  on Windows. The directory is `0700` and files are `0600`, owned by you
  (on Windows: owned by and accessible to your account only; in an elevated
  session the Administrators group also counts as the owner). The CLI
  refuses broader permissions, other owners, symlinks, and any location
  inside a git work tree. **`0600` does not protect against other programs
  running as your own user**; prefer the keyring where one is available.
- Profile settings (no secrets) live in `profiles.json` next to the
  credentials directory, mode `0600`. Each configuration directory keeps its
  own credentials, even when several (different `XDG_CONFIG_HOME`) share one
  OS keyring. `auth logout` also cancels a login of that profile that is
  still waiting for approval.
- A credential is bound to the server it was issued by and is only ever sent
  to that server's origin. The CLI never follows HTTP redirects and talks
  HTTPS only (plain HTTP only to `localhost`).
- The CLI makes no network calls except the ones the command you ran needs.
  There is no telemetry and no automatic update check. `gatherdeal update`
  contacts only `github.com` (and GitHub's release-asset hosts) for release
  metadata and the Sigstore TUF repository for the current trusted root
  (falling back to the copy built into the CLI); it sends no credential to
  either.

### Profiles and request context

```sh
gatherdeal auth login --profile company-a
gatherdeal auth login --profile company-b
gatherdeal auth profiles list
gatherdeal crm contacts list --profile company-a --outlet <outlet-id>
```

The first successful login pins the profile to immutable organization and
principal IDs. Codes and names are display metadata. Renewal must match both
IDs, including login started with `--no-wait` and resumed with `--continue`.
A mismatch returns `CLI_PROFILE_ORGANIZATION_MISMATCH` or
`CLI_PROFILE_PRINCIPAL_MISMATCH` (exit 2), with typed `profile`, `expected_id`
and `actual_id` details. The profile keeps its existing credential.
Login requires a successful status response identifying the principal and
matching the issued grant. To deliberately retarget, run
`gatherdeal auth logout --profile company-a`, then log in to that profile again.

`auth profiles list` reads only local metadata: profile, server/issuer,
`binding` (organization ID/code/name and principal ID), and `cached_grant`
(including outlet IDs). `cached_at` and `cache_age_seconds` describe the
login-time summary; missing values mean unknown. This is not a live grant
check; use `auth status --profile NAME` for that.

Authenticated results include typed `meta.context`: `profile`, `server`,
`issuer`, cached `binding.organization` (`id`, optional `code`/`name`) and
`binding.principal_id`, plus the requested outlet selection. In
`request.outlet_ids`, `[]` requests the authorized set and `[ID]` requests
that outlet. When agent creation previews an unresolved code, the request
contains only `outlet_code`. Identity determines the effective scope.
Missing `binding` means unknown; environment tokens never inherit the stored
profile's binding. Missing context means no authenticated context was
established. Cached authorized outlet IDs appear in the grant summary, not
in the request selection.

Keep the same profile and outlet selection across pagination, retries,
login continuation and multi-step work. Never retry a denial or not-found
in another organization or profile.

Login and status report `outlet_consent_mode` (`all` or `listed`) and the
consent's live `outlet_ids`. Identity intersects that consent with the member's
outlet access. The `restricted` and `outlet_ids` fields under `effective_outlets`
describe the resulting selection for the delegated session. An absent effective
scope is unknown. The offline grant caches these values at login.

The profile store uses schema 2. Schema 1 profiles remain readable and upgrade
on the next save. Their cached scope stays unknown until the next login. Every binding requires both organization
and principal IDs. Unsupported schemas are refused for both reads and writes
with `CLI_PROFILE_SCHEMA` (exit 9); use a CLI supporting that schema and do
not delete credentials.

### `GATHERDEAL_TOKEN`

For CI and other unattended use you can set `GATHERDEAL_TOKEN` to a
delegated-access token (`gd_dat_…`). It is used only for the built-in
production profile, never stored, never printed, and cannot be combined with
`--server` or `--profile`. An invalid value is an error; the CLI does not
fall back to a stored credential.

### Non-default servers

`--server <url>` connects to a GatherDeal server other than
`https://api.gatherdeal.ai`. The CLI then prints a warning and asks you to
confirm; without a terminal it requires `--accept-server-risk <exact origin>`.
All commands with `--server`/`--profile` accept `--accept-server-risk`; it only
has an effect during `auth login`.
Only do this for a server you chose yourself: a malicious server can show a
fake approval page. Credentials from such a server are kept in a separate
profile and are never sent anywhere else.

The built-in production profile talks to `https://api.gatherdeal.ai` and
expects the OIDC issuer `https://api.gatherdeal.com/oidc`. For every
`--server` profile the issuer must be exactly `<server>/oidc`, and the server
and every endpoint of its discovery document must be on the `--server` origin.

See [Use multiple GatherDeal services](docs/multi-service.md) for examples
of using one profile across services.

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md) for build, test and pull request
instructions.

## License

Copyright 2026 Enlliance Business Solution Sdn Bhd. Licensed under the
[Apache License, Version 2.0](LICENSE); see [NOTICE](NOTICE).
