# kagent harness lab (2026-12)

Experiments that compare the managed `kagent` harness, a bring your own (BYO) harness and Hermes Agent on kagent 1.0.2 with Agent Substrate.
Write up: [../docs/choosing-a-harness-for-kagent.md](../docs/choosing-a-harness-for-kagent.md).

This folder is an archive. No ArgoCD app reads it, so nothing here deploys. Every experiment ran as a temporary Application and was removed after the test. The manifests stay here so you can run them again.

## Experiments

| Folder | What it ran | What it tested | Result |
|---|---|---|---|
| `01-lab-agents/` | Managed, BYO, upstream BYO floor, `claude`, `codex` and memory agents, in one Application | Message cost in time, state survival, state size, restore, concurrency, memory | See the post |
| `02-node-loss-restore/` | `lab-byo-x` on its own 2 worker WorkerPool, plus a higher Karpenter limit | Restore on a different node | Same node 0.4 to 0.6 s. New node 1.4 to 2.1 s, with 0.7 to 0.8 s of download |
| `03-failure-modes/` | Three broken agents: missing model config, missing image digest, wrong command | The Agent status text | `ReferenceResolutionFailed`, `GoldenActorCrashed` with and without a cause |
| `04-sandbox-probe/` | A `claude` harness agent that runs shell checks in its own sandbox | The sandbox, from a kagent shipped harness | Isolation rows match BYO. Root mounts writable and a shell is present |
| `05-token-cost/` | Three agents with their own LiteLLM tags: managed, BYO on Sonnet, BYO with Haiku on the classify step | Dollar cost per message, same task | Managed $0.0066, BYO $0.0009, BYO with Haiku $0.0004 per message |
| `06-hermes/` | Hermes Agent as a plain Deployment with one narrow network policy to LiteLLM | Image pull, idle and working memory, chat latency | 43 s image pull, 32 to 34 MiB idle, 666 MiB per reply, 1.2 GiB at cold start. Killed by OOM at a 1 Gi limit. A one shot reply took a median 18.3 s (8 runs), about $0.032 per call. It needed one temporary ingress rule on the LiteLLM service for the Hermes pod, removed afterwards. |
| `../harness/` | The Go BYO harness, its Dockerfile and the test scripts | Source for every BYO result | `CLASSIFY_MODEL` picks a cheaper model for the classify step |

## Agents

| Agent | What it is |
|---|---|
| `lab-managed` | Managed `kagent` harness, baseline |
| `lab-byo` | Our BYO harness: classify, branch, answer, a turn counter in `/data`, one MCP tool, and probes |
| `lab-byo-floor` | Upstream BYO test server, no model call |
| `lab-claude`, `lab-codex` | The `claude` and `codex` harness types |
| `lab-memory` | Managed harness with `spec.kagent.memory` and a Titan v2 embedding config |
| `lab-byo-x` | `lab-byo` on its own worker pool |
| `cost-managed`, `cost-byo-sonnet`, `cost-byo-mix` | The cost experiment agents |
| `hermes-lab` | Hermes Agent, not a kagent harness |

## To run an experiment again

1. Move the experiment's `application.yaml` (or `01-lab-agents/kagent-lab.application.yaml`) to `workloads/apps/`. Copy its folder to the path the Application watches, `workloads/config/<folder>`.
2. The BYO images live in ECR repos named `substrate-*`. The digests in the harness files are the lab builds. Rebuild from `../harness/` with `Dockerfile.slim` if a digest is gone. `lab9` adds `CLASSIFY_MODEL`.
3. `02-node-loss-restore/` needs the `substrate` NodePool limit raised to 6 CPU and 24 Gi in `your Karpenter NodePool for the worker nodes`, and a manual sync of the `substrate` app. Workers need the `kagent.dev/worker-pool-name` label. Revert both after the test.
4. `06-hermes/` needs its egress policy and a memory limit of 3 Gi. It also needs an ingress rule on the LiteLLM service for the `<runtime-namespace>` namespace, or a move into an allowed namespace. For the timed runs we added a temporary ingress rule for the Hermes pod and removed it after the test. Set `model_catalog.enabled: false` in the Hermes config to stop its startup calls to the internet.
5. Remove the Application when you finish.

## Platform changes the memory test needs

Memory does not work without them.

- A pgvector `Extension` in your kagent database manifest.
- `config.database.vectorEnabled: true` and `vectorSchema: public` in your kagent Helm values. Install pgvector first, or the controller will not start.
- `amazon.titan-embed-text-v2:0` in the LiteLLM values, with `additional_drop_params: ["dimensions"]`.

## Left outside git

ECR repos `substrate-kagent-byolab` (with tags `lab8` and `lab9`) and `kagent-byolab`, and two stray tags in `substrate-managed-agents`.
