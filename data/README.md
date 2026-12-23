# Data

Raw results behind the post. All figures come from one cluster in December 2026 on kagent 1.0.2.

| File | Contents |
|---|---|
| `cost-run-timings.csv` | One row per timed message in the cost run: setup, prompt, seconds. 45 rows. |
| `cost-summary.csv` | The per setup totals from the LiteLLM spend log: model calls, tokens, computed cost per message, median seconds. |
| `hermes-timings.csv` | The eight timed Hermes runs. `returned_answer_text` is `no` when the reply started with a session ID line. The log kept only the first 50 characters, so an answer can follow that line. |

The costs are LiteLLM computed figures, not an invoice. Token counts per call come from the spend log, tagged per agent, with caching off.
