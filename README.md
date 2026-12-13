# kagent harness lab

Measurements of the managed `kagent` harness, a bring your own (BYO) harness and Hermes Agent on kagent 1.0.2 with Agent Substrate. The write up is in [docs/choosing-a-harness-for-kagent.md](docs/choosing-a-harness-for-kagent.md).

## Scope and value

**The question.** Can I run Hermes Agent on Kubernetes, and does kagent fit that? Behind it sits a wider one for anyone running agents on kagent 1.x with Agent Substrate: which harness should an agent use, the managed `kagent` harness, your own (BYO), or Hermes?

**What you get.**
- A decision table with measured numbers: reply time, cost per message, image size, memory, scan findings and what you maintain.
- A BYO harness you can build and run, and the manifests for every experiment, so you can repeat each result on your own cluster.
- Findings you can act on: BYO costs about one seventh as much per message as the managed harness on the same task, and a cheap classifier model cuts another 58 percent. Files survive a node loss and memory does not. Hermes is a poor fit for a shared cluster.

**What this is not.** It is not a benchmark. Each number comes from one cluster, a small sample and one model setup, and the post states the sample size. It does not cover kagent releases other than 1.0.2 or any harness not listed.

**Who it is for.** Platform engineers who choose how agents run on kagent, and kagent users who want to know what each choice costs before they build.

## Findings

| | Managed `kagent` | BYO (this repo) | Hermes Agent |
|---|---|---|---|
| Cost per message, same task | $0.0066 | $0.0009, or $0.0004 with a cheap classifier | About $0.032 |
| Plain reply | 1.7 to 2.0 s | 1.3 to 1.7 s | About 18 s (one shot restarts its runtime) |
| Image size | 69.9 MB | 15 MB | 1,175 MB |
| Runs in the worker pool and sandbox | Yes | Yes | No, a plain Deployment |

These are field notes from one cluster, not a benchmark.

## Layout

| Path | Contents |
|---|---|
| [docs/](docs) | The post and its figures |
| [harness/](harness) | The Go BYO harness, its Dockerfile and the test scripts |
| [experiments/](experiments) | One folder per experiment, with manifests and an index of results |

## Run it

1. Build the harness image from `harness/` (see its `Dockerfile.slim`) and push it to a registry your worker pool can read.
2. Pick an experiment folder, replace the `<placeholders>` in its manifests, and apply them with your GitOps tool.
3. Send A2A messages with `harness/a2a.sh` and `harness/one.sh`. The post lists the log lines that hold the timings.

Every experiment ran as a temporary change and was removed afterwards.

## Community

- [Contributing](CONTRIBUTING.md)
- [Security policy](SECURITY.md)
- [Code of conduct](CODE_OF_CONDUCT.md)
- License: [Apache 2.0](LICENSE)
