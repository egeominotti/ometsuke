# Decision models: jev and d1-ultra

The [November integration run](lab-validation-v0.1.0.md) exercised both judge protocols locally and produced a case without a configured judge on real kernel events. The two hosted judges have not been used for an inference or calibration experiment. Separate language-model tests exercised DeepSeek and a local Qwen model.

Ometsuke asks a "judge" for a probability at some nodes of its decision graph. Two judges must be supported: jev (TypeSafe) and Liquid AI's decision models (d1-ultra and its successors). Both are decision models: they score a question against supplied evidence and return probabilities, not prose. Neither is an LLM.

**Provenance.** The sections marked *verified* were read in the vendors' own documentation on 2026-11-25 (the plan's `external-apis.md`, sections 3 and 4), and the jev API reference was read again on 2026-11-25 for `GET /v1/models`. The rest comes from web searches on 2026-11-25; vendor claims are marked as claims. **Neither service has been called by Ometsuke yet:** the real tests (`internal/adapter/judge/*/real_test.go`) exist and are skipped until the maintainer runs them with a key.

## The shared wire (verified)

Both judges answer `POST …/systemone` with a bearer key and the same body, so Ometsuke has one client for it (`internal/adapter/shared/systemone`) and the two adapters differ by address, key and name only.

- **Request:** `{"model": <name>, "state": <evidence>, "questions": {<name>: {"type": "noul", "instructions": <proposition>}}}`. Ometsuke sends one question, named `q`, and the evidence as the text of a `disclosure.Document`.
- **Answer:** the probability that the proposition holds is at `answers.<name>.noul`, a number from 0 to 1. Ometsuke accepts nothing else: another type, a value out of range or not a number, or no answer is an error.

## jev (TypeSafe), verified

Sources: <https://docs.typesafe.ai/api> (the API reference) and <https://docs.typesafe.ai/pricing>; cross-checked with `@jkudish/jev-mcp` 0.15.0, the package the maintainer uses (inspected, not run).

- **Endpoint:** `POST https://api.typesafe.ai/v1/systemone`, `Authorization: Bearer <TYPESAFE_API_KEY>`. `state` may be a string, object or array; question types are `noul`, `choice`, `score` and `box`.
- **Answer 200:** `{model, answers, usage: {input_tokens, output_tokens}}`; "output tokens are currently free of charge".
- **Errors:** 400 with `detail` (a string or an object; an oversized request carries `detail.error_type: "max_tokens_exceeded"`), 422 with a `detail` array of `{loc, msg, type}`. **401, 403 and 429 are not documented**, and the reference does not mention `Retry-After` or publish rate limits.
- **Models:** `jev-1.14.0` (from 14 October 2026) and `jev-1.13.0`; `jev-latest` and `jev-preview` are aliases of `jev-1.14.0` today. "Use GET /v1/models to discover available model names", but **the reference gives no schema or example for `GET /v1/models`**, so Ometsuke does not call it: the jev judge's `Offers` answers true, as the port allows for a judge that cannot say.
- **Limits and price:** 32k tokens per question (`state` plus that question), 64k per request; $0.042 per million input tokens.
- **Not verified:** that the answer's `model` echoes the exact version asked. Ometsuke treats an answer as another model as no answer (plan decision 11).

## Liquid AI decision models, verified in part

Sources: <https://www.liquid.ai/blog/d1-ultra> (15 October 2026) and <https://docs.liquid.ai/lfm/models/decision-models>.

- **Endpoint (from the blog's sample):** `POST https://api.liquid.ai/decisions/v1/systemone`, `Authorization: Bearer <LIQUID_API_KEY>`, body `{model: "d1-ultra", state, images?, questions: {<name>: {type: "noul", instructions}}}`, probability at `answers.<name>.noul`. $0.042 per million input tokens, input only.
- **Models (from the model page):** the current ones are `d1.2-ultra`, `d1.2`, `d1-2B`, `d1-omni-2B` and `d1-omni-600M`; `d1.1`, `d1-ultra` and `d1` are called **deprecated**. The page "returns calibrated probabilities" and advises to "calibrate any decision threshold on data from your own use".
- **Not verified:** the whole answer (`usage`, `model`), the error format, the context window (32,768 tokens is from resellers, below), rate limits, a list of models, and whether `d1-ultra` or the dated `d1-ultra-20261015` is still served.
- **What Ometsuke does about it:** the model name is the graph's pin, sent as it is, so the maintainer chooses it; the plan pins no Liquid model in the shipped graph. A missing `usage` is billed as an estimate (a token per three characters). `Offers` answers true. The real test asks `d1-ultra`, the model of the blog's sample, unless `OMETSUKE_REAL_JUDGE_MODEL` names another (such as `d1.2-ultra`), and logs the model that answered and the usage it reported, to be written here when it has run.

## How Ometsuke calls them

- **Retries:** at most three attempts within 20 seconds, only after 408, 409, 429 or 5xx, waiting 0.5 s then 1 s plus up to a quarter at random, or longer when the judge sends `Retry-After`; when that wait would leave less than 2 seconds of the 20, it stops at once. A connection error is tried again only when no connection was made, so a question is never sent twice. Redirects are not followed, so the key goes nowhere but the endpoint.
- **What a person reads:** `max_tokens_exceeded` → "The evidence is too long for the judge"; 401 or 403 → "The judge refused the key: Check TYPESAFE_API_KEY" (or `LIQUID_API_KEY`); 429 after the attempts → "The judge is rate limiting"; anything else → "The judge did not answer" with the status line. No error quotes anything the judge sent, so no echo of the key, in any encoding, can reach a person or a log; an answer as another model is named only when it has the shape of a model's name and shares no run of six characters with the key.
- **Addresses:** a base URL must be `https`, or `http` on a loopback host, with no user, query or fragment; the constructors refuse any other.

## Earlier findings, from web searches

### jev

- **Access:** the default base URL reported by integrations is `https://api.typesafe.ai` ([LangChain provider page](https://docs.langchain.com/oss/javascript/integrations/providers/typesafe)).
- **Output:** a choice with the probability of each option and a separate confidence value; yes/no answers come back without a separate confidence field ([Vercel guide](https://vercel.com/i/jev-probabilities-and-thresholds)).
- **Versions:** integrations pin `jev-1.13.0` so tuned thresholds stay valid, with `jev-latest` as a moving alias ([Pipecat reference](https://docs.pipecat.ai/api-reference/server/classifiers/jev)).
- **Calibration, independent:** one write-up found Jev's choice answers about as well calibrated as a temperature-scaled logistic regression on a 7-intent slice, and its yes/no answers underconfident on true cases ([Towards Data Science](https://towardsdatascience.com/scikit-learn-matched-or-beat-jevs-calibration-on-banking77)).
- **Not published:** model size, training data, architecture.

### d1-ultra

- **What it does:** takes text, images or both, plus one or more questions, and returns probability-based answers.
- **Access:** the Liquid AI API, and OpenRouter with Liquid as the only provider, as `d1-ultra-20261015` on its own Decisions API ([OpenRouter listing](https://openrouter.ai/liquid/d1-ultra)). Some resellers describe OpenAI-style access; Liquid's own sample (above) is the System One wire.
- **Limits:** a 32,768-token context window, as resellers report it.
- **Weights:** not published, so it cannot run on the host. Entries sent to it leave the machine, as with jev.
- **Claim (Liquid AI, unverified):** outperforms Jev 1.14 on all tasks of its own 112-evaluation suite and leads a third-party decision index.

Language models used for cited explanations have a separate port and configuration. [Language-model protocols](../language-models.md)

## Consequences for Ometsuke

- **One interface, two clients.** `port.Judge` asks one yes/no proposition about a document and returns a judgment pinned to the judge and the model. Other question types (`choice`, `score`, `box`) are not used.
- **Thresholds belong to a judge and a version.** A graph revision pins the judge and its exact version; aliases are refused when the graph loads, and an answer as another model is discarded. Changing either requires replaying recorded events and comparing the answers before the thresholds are trusted.
- **Measure, do not assume.** Neither vendor's calibration claims were tested on kernel events. The replay comparison on our own recorded cases decides which judge to use.
- **Evidence must fit.** Both windows are about 32k tokens per question; `disclosure.Default` caps a document at 24,000 characters, and a judge that still refuses one answers "The evidence is too long for the judge".
- **Both are remote.** Redaction and screening (`disclosure.Document`) apply before anything is sent to either.
