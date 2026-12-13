# Security policy

This repository holds experiment manifests, a small test harness and a write up. It is not a production service.

## Report a vulnerability

Use GitHub private vulnerability reporting: open the Security tab of this repository and choose "Report a vulnerability". Do not open a public issue for a security problem.

We aim to acknowledge a report within 5 working days.

## What is in scope

- The Go harness in `harness/` and its Dockerfile.
- The manifests in `experiments/`, for example a setting that grants more access than its comment says.

Findings about kagent, Agent Substrate or Hermes Agent belong to those projects. Report them upstream.

## Secrets

The manifests contain no credentials. Never commit an API key, a token or a registry address with a real account ID. Report any you find as a vulnerability.
