# Data

Raw results behind the post. All figures come from one cluster in December 2026 on kagent 1.0.2.

| File | Contents |
|---|---|
| `cost-run-timings.csv` | One row per timed message in the cost run: setup, prompt, seconds. 45 rows. |
| `cost-summary.csv` | The per setup totals from the LiteLLM spend log: model calls, tokens, computed cost per message, median seconds. |
| `hermes-timings.csv` | The eight timed Hermes runs. `returned_answer_text` is `no` when our log recorded the session ID line in place of the answer. Hermes prints the answer to standard output and the session ID line to standard error, and our script kept one line of the merged output. |
| `hermes-rerun-output.txt` | The full output of eight later one shot calls with the same Hermes version, against a simulated model endpoint. Each reply holds a session ID line and the answer, and their order changes from run to run. |

The costs are LiteLLM computed figures, not an invoice. Token counts per call come from the spend log, tagged per agent, with caching off.
