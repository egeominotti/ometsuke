# Alert

Ometsuke records an alert when new ledger evidence matches a supported rule. Open **Watch → Alert** for recent findings and their delivery status. Collection and delivery run inside the Ometsuke service, even when the browser is closed or no language model is configured.

## Investigate a finding

| Finding | Priority | What to verify |
|---|---|---|
| Program starts in a temporary directory | Medium | Open the execution entry. Check the parent process and whether the program belongs to an expected job. |
| The same temporary executable subsequently reaches the TCP connect hook | High | Open both entries to examine the program start and connection attempt. The hook records an attempt. Confirm its outcome separately. |
| A file-open hook identifies a protected account database | High | Review the process and its purpose. Account maintenance tools can legitimately open these files. |
| A workload attempts TCP outside its observed allowlist, or receives a recorded refusal | Medium for an outside-policy attempt, high for a recorded refusal | Follow **Review workload egress** to inspect the workload generation, destination, policy revision and observation window. |

The rules depend on the events Tetragon or the replay source provides. The correlated network finding requires a program start and a corresponding TCP observation on the same host and execution. Further TCP observations from that execution share the original correlation and its evidence. The account-file rule requires a resolved file observation. A quiet list can also mean the necessary hook is absent. [Threat investigation guide](threat-investigation.md)

Open a finding and follow its ledger links before deciding what to do. **AI help** can explain the selected classification and delivery outcome with numbered sources. It receives predefined descriptions and counts. Destination credentials, recipients and local event identifiers stay out of the model request.

## Configure notification channels

Open **Watch → Alert** (`/alerts`). Under **Notification channels**, select **Webhook**, **Email** or **Telegram** to see its status and fields. A fresh browser session on the plain console URL shows the forms in read-only mode. To save changes, open this run's operator link and return to **Alert**. Ometsuke prints the link to standard error by default. In file mode, read `operator.url` in the private data directory.

| Channel | What to enter | What counts as delivered |
|---|---|---|
| Webhook | The receiver's HTTPS URL. A local receiver can use HTTP with a literal loopback IP address. | The endpoint returned HTTP 2xx. |
| Email | SMTP host, port, security mode, one **From address** and one **To address**. For authenticated SMTP, supply both username and password. | The SMTP relay accepted the message at the end of the DATA exchange. |
| Telegram | A BotFather bot token and a numeric chat ID or an `@channel` username the bot can post to. | Telegram's Bot API returned HTTP 2xx and `ok: true`. |

All three channels start off. Check **Enable webhook delivery**, **Enable email delivery** or **Enable Telegram delivery**, then choose that channel's **Save** button. You can also save a destination with delivery off and enable it later. Leave fields blank to retain saved values. The console shows only the saved destination host, so recipients, tokens, passwords and webhook paths stay private.

For email, the form initially selects STARTTLS on port 587. Set the port and mode your relay expects. STARTTLS and implicit TLS verify the server certificate. **Plaintext on loopback** requires a literal loopback IP and an unauthenticated relay. When changing an SMTP host or port with a saved password, re-enter the password for the new relay. To switch to an unauthenticated relay, remove the saved email configuration and save the new one with both credential fields blank. An API client can clear both credentials in a single update with `"smtp_user": ""` and `"smtp_password": ""`.

To exercise all three channels with synthetic events and local receivers, follow the development setup. [Docker Compose lab](development-compose.md)

To pause a channel, clear its **Enable** checkbox and save. To forget its destination and credentials as well, select **Remove saved webhook**, **Remove saved email** or **Remove saved Telegram** before saving. Disabling or replacing a destination cancels its pending deliveries. Each other channel keeps its own queue. Enabling a channel applies to new findings. Configuration changes appear in the audit log under the operator's name.

## Read delivery receipts

Keep Ometsuke running. Open **Recent alerts** to see the receipt and attempt count for each channel. The service continues deliveries with the browser closed and resumes pending work after a restart.

| State | Meaning |
|---|---|
| Pending | Ometsuke has queued the notification or is waiting to retry. |
| Delivered | The destination acknowledged this notification as described above. |
| Failed | The channel exhausted five attempts, or an operator verified non-delivery and closed the receipt. Check the receiver log and the alert audit. |
| Uncertain | Ometsuke recorded the SMTP attempt and has no conclusive result. Automatic retries are paused for this email. |
| Disabled | This channel was off when the alert was recorded, or a settings change cancelled its pending delivery. |

Every notification carries an opaque alert ID, rule kind, severity and UTC observation time. Webhooks receive these fields as JSON. Email and Telegram receive them as text. Routing uses the configured mailbox or Telegram chat. Local evidence stays in the console.

```json
{
  "id": "0b8a53811a8c120594a800e014843ac381dd1883150e19c0126d29546f590fe3",
  "kind": "temporary-exec-tcp",
  "severity": "high",
  "observed_at": "2026-11-26T15:04:05Z"
}
```

Webhook receivers can deduplicate interrupted attempts on the `Idempotency-Key` header. The same alert ID appears in the Telegram message.

SMTP transfers responsibility for a message at the final positive reply to DATA. Ometsuke records the attempt before it lets the relay accept the message. A lost reply or process crash at this point leaves an **Uncertain** receipt. A definite refusal or a connection failure before this point follows the normal retry schedule. [SMTP transaction rules](https://www.rfc-editor.org/rfc/rfc5321.html#section-4.2.5)

Open **Review evidence** on the alert, or **Review uncertain emails** to find receipts across the entire history. Search the original relay log for the exact **Message-ID** shown. If the relay accepted it, select **The relay accepted this message** and **Record delivery**. If the log confirms non-delivery, select **The relay did not accept this message**. **Record non-delivery** closes the receipt as Failed. **Queue email again** schedules another attempt and is available while the original email configuration is active. Each decision enters the audit log. Leave the receipt open while the outcome is unknown.

This tracking starts with v0.1.0. The upgrade preserves existing pending deliveries. For an interruption that happened on an earlier version, consult the original relay's log to establish whether it accepted the message.

## Delivery API

`GET /api/v1/alerts` returns up to 100 recent findings and the public configuration for all three channels. Each alert's `deliveries` array contains a channel, state and attempt count. Each configuration exposes the destination hostname, whether it is configured and enabled, and its revision.

A guarded `PUT /api/v1/alerts/channels/{channel}` accepts `webhook`, `email` or `telegram` as the path value. Send `enabled` and the fields you want to change. Send the displayed `expected_revision` to guard against concurrent edits. HTTP 409 means another session changed that channel. Reload the settings and review them before saving again. To delete a destination, send `enabled: false` and `remove: true` with the revision and omit the destination fields. The existing `PUT /api/v1/alerts/settings` continues to configure the webhook. Protect the data directory and its backups, which contain the saved private routing information. [API schema](../api/openapi/alerts.yaml)

`POST /api/v1/alerts/{id}/email/resolve` requires an operator session. Send the receipt's `expected_attempts`, the current email settings' `expected_revision`, and a `resolution` of `delivered`, `failed` or `retry`. HTTP 204 confirms the decision. A stale attempt or revision returns HTTP 409. The uncertain receipt includes `message_id` and the settings revision used for that attempt in `attempt_revision`.

`GET /api/v1/alerts/email/uncertain` reads up to 50 unresolved receipts. When the response includes `next`, pass it as the next request's `after` query parameter. The recent-alert overview includes `has_uncertain_email` when the full history contains any such receipt.

## Verify on a Tetragon host

The monitor-only lab test copies a disposable client under a private directory, observes its connection to a local HTTP server and configures a separate webhook route on that server. The receiver first returns HTTP 503 and then HTTP 204. The test checks both requests before opening the Alert API, verifies their shared ID and follows both ledger entries back to one execution. It removes the temporary monitor and client at exit.

From a Linux checkout with Go, Tetragon, Python 3 and permission to use the agent socket, run:

```sh
OMETSUKE_LAB_TETRAGON=unix:///var/run/tetragon/tetragon.sock \
OMETSUKE_LAB_TEST_PROTECTION=1 \
go test -count=1 -v -run '^TestLabAlertDeliversWithoutAnOpenConsole$' ./e2e
```

The ordinary binary suite exercises offline delivery, receiver errors, cancellation and stale configuration against loopback test receivers during CI. [Binary tests](../e2e/alerts_test.go)

### Proxmox lab result, 26 November 2026

On Debian 13 with Tetragon 1.8.0 and Linux 6.12.118, the loopback receiver accepted the second attempt with the same ID after returning 503 to the first. The console had been closed throughout both deliveries. Its receipt subsequently showed two attempts and linked the execution and TCP entries for the disposable client.

A separate DeepSeek Flash request used the synthetic triage recording. It returned six cited claims and correctly reported that the recorded hook established a connection attempt without establishing success. The Model usage page recorded one HTTP attempt, 402 input tokens and 1,283 output tokens for that question.
