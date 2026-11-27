# Alert

Ometsuke records an alert when new ledger evidence matches a supported rule. Open **Watch → Alert** for recent findings and their delivery status. Collection and delivery run inside the Ometsuke service, even when the browser is closed or no language model is configured.

## Investigate a finding

| Finding | Priority | What to verify |
|---|---|---|
| Program starts in a temporary directory | Medium | Open the execution entry. Check the parent process and whether the program belongs to an expected job. |
| The same temporary executable subsequently reaches the TCP connect hook | High | Open both entries to examine the program start and connection attempt. The hook records an attempt. Confirm its outcome separately. |
| A file-open hook identifies a protected account database | High | Review the process and its purpose. Account maintenance tools can legitimately open these files. |

The rules depend on the events Tetragon or the replay source provides. The correlated network finding requires a program start and a corresponding TCP observation on the same host and execution. Further TCP observations from that execution share the original correlation and its evidence. The account-file rule requires a resolved file observation. A quiet list can also mean the necessary hook is absent. [Threat investigation guide](threat-investigation.md)

Open a finding and follow its ledger links before deciding what to do. **AI help** can explain the selected classification and delivery outcome with numbered sources. It receives predefined descriptions and counts. The webhook address and the underlying local event identifiers stay on the host.

## Deliver to a webhook

1. Open the console with the operator link for this run (standard error by default, or the private `operator.url` file) at startup.
2. In **Alert**, choose **Edit delivery**, enter your receiver's HTTPS URL, select **Enable webhook delivery** and choose **Save delivery settings**. A receiver on the same machine can use HTTP with a literal loopback address.
3. Keep Ometsuke running. When new evidence matches a rule, the service posts JSON to the saved destination. Return an HTTP 2xx response to acknowledge receipt.
4. Check the finding's delivery status and attempt count. A receiver should deduplicate deliveries using the `Idempotency-Key` header. An interrupted acknowledgement can cause a repeat with the same ID.

A webhook receives an opaque alert ID, rule kind, severity and UTC observation time. For example, a correlated network notification has this shape.

```json
{
  "id": "0b8a53811a8c120594a800e014843ac381dd1883150e19c0126d29546f590fe3",
  "kind": "temporary-exec-tcp",
  "severity": "high",
  "observed_at": "2026-11-26T15:04:05Z"
}
```

| Delivery state | Meaning |
|---|---|
| Pending | The service has queued the alert or is waiting to retry. |
| Delivered | The receiver acknowledged an attempt with HTTP 2xx. |
| Failed | The receiver did not acknowledge delivery within five attempts. Check connectivity and the receiver's logs. |
| Disabled | The alert is available locally. External delivery was off or the pending destination changed. |

Delivery starts disabled. Changes to the destination or delivery state appear in the audit log under the configured operator name. Existing local-only alerts stay local when you enable a destination. Disabling or replacing it cancels outstanding deliveries for the old destination. A successful response confirms that the endpoint accepted the request. Any subsequent paging or email depends on the receiver.

The local API exposes the latest 100 findings at `GET /api/v1/alerts`. The guarded `PUT /api/v1/alerts/settings` accepts `enabled`, an optional write-only `webhook_url` and an optional `expected_revision`. An interactive client should send the revision it showed the operator. If another session changed the settings, HTTP 409 prompts a fresh review. Omitting the URL retains the saved destination. The read API returns only its hostname. Keep backup copies of the data directory private, including any webhook credentials embedded in its URL.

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
