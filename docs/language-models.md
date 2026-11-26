# Connecting a language model

The language model explains cases and answers questions about numbered evidence. Open the console with the operator link, then choose **Settings → Model providers**. Select a protocol, enter the exact model ID and API base, and choose the output format the endpoint accepts. The **Use DeepSeek preset** button fills in the protocol, endpoint, model and JSON format for DeepSeek Flash. Enter the provider key and save. Future calls use the saved settings immediately.

The same page manages jev and Liquid AI credentials, the active judge, the daily budget and the behavior when spending reaches the limit. A graph calls the selected judge only when its provider and model version match the graph revision. The shipped graph pins jev. Comparing Liquid AI for that graph requires a separate graph revision and thresholds calibrated for that model. Previous judgments and case explanations retain their original provenance.

Each credential field supports keeping, replacing or clearing the key. Changing a provider destination requires a fresh choice about the credential. Ometsuke stores dashboard edits in `providers.json` in the data directory with permissions `0600`. A key inherited from the environment or startup configuration stays at its original destination and follows rotation there until an operator replaces or clears it. The HTTP read response exposes key availability. An outdated form must reload the current settings before saving.

Under **Policies → Suggest a watch policy**, ask about an observed file or executable. For example, “Which program should I monitor for TCP connections?” Or include an exact path from the latest 128 ledger entries, the window Ometsuke checks for eligible observations. Ometsuke matches it locally and sends the model numbered descriptions and counts. Select a citation to read the observation on this host. **Review policy draft** opens the proposed target, activity and scope in guided setup. Check the generated YAML and give a reason before loading it in watch mode. A recorded process start can justify monitoring future connections. Evidence of an actual connection requires a matching network observation.

**Ask assistant** in Overview, Events, Process tree, Decision graphs and Health uses the evidence available in that section. Opening it from a selected event or process supplies that context. In Decisions, open a case to ask about its own numbered evidence. Keep the ledger and the private provider settings file together in an owner-only backup so the audit and saved configuration refer to the same revision.

The following environment settings also work in the owner-only file passed to `ometsuke -config`. They supply the initial configuration for a new data directory.

| `OMETSUKE_LLM_PROVIDER` | API base used by default | Model ID | Credential at that base |
|---|---|---|---|
| `anthropic` | `https://api.anthropic.com` | Defaults to `claude-opus-5-5`; choose an ID your account can access | `ANTHROPIC_API_KEY` |
| `openai-chat` | `https://api.openai.com/v1` | A Chat Completions model ID | `OPENAI_API_KEY` |
| `openai-responses` | `https://api.openai.com/v1` | A Responses model ID | `OPENAI_API_KEY` |
| `gemini` | `https://generativelanguage.googleapis.com/v1beta` | A generateContent model ID, with an optional `models/` prefix | `GEMINI_API_KEY` |
| `ollama` | `http://localhost:11434` | A model already available from that Ollama server, including its tag | Optional on loopback |

For example, start a local OpenAI-compatible model server, give the model the alias `local-assistant`, and add the following to an owner-only configuration file. Set its permissions with `chmod 600` before starting Ometsuke.

```dotenv
OMETSUKE_LLM_PROVIDER=openai-chat
OMETSUKE_LLM_MODEL=local-assistant
OMETSUKE_LLM_BASE_URL=http://127.0.0.1:8080/v1
OMETSUKE_LLM_FORMAT=schema
```

For Ollama, select `ollama` and use the exact model name shown by `ollama list`. For a hosted provider, select its protocol and exact model ID and supply the credential privately. For a gateway, set its HTTPS API base, select the protocol it exposes and use `OMETSUKE_LLM_API_KEY` for its credential. Include the API version when the endpoint requires it. Ometsuke appends the operation path. A custom HTTPS gateway needs its dedicated key. Loopback endpoints can run without one when the provider is selected explicitly.

Use `schema` when the endpoint accepts a response schema. `json` requests a JSON object on protocols with that feature, and `prompt` includes the schema in the instructions for text-only endpoints. All three modes require a single JSON object with the expected fields and valid local evidence references. Tool calls, refusals and truncated responses cannot authorize an action. Compatibility depends on the endpoint implementing the selected protocol and the model following that output contract. [Anthropic Messages](https://platform.claude.com/docs/en/api/messages/create) · [Chat Completions](https://platform.openai.com/docs/api-reference/chat/create) · [Responses](https://platform.openai.com/docs/api-reference/responses/create) · [Gemini](https://ai.google.dev/api/generate-content) · [Ollama](https://docs.ollama.com/api/chat)

For DeepSeek, select `openai-chat`, set the base to `https://api.deepseek.com`, use model ID `deepseek-flash`, and select `json`. Supply the provider credential privately as `OMETSUKE_LLM_API_KEY`. The lab verified an explanation, follow-up questions, a missing fact and a monitor-only policy suggestion through the real DeepSeek endpoint using synthetic evidence. [DeepSeek API](https://api-docs.deepseek.com/) · [JSON output](https://api-docs.deepseek.com/guides/json_mode/) · [Lab results](research/lab-validation-v0.1.0.md)

The daily budget tracks estimated spending from reported usage or a fallback allowance. Unknown model IDs use the highest input and output rates in Ometsuke's price table. Check the provider's billing controls for a financial limit. The graph's calibrated judge is configured separately and keeps its pinned model and version. [Operations](operations.md) · [Decision models](research/decision-models.md)
