# Changelog

## 0.21.0 (2027-01-01)

- New `storage files upload <path|->` and `storage files download <file_id>
  --output <path|->`, and `storage files read`.
- `whatsapp messages create --file <path|->` uploads and sends an image, video,
  audio or document in one command.
- `whatsapp messages create` accepts `chat_id` for media sends.
- New `whatsapp chat-messages fetch-media` asks for the media of a chat message.

## 0.20.0 (2026-12-28)

- `whatsapp group-requests create` creates groups, adds members and renames
  groups. Use `preview-create` to check the change and `get` for member
  outcomes. At login, choose **View and edit** and turn on **Send messages to
  customers**, which includes `whatsapp.chat.write`.
- **Breaking:** WhatsApp chat lists now include groups, which have no phone
  number. Scripts must allow for a missing phone number. Chat commands also
  include group messages.
  `whatsapp chats members list` lists members with `whatsapp.chat.read`.
  `whatsapp agents update` accepts `is_group_inbox_enabled`.
- `whatsapp messages create` accepts `chat_id` for text and template sends.
  Groups support replies, reactions, edits and revocations.
- **Breaking:** WhatsApp message operation refusals replace `group_chat`
  with `not_member` and `announce_only`.
- **Breaking:** Broadcast resume now requires an idempotency key.
  `whatsapp broadcasts resume` supplies one and no longer fails for a
  missing key.
- New `outlets opening-days get` shows the opening hours that apply to an outlet
  on each date of a range. It requires `identity.outlet.read`.
- New `organizations opening-days get` shows the organization's hours on each
  date. It requires `identity.organization.read`.

## 0.19.0 (2026-12-25)

- **Breaking:** `--with-attributes` is removed from `crm contacts list` and
  `get`, and contacts no longer include `attributes`. Custom field values are
  in `fields`.
- `crm field-definitions create` and `update` take names for the options of a
  choice field, and `update` can add options, in `--input`.
- `crm deals list` can filter by outcome and sort by amount.
- Refreshed the published `crm` contract.

## 0.18.0 (2026-12-25)

- **Breaking:** `crm lead-captures list` is removed. Use `crm leads list`, which
  requires `crm.lead.read`.
- New `crm leads` commands list, show, claim, update and convert leads, and
  resolve a lead's contact. To change leads, add the permission under
  **Allow more** at login.
- New `crm contact-duplicates get`, `crm contact-link-conflicts list` and
  `resolve`, and `crm contacts unlink-account`.
- `crm deals get` and `crm deals list` now show a deal's outcome, amount,
  expected close date, lost reason, close time, owner and outlet.
- New `crm deal-contacts list` shows the contacts linked to a deal. It requires
  `crm.deal.read` and `crm.contact.read`.
- `crm deals create` also takes the deal's outlet as `outlet_id` in `--input`.
- **Breaking:** the published contracts no longer mark several writes as safe
  to repeat, among them CRM tag assignment and removal, updates such as
  `crm contacts update` and `crm deals update`, and some `agentic` changeset
  and `whatsapp` writes. Read the record before repeating one.
- Refreshed the published contracts for `agentic`, `crm`, `identity` and
  `whatsapp`.

## 0.17.0 (2026-12-24)

- New `appointment` commands read services, staff and other resources, free
  times, opening hours, booking settings and bookings, create, move and cancel
  bookings, and record appointments that already took place, including ones
  where it is not known who served. See the README for the permission each
  needs.
- `appointment bookings create`, `reschedule` and `cancel` show the server's
  preview and ask before they write. **Customers may be sent a message.**
  Without a terminal they write only with `--send`.
- A batch command never resends a chunk before the server's retry hint, and
  adds a random spread to the wait. A hint above 10 seconds ends the chunk at
  once with a message saying so (it was cut to 10 seconds before). A
  rate-limited chunk is not resent later than 15 seconds after its first send,
  and not at all when the problem says it is not retryable.

## 0.16.0 (2026-12-15)

- `gatherdeal commands` now includes the JSON Schema of the `--input` body
  (`input_schema`) for every command that takes `--input`, and `--help` points
  to it.
- **Breaking.** A filter group must set `conjunction` (`AND` or `OR`), including
  nested groups in `--filter` and in the criteria of `crm segments create` and
  `update`. `--filter` without it now fails with a usage error before any
  request is sent.
- Refreshed the published contracts for `agentic`, `crm`, `identity` and
  `whatsapp`, with clearer field descriptions.

## 0.15.1 (2026-12-15)

- `crm events subscribe` help and documentation list the accepted event types.
  A contact subscription must include `crm.contact.merged`.
- `--help` documents the `--filter` JSON shape.
- Errors for invalid `--filter` and `--input` values are shorter and clearer.
- `whatsapp messages preview-sender` now requires `--outlet`.
- Trimmed generated file headers and contract manifest metadata.

## 0.15.0 (2026-12-14)

- New `crm lead-captures list` lists form submissions by state in the outlets
  you can access.
- **Breaking.** Custom field values in `crm contacts create`, `update`,
  `find-or-create` and `batch-create` are now typed: each value in `fields`
  uses one of the `boolean`, `date`, `decimal`, `email`, `integer`,
  `multi_choice`, `phone`, `single_choice` or `text` value shapes, and the
  previous untyped text value shape was removed. Field responses use the
  same typed shapes, and `crm field-schemas get` returns a spec per field
  kind. Update any `--input` that sets `fields`.
- **Breaking.** `preferred_language` on contact create and update must be a
  valid language tag and can no longer be `null`. Validation errors can now
  report the rules `non_canonical_language`, `duplicate_language`,
  `null_value`, `blank_value` and `null_map`.
- Contact merges accept `preview_version` and `identifier_resolutions`, and
  `CRM_CONTACT_MERGE_PREVIEW_STALE` is returned when a contact changed after
  the preview. Contact merge participants report `attempt`, `held` and
  `reason`.
- Field definitions return `option_labels` for choice fields.
- `crm events subscribe` can now stream contact merged events.
- Refreshed the published Agentic, Identity and WhatsApp API contracts.

## 0.14.0 (2026-12-09)

- `crm segments create` and `crm segments update` now accept dynamic segments
  with filter criteria and consent. `CRM_SEGMENT_LIMIT_REACHED` is returned
  when the organization reaches its dynamic segment limit; `details.limit`
  carries the limit. Filters gain the `HAS_ANY` and `HAS_ALL` operators.
- `crm segment-snapshots create` returns `CRM_SEGMENT_INVALID` (409) when the
  dynamic segment's criteria are no longer valid, and no longer returns
  `CRM_SEGMENT_KIND_MISMATCH`.
- **Breaking.** Contact responses no longer include `customer_code`.
- Contacts gain `lhdn_msic` (company contacts) on create and update, in
  responses and as a filter field. `crm contacts create` and
  `crm contacts update` accept an `identifiers` object in `--input`
  (`my_nric`, `my_passport`, `my_brn`, `my_lhdn_tin`); this needs
  `crm.sensitive_field.write`.
- New error codes `CRM_CONTACT_IDENTIFIER_NOT_APPLICABLE` (422) and
  `CRM_CONTACT_MERGE_IDENTIFIER_CONFLICT` (409).
- The identity contract's filter operator list now includes `HAS_ANY` and
  `HAS_ALL`.
- The CRM contract now documents the outbound webhook events
  `crm.contact.created`, `updated` and `deleted`, and `crm.deal.created`,
  `updated` and `deleted`.

## 0.13.0 (2026-12-09)

- New `crm contacts find-or-create`, `crm contact-outlet-shares grant-access`
  and `crm contact-external-events create`.
- New `crm contact-tag-groups create`, `get`, `list` and `update`.
- New `crm segments`, `crm segment-memberships`, `crm segment-snapshots` and
  `crm segment-snapshot-members` commands, and `crm field-definitions` and
  `crm field-schemas` commands.
- **Breaking.** `crm events subscribe` can now stream segment membership events
  (`crm.segment_membership.created`, `updated` and `deleted`), which need
  the `crm.segment.read` permission. Handle or ignore the new event types.

## 0.12.1 (2026-12-08)

- `auth login` on the default server now checks the server's minimum CLI
  version, so an outdated CLI stops with `gatherdeal update` guidance instead
  of logging in.
- `auth login` on the default server now fails if the server's discovery
  document cannot be fetched.

## 0.12.0 (2026-12-08)

- Refreshed the published CRM, Agentic and WhatsApp API contracts. New
  `whatsapp messages preview-sender` previews which sender would handle a
  message.
- **Breaking.** `crm deals move-stage` and `crm deal-fields update` were
  removed. Use `crm deals update` for stage and field changes.
- **Breaking.** `crm contact-tags add`, `crm contact-tags assign` and
  `crm contact-tags remove` were removed. Use `crm contact-tag-assignments add`
  or `crm contact-tag-assignments remove`.
- **Breaking.** Knowledge entry responses removed `purge_after`. Use
  `purge_at`. WhatsApp agent responses removed `stop_detail`, and message
  responses removed `redacted`. Use `is_redacted` for messages.
- WhatsApp broadcast responses can now return `authority_lost` or
  `sender_outlet_changed` as the pause reason.
- **Breaking.** `whatsapp broadcast-suppressions delete` now requires
  `whatsapp.broadcast_suppression.delete`.
- **Breaking.** `whatsapp broadcasts create` and `whatsapp broadcasts update`
  take `--send` in place of `--yes`, which is no longer accepted. Both commands require `whatsapp.broadcast.write`
  and `whatsapp.message.send` and declare an external interaction with the
  `external_communication` risk. Create declares an additive mutation.
  Update declares a non-additive mutation.
- `whatsapp broadcasts cancel` and `whatsapp broadcasts recipients remove`
  now declare a non-additive mutation, a closed interaction and an empty risk
  list. Their permission, `whatsapp.broadcast.write`, is unchanged.

## 0.11.0 (2026-12-02)

- New `agentic agent-changesets` commands `publish`, `resume-publish`,
  `rollback`, and `discard` manage AI agent configuration changesets. Create
  drafts through the Agentic API. Use `--idempotency-key` when retrying
  `publish`, `resume-publish`, or `rollback`.
- When an action such as deleting AI agent configuration or publishing a
  changeset needs an individual approval, the CLI names the missing
  permission so you can sign in again and grant it.
- These commands require the server to advertise the Agentic API. GatherDeal
  servers advertise it starting with this release.

## 0.10.0 (2026-12-01)

- **Breaking.** `whatsapp broadcast-suppressions add` was removed. Use
  `whatsapp broadcast-suppressions create --to <number>` with optional
  `--note` for one number, or `whatsapp broadcast-suppressions batch-create
  --file <items.jsonl>` for multiple numbers.
- **Breaking.** The CRM API removed the deprecated `since` query parameter
  of `crm.contact_external_events.list`. Use `occurred_at[gte]`.
- New `crm contact-external-events list` lists a contact's external events.
  Pass `'--occurred-at[gte]' <timestamp>` with an RFC 3339 timestamp to set
  the lower bound.
- `crm contact-duplicates list` and `crm contact-merges list` accept `--sort`.
- The minimum supported CLI version becomes 0.10.0. Older CLIs receive
  `CLIENT_UPGRADE_REQUIRED` after the server adopts the new minimum.

## 0.9.0 (2026-11-30)

- **Breaking.** `whatsapp chats list` and `whatsapp chat-messages list`
  now require `--agent-id <uuid>`. Use `whatsapp agents list` to find the ID.
- **Breaking.** `whatsapp broadcast-suppressions remove` is now
  `whatsapp broadcast-suppressions delete <suppression-id>`.
- **Breaking.** The published CRM API removed `crm.contacts.resolve` and
  `crm.contacts.share_to_outlet`. Use `crm.contacts.find_or_create` and
  `crm.contact_outlet_shares.grant_access` through the API.
- New `crm tasks` commands list, get, create, update, complete, reopen, and
  cancel tasks.
- New `crm contact-merges` commands list, get, and create contact merges.
  New `crm contact-duplicates` commands list and dismiss candidate duplicates.
- `whatsapp broadcast-suppressions add` remains available and now reports
  a deprecation warning.

## 0.8.0 (2026-11-30)

- New `crm events subscribe` streams contact and deal changes as NDJSON.
  Each line has `frame`, `cursor`, and `event`. Checkpoint frames have
  `event: null`. Pass `--types` as a comma-separated list or repeat the flag,
  selecting the created, updated, and deleted types for each entity.
  The CLI reconnects automatically after a transient disconnect. To resume
  in a new invocation, pass the last processed cursor with `--cursor` and
  use the same event types, credential, and outlet selection. `--max-events`
  stops the stream after that many data frames. Omit it or set it to zero
  to keep streaming. Ctrl-C exits successfully.
- New `crm contact-snapshots list` and `crm deal-snapshots list` return
  paginated contact and deal state with record revisions. Use them with the
  stream's opening checkpoint to load initial state or recover from
  `FEED_RESYNC_REQUIRED`.
- `--fields` now accepts `group_id` and `group_selection` on
  `crm contact-tags list`, and `currency` on `crm deals list` and
  `crm deals get`.
- Restored `crm contact-tags add`, `crm contact-tags assign`, and
  `crm contact-tags remove` as deprecated aliases, with their former
  operation IDs retained in the contract. Use
  `crm contact-tag-assignments add` or `crm contact-tag-assignments remove`.

## 0.7.0 (2026-11-29)

- **Breaking.** The `add`, `remove`, `batch-add`, and `batch-remove`
  commands moved from `crm contact-tags` to `crm contact-tag-assignments`.
  The `crm contact-tags assign` alias was removed. Use
  `crm contact-tag-assignments add`.
- **Breaking.** The `whatsapp broadcasts recipients delete` and
  `whatsapp broadcast-suppressions delete` aliases were removed. Use
  `remove` in both commands.

- New batch commands write many CRM records from a JSON Lines or JSON array
  file: `crm contacts batch-create`, `crm contact-logs batch-create`,
  `crm contact-tags batch-create`, `crm contact-tag-assignments batch-add`
  and `crm contact-tag-assignments batch-remove`. Items are sent in atomic
  chunks of up to 100, keyed `<key>.<n>`. Every chunk is sent even when one
  fails, unless `--stop-on-error` is given. A chunk is resent unchanged with
  the same key after a network or server error and after a rate limit. The result
  reports each item as `succeeded`, `errored`, `uncommitted` or `unknown`.
  See "Batch writes" in the README.
- New `crm contact-tags create` creates an organization tag.
- Update permission names. CRM splits `crm.definition.write` into
  `crm.contact_tag.write` and `crm.contact_attribute.write`. WhatsApp replaces
  `whatsapp.message.create` with `whatsapp.message.send`,
  `whatsapp.inbound.read` with `whatsapp.chat.read`, and
  `whatsapp.template.*` with `whatsapp.message_template.*`. Identity renames
  `identity.billing.read` and `identity.billing.write` to
  `identity.subscription.read` and `identity.subscription.write`, and
  `identity.device.write` and `identity.device.delete` to
  `identity.staff_device.write` and `identity.staff_device.delete`.
- Exit code 10 (`CLI_BATCH_INCOMPLETE`) now reports a batch command that
  committed some chunks and not others.

## 0.6.1 (2026-11-26)

- `gatherdeal status`, and the account check that runs after
  `gatherdeal login`, now use the identity `/v1/access-context` endpoint.
  Upgrade before the old endpoint is retired: earlier versions will then
  fail to report sign-in status.

## 0.6.0 (2026-11-26)

Use the new command names in scripts and saved prompts.

| Deprecated command | Replacement |
| --- | --- |
| `gatherdeal crm contact-tags assign` | `gatherdeal crm contact-tags add` |
| `gatherdeal whatsapp broadcasts recipients delete` | `gatherdeal whatsapp broadcasts recipients remove` |
| `gatherdeal whatsapp broadcast-suppressions delete` | `gatherdeal whatsapp broadcast-suppressions remove` |

The old commands still work and print a deprecation warning to stderr.
They will be removed in a future major release.
