# Running Hermes on Kubernetes? What fits on kagent instead

By Gabriel Arcas | December 2026 | Code, manifests and test harness: [kagent-harness-lab](https://github.com/agi1clj/kagent-harness-lab)

Teams that try [Hermes Agent](https://github.com/NousResearch/hermes-agent) next to [kagent](https://github.com/kagent-dev/kagent) keep asking two things: can we run Hermes on Kubernetes, and does kagent fit that? The short answer is that most agents do not need Hermes's heavy runtime. The managed kagent harness, or a small bring your own (BYO) harness, usually fits better and costs less. Every agent on kagent 1.x with [Agent Substrate](https://github.com/agent-substrate/substrate) runs inside a harness, the container image that holds the agent loop. We ran Hermes as a plain Kubernetes Deployment, built a small BYO harness, and measured both next to the managed harness on a live cluster. Hermes is not a kagent harness. Its README and install page target a laptop, a small VPS or Docker and do not mention Kubernetes, so this was an experiment, not a supported setup.

## In short

- **Hermes on Kubernetes is possible, but it is the heavy option.** It ran as a plain Deployment outside the sandbox: a 1,175 MB image, about 18 s per reply and about $0.032 per message in our runs, against 1.7 to 2.0 s and $0.0066 for the managed harness. Choose it only when you need its chat channels and cron.
- **Start with the managed harness.** It needs no image of your own. Move to BYO when you need your own loop, language or framework.
- **The prompt and the model choice drive the cost.** In a controlled run of 15 identical messages, managed cost $0.0066 per message, BYO on Sonnet $0.0009, and BYO with a cheap model on the classification step $0.0004 (Claude Haiku 5.5 decides what kind of message it is, Sonnet writes the answer). The managed prompt is about 2,900 tokens a call. Ours is 40 to 70.
- **State survives, memory does not.** Files in `/data` come back after every message. Process memory does not.
- **Budget for the platform.** Every message costs 0.84 to 0.97 s before any model work, and 2 of 30 new conversations were rejected even at low load.

*Run on our own platform. Tested on kagent 1.0.2 in December 2026. We have no affiliation with the kagent project.*

![Cost per message for the managed harness, BYO and Hermes](images/cost-per-message.svg)

These are field notes from one cluster, not a benchmark. The official kagent docs describe these options but publish no latency, cost or memory figures, so these numbers are new. Latency figures use five to nine messages each.

## What we ran

| | |
|---|---|
| Platform | kagent [1.0.2](https://github.com/kagent-dev/kagent/releases/tag/v1.0.2), Agent Substrate, gVisor sandbox |
| Cluster | One EKS cluster with a shared worker pool. For the node tests we added a temporary second pool, then removed it. |
| Model | Claude Sonnet 5.5 through a LiteLLM route, the same for every agent unless noted |
| Agents | Managed, our BYO harness (Go, one fixed workflow, one MCP tool), the upstream BYO test server, the `claude` and `codex` harnesses, and Hermes Agent v1.0.3 as a separate Deployment |

Our BYO harness is small, so it does less than the managed runtime.

## Side by side

| | Managed `kagent` | BYO (ours) | Hermes Agent |
|---|---|---|---|
| Who builds and patches the image | kagent | You | The Hermes project. You run it. |
| How it runs | A kagent Harness in the worker pool | A kagent Harness in the worker pool | A plain Kubernetes Deployment, not a kagent harness |
| Sandbox and snapshots | Yes | Yes | No, a pod of its own |
| Who decides the steps | The model | Your code | Hermes |
| Plain reply | 1.7 to 2.0 s | 1.3 to 1.7 s | About 18 s, because each one shot run restarts its runtime |
| One MCP tool call | 3.1 to 3.3 s | 1.7 to 1.9 s | Not tested |
| Cost per message, same task, as LiteLLM computes it | $0.0066 | $0.0009, or $0.0004 with a cheap classifier | About $0.032, with about 14,500 prompt tokens a call |
| Image size | 69.9 MB | 15 MB | 1,175 MB |
| User, shell | 65532, no shell | 65532, no shell | 10000, shell |
| [Trivy](https://github.com/aquasecurity/trivy) critical, high, medium | 0 | 0 | 6 critical, 594 high, 2,974 medium |
| Setup | One Harness field | Build an image, pin the digest, write the Harness | A Deployment you run, plus network rules |
| Take it when | Tools, memory, skills and A2A are enough | You need your own loop, language or framework | You need chat channels and cron |

Hermes pulled its image in 43 s on a fresh node. Its supervisor idled at 32 to 34 MiB. Eight timed one shot runs took 17.9 to 18.8 s, with a median of 18.3 s, after a 47 s warm-up run. Our log showed an answer for five runs and only a session ID line for three. The cause was our own logging. Hermes prints the answer to standard output and a session ID line to standard error, and our script merged the two streams and kept one line. In a later rerun of the same Hermes version against a simulated model endpoint, all eight replies held both lines, and their order changed from run to run. The full output is in [`data/hermes-rerun-output.txt`](../data/hermes-rerun-output.txt). The LiteLLM log also shows one successful model call for each of the eight December runs. The 18 s is mostly Hermes restarting its runtime on every `--oneshot` call, so a long running session would be faster, and we did not measure one. Its memory peaked at 666 MiB during a reply and at about 1.2 GiB at cold start, and the container was killed for memory at a 1 GiB limit. To measure it we had to add an ingress rule for one pod on the LiteLLM service, because the service accepts calls only from approved namespaces. We removed the rule afterwards.

## What a message costs in time

A BYO message took about 1.4 s. The model took 0.57 s. The platform took the rest: a restore of 0.4 to 0.5 s and about 0.4 s of routing. The checkpoint runs after the reply, so the client does not wait for it.

![Where one BYO message spends its time](images/byo-message-waterfall.svg)

The upstream test server makes no model call. Its messages took 0.84 to 0.97 s, which is the platform cost alone. Plan for that floor on every message, whatever your loop does. A 45 s gap between messages did not change it.

The BYO advantage on tool calls is not "BYO is faster". In BYO, our code calls the tool when the message starts with `tool:`. In managed, the model chooses the tool, which costs an extra model round trip.

## What a message costs in money

We ran the same prompts through three setups on the same Sonnet 5.5 route, each agent with its own LiteLLM tag, caching off. Each row shows a 10 message run ("Say hello in five words.") or a 5 message run ("In one sentence, what is a Kubernetes pod?"), all in fresh conversations. The costs are LiteLLM's computed figures, not an invoice.

| Prompt | Setup | Model calls | Prompt tokens | Completion tokens | Cost per message | Median time |
|---|---|---|---|---|---|---|
| Hello | Managed | 10 | 28,690 | 133 | $0.0065 | 1.86 s |
| Hello | BYO, Sonnet for both steps | 20 | 660 | 747 | $0.0010 | 2.38 s |
| Hello | BYO, Haiku classifies, Sonnet answers | 20 | 660 | 180 | $0.0002 | 1.95 s |
| Pod question | Managed | 5 | 14,395 | 269 | $0.0069 | 1.97 s |
| Pod question | BYO, Sonnet for both steps | 10 | 430 | 294 | $0.0008 | 2.17 s |
| Pod question | BYO, Haiku classifies, Sonnet answers | 10 | 430 | 295 | $0.0007 | 2.06 s |

Over all 15 messages the cheap classifier cost $0.0004 per message, against $0.0009 for BYO on Sonnet (58 percent less) and $0.0066 for managed (about 7 times the BYO Sonnet cost, 17 times the cheap classifier cost). Both BYO setups classified every message the same way, so the saving does not come from skipping work.

Two reasons explain the gap. The managed harness sends about 2,900 prompt tokens on every call, against 40 to 70 for ours. And the Sonnet classifier ignored the "answer with one word" instruction. It produced 606 completion tokens over 15 calls, against 45 for Haiku. The classification step cost $0.0081 on Sonnet and $0.0001 on Haiku.

Our BYO prompts are tiny because the task is simple. A real agent carries a bigger prompt, so do not read the gap as a fixed ratio.

Over the whole lab window, the spend log also priced the other harnesses per call:

| Harness | Model | Calls | Prompt tokens per call | Cost per call |
|---|---|---|---|---|
| `claude` harness | Claude Haiku 5.5 | 12 | about 42,000 | $0.0023 |
| `codex` harness | GPT 6.2 | 8 | about 7,300 | $0.0073 |

Those untagged calls were attributed by client library and time, so treat them as an estimate.

### Where tokens can be saved

The prompt drives the price, so the savings come from sending less and from sending it to a cheaper model. In order of expected size:

1. **Route each step to the cheapest model that can do it.** In BYO, the classification call can run on a small model and only the answer on a larger one. In our run, Claude Haiku 5.5 gave each message a one word label and Claude Sonnet 5.5 wrote the reply. In our run this cut cost per message by 58 percent. Part of that came from the small model obeying a short output instruction that Sonnet ignored, so a hard output cap on the big model would also capture some of the saving. The managed harness uses one model per agent.
2. **Skip the model call when code can decide.** A fixed branch in a BYO workflow saves a whole call, and its latency with it (1.7 to 1.9 s for a tool call, against 3.1 to 3.3 s in managed).
3. **Trim the managed prompt.** Fewer tools and a shorter system prompt cut the roughly 2,900 tokens a call carries. This needs no BYO and is the cheapest fix.
4. **Use prompt caching.** Both harnesses can set cache points. An earlier internal tagging study saw the price per million tokens fall 45 percent after we added them, and we believe caching was the cause. Our spend log has no cache token counts, so we cannot prove it.

Only the first two need your own loop. The last two work with the managed harness too.

## Files survive, memory does not

The platform keeps one actor for each conversation. Each message restores the actor, runs it, checkpoints it and suspends it, so an idle conversation holds no running process. The snapshot is marked `fidelity: volumes`, which the kagent docs call the Data scope. It saves the files in `/data` and not the process memory. Read the platform's suspend and resume wording as "your files come back, your process does not".

We proved it with two counters, one in memory and one in a file under `/data`. Three messages in one conversation gave this:

| Message | file counter (`/data`) | memory counter |
|---|---|---|
| 1 | 1 | 1 |
| 2 | 2 | 1 |
| 3 | 3 | 1 |

![Sequence of one message through kagent and Substrate](images/byo-message-sequence.svg)

State has a price. We wrote random data into `/data` and measured the restore, the checkpoint and the next message. These restores ran on the node that held the snapshot.

| Data in `/data` | Restore | Checkpoint | Next message right after | After a 6 s wait |
|---|---|---|---|---|
| 1 MB | 0.41 s | 0.08 to 0.12 s | 0.88 s | not run |
| 50 MB | 0.43 s | 0.54 to 0.72 s | 1.40 s | not run |
| 200 MB | 0.44 s | 1.05 to 1.19 s | 1.96 s, 1.96 s, 3.92 s | 0.90 s, 0.99 s |

The restore stays flat at about 0.4 s. The checkpoint grows with the volume, because it saves the whole volume again even when nothing changed. A message that arrives during a checkpoint waits for it, which is why the 200 MB row shows 3.92 s once.

**Restore on another node.** An actor stays on one node. In 61 restores none moved, and replacing a worker pod did not move one: the node keeps the snapshot. After we deleted the node, three actors with 200 MB restored from S3 in 1.4 to 2.1 s (0.7 to 0.8 s of download), against 0.4 to 0.6 s locally. The first message took 2.2 to 3.8 s. We would keep `/data` small.

## Limits you will meet, and the other harness types

**Sandbox.** We probed from inside a live BYO actor, and again through the `claude` harness, which kagent ships and which runs in the same worker pool.

| Probe | BYO | `claude` harness |
|---|---|---|
| User | UID 65532, no shell | UID 65532, `bash` present |
| Root file system | Read only | Mounted writable (overlay) |
| Model key in the environment | Placeholder only. The egress gateway swaps it for the real key. | Not read |
| Public website, GitHub API | DNS lookup failed | DNS lookup failed |
| Cloud metadata IP | No route | Not tested |
| Kernel | `Linux 4.19.0-gvisor` | `Linux 4.19.0-gvisor` |
| Capabilities | All sets empty except the bounding set | Effective, permitted and inheritable sets empty |
| Mount attempt | `operation not permitted` | Not run |
| `/dev/mem`, `/proc/kcore` | Do not exist | Do not exist |
| `/data` | A tmpfs mount | A tmpfs mount |

The isolation rows match. The differences come from the harness image. These ran with our lab egress policy, so a looser policy changes the network rows.

**Concurrency.** We sent 10 new conversations at once. 8 worked, with the slowest at 6.9 s. 2 were rejected with `input was not accepted; retry after the session becomes available`. 2 of 30 conversations sent one at a time were rejected too. Clients should retry.

**Empty replies.** 1 of 20 BYO workflow replies came back with no text, even though both model calls had finished. Check for empty text in your own harness.

**Tool failures.** We later ran a component test of the harness tool function against a test server ([`harness/tool_failure_test.go`](../harness/tool_failure_test.go)). It is not an end to end A2A test. A refused connection fails the task at once and returns the error text. A tool that does not answer fails the task after 20 seconds. An error that the tool reports inside its result comes back as normal output, because our harness does not check for it. There is no retry in any of these cases.

**Failures.** We deployed three broken agents and read the Agent status.

| Fault | What the Agent status says |
|---|---|
| Model config does not exist | At once: `ReferenceResolutionFailed` |
| Image digest does not exist | `GoldenActorCrashed: could not pull image` |
| Wrong `command` in the Harness | `GoldenActorCrashed` and no cause |

A failed golden build retries with a growing delay, from 13 s to over 4 minutes. For a wrong command you must read the platform logs. A lab worker pool without the `kagent.dev/worker-pool-name` label was never chosen, and the only message was `no worker has room for the actor`.

### Other harness types and memory

The `claude` and `codex` harnesses take an empty `spec.claude: {}` or `spec.codex: {}`, and the credential comes from the Agent's model config. Both answered through our LiteLLM route, and both reached Ready, so their golden snapshots built. Warm messages took about 5.1 s (claude) and 3.9 s (codex), five each.

The memory feature (`spec.kagent.memory`) needed three things:

- `config.database.vectorEnabled: true` in the Helm values. With it on, the controller refuses to start unless pgvector is installed, so install pgvector first.
- pgvector in the controller database. We used a Crossplane `Extension` resource, because the database role is not a superuser.
- An embedding model on the model route. Titan v2 accepts 256, 512 or 1024 dimensions, kagent asks for 768, and Bedrock returned a 400 until LiteLLM dropped the `dimensions` parameter for that model.

Then it worked. A fact told in one conversation came back in two new conversations, both correct. A save took 3.0 to 3.2 s. A message that searches memory took 3.2 to 4.0 s in a fresh conversation, against 1.8 to 2.0 s for a plain message on the same agent.

## Managed or BYO: how to decide

Read the rows in order and stop at the first one that fits your agent.

| If your agent... | Use | Why | What it costs you |
|---|---|---|---|
| Needs tools, memory, skills and A2A | Managed `kagent` harness | No image to build, patch or pin. Memory worked after three setup steps. | The model chooses each tool, so a tool call took 3.1 to 3.3 s against 1.7 to 1.9 s in our BYO. The loop is not yours to change. |
| Should behave like Claude Code or Codex, with sandbox isolation | The `claude` or `codex` harness | A one line spec (`claude: {}` or `codex: {}`), and the credential comes from the Agent's model config | Slower per message in our runs: about 5.1 s (claude) and 3.9 s (codex), five messages each |
| Follows a fixed workflow, needs your own loop, another language, or an existing framework behind A2A | BYO | Full control. Our workflow answered in about 1.4 s, and the code decides steps you can fix in advance. | You own the image: rebuilds, a pinned digest, retests on every kagent upgrade. The A2A contract is private. |
| Is a personal assistant with chat channels and cron | [Hermes Agent](https://github.com/NousResearch/hermes-agent), outside the worker pool | It brings its own channels and scheduler | A 1,175 MB image and a pod you run yourself, outside the sandbox and snapshots |

If two rows fit, take the earlier one. Each later row means more work and more upkeep. Hermes is not a fit for the worker pool because it is a long running assistant with its own channels, scheduler and 1,175 MB image, while kagent harnesses are short lived actors that restore, answer and suspend on every message.

BYO and managed share the same 3 unrated Go library advisories, so with BYO you own the rebuild when they change. BYO is iterative: each step is a rebuild, a new digest and a GitOps sync. The A2A contract is private, so an image built for one release may need changes for the next.

![Decision flow: which harness fits your agent](images/decision-flow.svg)

This is the whole BYO setup. Values in angle brackets are placeholders.

```yaml
apiVersion: api.kagent.dev/v1alpha3
kind: Harness
metadata:
  name: lab-byo
spec:
  byo: {}
  workload:
    image: <registry>/<repository>@sha256:<64 hex>
    command: ["/app"]
  substrate:
    workerPoolRef:
      name: kagent
    snapshotPolicy:
      location: s3://<snapshot-bucket>/kagent/
```

The Agent points at it with `harnessRef`. The API rejects an image referenced by tag. The upstream test server reads `/config/config.json`, which kagent writes for the harness, and serves A2A on port 80. Check the BYO page of the kagent docs for the current contract. The upstream [test server](https://github.com/kagent-dev/kagent/tree/v1.0.2/go/core/test/byoa2a) is the best starting point.

## What we did not measure

- A Hermes tool call, and a long running Hermes session. Our 18 s figure is for one shot runs only.
- Any cluster other than ours, any model other than Claude Sonnet 5.5 (and Haiku for the classifier), and any kagent release other than 1.0.2.
- Large samples. Latency figures use five to nine messages, and the cost run used 15.
- Prompt caching. We believe it saves money, but our spend log has no cache token counts.
- Real agent prompts. Ours are small, so the cost gap between managed and BYO will be smaller for a real agent.

## Reproduce it

- Raw data: [`data/`](../data) holds every timed message from the cost run, the eight Hermes runs, and the summary table behind the cost figures.
- Sizes: `docker buildx imagetools inspect --raw <image>`. Vulnerabilities: `trivy image --image-src remote --scanners vuln <image>`.
- Build: use `go/core/test/byoa2a/main.go` from the kagent repository on a static base. Our workflow harness, Dockerfile and test scripts are in the [`harness/`](../harness) folder of this repository.
- Messages: send an A2A `SendMessage` to `POST /agents/<namespace>/<agent>` on the controller, with headers `A2A-Version: 1.0` and `X-User-Id`. Leave out `contextId` on the first message, then reuse the one in the reply.
- Timing: read `Restore timing breakdown`, `Checkpoint timing breakdown` and `Image pulled into layer cache` in the atelet logs. The `ate.snapshot.kind` field is `local` or `latest`, and `latest` includes the download.

## Conclusion

So, can you run Hermes on Kubernetes, and does kagent help? You can run it as a plain Deployment, but kagent's sandbox, snapshots and worker pool do not apply to it. What kagent offers instead is two harnesses that cover most agents with less weight. Pick by the job, not by the name. Each option fits a different job, and the numbers show where the line falls.

| The numbers that decide | Managed `kagent` | BYO (ours) | Hermes Agent |
|---|---|---|---|
| Where it runs | Worker pool, sandbox, snapshots | Worker pool, sandbox, snapshots | A plain Deployment, outside the sandbox |
| Cost per message | $0.0066 | $0.0009, or $0.0004 with a cheap classifier | About $0.032 |
| Image size | 69.9 MB | 15 MB | 1,175 MB |
| Critical, high, medium findings | 0 | 0 | 6, 594, 2,974 |
| Memory | Shared worker | Shared worker | 666 MiB per reply, 1.2 GiB at cold start, 32 to 34 MiB idle |
| You maintain | Nothing | The image | The pod, its policies and its memory |

Our reading is that Hermes is built for one person's laptop or VPS, not for a shared cluster with network policies. The project documents a laptop, a small VPS and Docker, and does not mention Kubernetes. On our cluster it needed 1.2 GiB at start, a custom egress policy, an ingress exception on a platform service, and a scan result in the thousands. A reply took about 18 s and cost about $0.032, against 1.7 to 2.0 s and $0.0066 for the managed harness. The managed and BYO harnesses fit the cluster because they were built for it.

- With BYO, build a small non root image with no shell, pin it by digest, and retest it on every kagent upgrade.
- BYO cost about 7 times less per message than managed in our controlled run, mainly because its prompt is small. A cheap model on the classification step cut BYO cost by another 58 percent, which makes it about 17 times less than managed. Those two savings, and skipping calls that code can decide, need your own loop.
- The isolation held in every probe: no secret in the sandbox, no public DNS, a gVisor kernel.

*Last verified: December 2026 on kagent 1.0.2. Changes after publication: none yet.*

Sources: [kagent](https://github.com/kagent-dev/kagent), [kagent docs](https://kagent.dev/docs), [Agent Substrate](https://github.com/agent-substrate/substrate), [kagent's Substrate releases](https://github.com/kagent-dev/substrate), [A2A specification](https://a2a-protocol.org/latest/specification/), [Hermes Agent](https://github.com/NousResearch/hermes-agent), [Trivy](https://github.com/aquasecurity/trivy), [gVisor](https://gvisor.dev).
