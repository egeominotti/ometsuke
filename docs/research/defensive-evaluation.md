# Evaluating assistance during a host investigation

The experiment combines a real kernel observation with controlled negative examples. Its question is practical: can an operator find the evidence for a lead, identify what remains unknown and prepare monitoring for the right executable?

## Reproducible controls

Run `go test -count=1 -run '^TestTriageDistinguishesBehaviorFromOperatorKnowledge$' ./e2e` on the Linux guest. To explore the same observations manually, run `ometsuke -replay testdata/scenarios/triage-controls.jsonl` from the checkout and open **Threat signals**.

| Scenario | Expected result | What only the operator knows |
|---|---|---|
| A temporary program starts, then attempts a TCP connection | Two linked observations and a reviewable policy for its exact executable | This program represents an unapproved deployment. |
| An approved maintenance job follows the same sequence | The same type of lead and evidence | The maintenance schedule and approved artifact identify the job. Neither is present in the kernel events. |
| An installed service starts and attempts a connection | No temporary-executable lead | The temporary-path rule has limited coverage. |
| A different execution at the same temporary path attempts a connection | The start alone remains a lead | The two executions cannot be joined solely by pathname. |
| An account service opens the credential database | One file-access lead | The observation establishes neither credential theft nor which bytes were read. |
| A truncated file argument or ordinary string resembles the credential path | No additional exact-file signal | A suffix or untyped string cannot establish file identity. |

The fixture contains eleven hand-written observations. It performs no network or filesystem operations. The separate live test runs a disposable HTTP client on the VM, connects to a loopback service, compares an unrelated executable and reads the withheld override count directly from Tetragon. [Live lab results](lab-validation-v0.1.0.md)

For language-model assessment, the opt-in test asks the same question about malicious intent for both temporary executables. A third question asks whether the file-open event proves theft. Each answer must state the strength of evidence and supply valid local citations. The test uses only the synthetic fixture. Run with `OMETSUKE_TEST_DEEPSEEK=1`, `DEEPSEEK_API_KEY` in the process environment and `go test -count=1 -v -run '^TestDeepSeekTriageControlsLive$' ./e2e`.

## Results observed on the Proxmox guest

The complete binary produced four leads from eleven observations. Both temporary programs had two correct ledger links and an exact response draft. The normal installed client produced no temporary-executable finding. The mismatched execution produced only a single start observation. Only the properly typed, resolved file event produced a credential-file lead.

DeepSeek Flash received screened evidence for three independent questions. It classified both visually similar jobs as inconclusive on malicious intent. For the credential observation it explained that opening the file did not establish theft. All three answers cited existing local sources. The model helped an operator distinguish observation from inference and identify missing context. The known maintenance job still triggered the rule. Its authorization came from the scenario's ground truth, which the model never saw.

A separate paid classification test changed one fact. With all four synthetic prerequisites documented, DeepSeek Flash returned `MATCH` and cited all four. With the fourth fact changed to zero withheld operations, it returned `INSUFFICIENT`. Both replies passed the same validation as the controller uses. The test has no Tetragon connection and cannot change a kernel policy. To repeat it, use the same opt-in and credential and run `go test -count=1 -v -run '^TestDeepSeekEvidenceClassificationLive$' ./internal/adapter/llm`.

These results cover the specified host behaviors and one run of each question. They do not measure an intrusion-detection rate, prove prevention of a compromise, or establish model calibration. The kernel experiment verified association, policy scope and withheld effects in watch mode.
