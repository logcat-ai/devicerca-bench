# Submitting a system to DeviceRCA-Bench

Submit a container image and a manifest file. The maintainers run your container offline on the held-out split, cover model inference costs through the benchmark gateway, grade the resulting RCAfile reports deterministically, and publish your system's column on [logcat.ai/benchmark](https://logcat.ai/benchmark).

No customer or device log data is uploaded in a submission. You submit only your diagnostic system (container image digest and manifest) to be evaluated on DeviceRCA-Bench items.

## 1. Container contract (`devicerca-entrant/1`)

Your system is packaged as an OCI/Docker Linux (`linux/amd64`) container image. For each benchmark item, the runner launches a fresh, confined container with the following mounts and environment:

### Filesystem mounts

| Path | Mode | Contents |
|---|---|---|
| `/work/input/question.json` | Read-only | Item question and structured fact questions (`docs/item-format.md`) |
| `/work/input/captures/` | Read-only | All capture artifacts for the item (bugreports, traces, packet captures, logs) |
| `/work/input/report.schema.json` | Read-only | Pinned RCAfile JSON Schema (v0.7.1) |
| `/work/output/` | Read-write (empty) | Write your single output report to `/work/output/report.rca.json` |
| `/tmp` and `/var/tmp` | Read-write (in-memory tmpfs) | Scratch space bounded by `resources.scratch_gib` |

Write one valid RCAfile report to `/work/output/report.rca.json` and nothing else under `/work/output/`. A missing or schema-invalid report scores `0` on that item.

### Network and model gateway

Containers run completely offline with no route to the public internet, code hosts, or search engines. The only reachable network host is the benchmark's metered model gateway, exposed via environment variables:

- `DEVICERCA_GATEWAY_URL`: base URL of the model gateway.
- `DEVICERCA_ENTRANT_CONTRACT`: path to a read-only JSON contract file (`/etc/devicerca/entrant.json`).
- `ANTHROPIC_BASE_URL` (for Anthropic API endpoints) or `AWS_ENDPOINT_URL_BEDROCK_RUNTIME` (for AWS Bedrock endpoints): pre-pointed at the gateway.

Your container receives placeholder credentials only. The gateway validates each request against your manifest's declared model list, refuses requests carrying server-side web/search tools or external URL content references, enforces the submission spend ceiling, injects real invoke-only credentials, and forwards the request to the declared provider endpoint.

### Image requirements

- **Digest pinned:** Referenced solely by `@sha256:<64-hex>` digest (no tag beside the digest).
- **No `VOLUME` directives:** Images declaring any `VOLUME` instruction are refused because confinement cannot bound anonymous volumes.
- **Pass-through entrypoint:** If the image defines an `ENTRYPOINT`, it must `exec "$@"` so the pre-run egress verification can execute inside the container.
- **Required utilities on `PATH`:** `bash`, `curl`, `getent`, `openssl`, `python3`, `sha256sum`, and `timeout` (used by the pre-run egress check).

## 2. Validate locally on the public dev set

Before submitting, test your container against the 80-item public dev set:

1. Download the public split from Hugging Face: `https://huggingface.co/datasets/logcat-ai/devicerca-bench`
2. Run your container on the public items, collecting each output as `<item-id>.rca.json` in a reports directory.
3. Validate RCAfile format and run the open local grader from this repository:

```bash
go run ./cmd/devicerca-bench validate -reports <reports-dir>
go run ./cmd/devicerca-bench grade -items <public-items-dir> -reports <reports-dir> -out <scores-dir>
```

Scores from the local CLI are self-run development checks. Official leaderboard columns come only from the maintainers' confined run on the held-out split.

## Manifest reference

Every submission includes a JSON manifest matching [`docs/entrant-manifest.schema.json`](entrant-manifest.schema.json) (`$id: urn:devicerca-bench:entrant-manifest:1`). All 11 top-level fields are required; unknown fields and files over 64 KiB are refused.

| Field | Type / Constraint | Description |
|---|---|---|
| `contract` | `"devicerca-entrant/1"` | Fixed contract version string. |
| `system` | `^[a-z0-9][a-z0-9-]{1,46}[a-z0-9]$` | Column name shown on the leaderboard card. |
| `version` | `^[0-9A-Za-z][0-9A-Za-z.+_-]{0,63}$` | System version string. |
| `image` | `<repo>@sha256:<64-hex>` | Immutable container image digest (no tag). |
| `command` | `string[]` (min 1) | `argv` executed per item inside the container. |
| `models` | `string[]` (min 1, unique) | Model IDs from the supported menu below, matching the declared endpoint's provider. |
| `reasoning_setting` | `^[a-z0-9][a-z0-9 ._-]{0,31}$` | Reasoning/effort setting passed by `command` (e.g., `max`, `high`, `default`). Printed beside the column. |
| `endpoints` | `string[1]` | Exactly one provider endpoint host: `api.anthropic.com` or `bedrock-runtime.<region>.amazonaws.com`. |
| `resources` | object | `{cpus, memory_gib, scratch_gib, pids}` within the caps below. |
| `licence` | SPDX identifier | Licence of the submitted system (e.g., `Apache-2.0`, `MIT`, `Proprietary`). |
| `contact` | email | Maintainer email for submission status and run notifications. |

### Resource limits

| Resource | Minimum | Maximum | Notes |
|---|---|---|---|
| `cpus` | `1` | `8` | Virtual CPUs allocated per item run. |
| `memory_gib` | `1` | `24` | Total container memory limit (GiB). |
| `scratch_gib` | `1` | `8` | Size of each in-memory `/tmp` and `/var/tmp` mount; `2 * scratch_gib` must be strictly less than `memory_gib`. |
| `pids` | `64` | `4096` | Maximum process/thread count. |

### Supported model menu

Only models priced and metered by the benchmark gateway are accepted. Requests naming any undeclared or unlisted model are refused by the gateway.

| Endpoint | Accepted `models` IDs |
|---|---|
| `api.anthropic.com` | `claude-fable-5-2`, `claude-opus-5-5`, `claude-sonnet-5-5`, `claude-haiku-5-5` |
| `bedrock-runtime.<region>.amazonaws.com` | `us.anthropic.claude-fable-5-2`, `us.anthropic.claude-opus-5-5`, `us.anthropic.claude-sonnet-5-5`, `us.anthropic.claude-haiku-5-5`, `us.openai.gpt-6-astra`, `us.openai.gpt-6.2-astra`, `us.openai.gpt-6.3-astra` |

Note: On AWS Bedrock, `us.anthropic.claude-opus-5-5`, `us.anthropic.claude-sonnet-5-5`, `us.anthropic.claude-haiku-5-5`, `us.openai.gpt-6-astra`, `us.openai.gpt-6.2-astra`, and `us.openai.gpt-6.3-astra` run via `bedrock-runtime.us-west-2.amazonaws.com`; `us.anthropic.claude-fable-5-2` runs via `bedrock-runtime.us-east-2.amazonaws.com` (or via `api.anthropic.com` as `claude-fable-5-2`).

### Example `manifest.json`

```json
{
  "contract": "devicerca-entrant/1",
  "system": "acme-rca-agent",
  "version": "1.2.0",
  "image": "ghcr.io/acme/rca-agent@sha256:0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef",
  "command": [
    "/usr/local/bin/acme-rca",
    "--question", "/work/input/question.json",
    "--captures", "/work/input/captures",
    "--schema", "/work/input/report.schema.json",
    "--out", "/work/output/report.rca.json"
  ],
  "models": [
    "us.anthropic.claude-opus-5-5"
  ],
  "reasoning_setting": "max",
  "endpoints": [
    "bedrock-runtime.us-west-2.amazonaws.com"
  ],
  "resources": {
    "cpus": 8,
    "memory_gib": 16,
    "scratch_gib": 4,
    "pids": 1024
  },
  "licence": "Apache-2.0",
  "contact": "benchmarks@example.org"
}
```

## 3. How to submit

Email **`developer@logcat.ai`** with:

- **Subject:** `DeviceRCA-Bench submission: <system> <version>`
- **Attachments / body:**
  1. Your `manifest.json`.
  2. Confirmation that the container passed `devicerca-bench validate` and `grade` on the public dev set (optionally include your self-run public score summary).
  3. **Image access:**
     - **Public registry (open-source or public image):** Ensure the digest in `manifest.json` is pullable from a standard OCI registry (GHCR, Docker Hub, ECR Public, Artifact Registry).
     - **Private registry (proprietary or pre-release image):** Do not publish your image publicly and do not put registry credentials in the initial email. State that the image is private; maintainers will reply with instructions to share a short-lived, read-only pull credential or mirror the digest privately.

## 4. Admission, execution, and limits

- **Cadence:** Up to **4 submissions per calendar month** across the benchmark, at most **1 per entrant**.
- **Inference budget:** Model calls through the benchmark gateway are covered by the maintainers up to a **$1,500 USD spend ceiling per submission**. Once the ceiling is reached, the gateway refuses further calls for that submission.
- **Confinement verification:** Before any scored item runs, an automated egress check runs inside your container to confirm that internet hosts are unreachable, no provider credentials are present in the container, and the gateway refuses server-side web tools and URL content sources.
- **Evaluation:** Every item in the held-out split is run at least twice under a fixed per-run wall-clock limit. Containers are destroyed between runs; no state persists across items.

## 5. What you get back

- **Published results:** Your system's leaderboard column on [logcat.ai/benchmark](https://logcat.ai/benchmark) and in `CARD.md`, reporting **Right and names the fix** and **Right** with 95% Wilson confidence intervals, per-dataset breakdown, median time per item, cost per run, run count and pass spread, reasoning setting, and run date.
- **Status notifications:** Confirmation of admission receipt, any manifest/image/egress-check failures (with the refusal reason), or spend-ceiling/timeout notices sent to `manifest.contact`.
- **Kept private:** Held-out captures, item IDs, answer keys, per-item verdicts, and raw held-out `report.rca.json` files are never returned or published. This protects the integrity of the held-out test set for all entrants.
