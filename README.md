# Aegis

**WAF-as-Code for Cloud-Native** — Declarative rules (CEL), eBPF/WASM execution, GitOps-native, sub-5ms p99 latency.

[![CI](https://github.com/Amarilha/aegis/actions/workflows/ci.yml/badge.svg)](https://github.com/Amarilha/aegis/actions/workflows/ci.yml)
[![Go Report Card](https://goreportcard.com/badge/github.com/Amarilha/aegis)](https://goreportcard.com/report/github.com/Amarilha/aegis)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)
[![Slack](https://img.shields.io/badge/Slack-DevSecOps%20BR-%234A154B?logo=slack)](https://devsecopsbr.slack.com)

---

## Why Aegis?

Traditional WAFs fail cloud-native environments in three dimensions:

| Dimension | Traditional WAFs | Aegis |
|-----------|------------------|-------|
| **Performance** | Userspace, context-switch overhead, regex-heavy | **eBPF XDP/TC + WASM** — kernel fast-path, sub-ms overhead |
| **Operability** | Opaque rules, vendor lock-in, no GitOps | **CEL rules as code** — versioned, PR-reviewed, CI-validated |
| **Extensibility** | Signatures only, no business logic | **CEL macros** — express "premium user ≠ admin access" as code |

---

## Architecture

```
┌─────────────────────────────────────────────────────────────────┐
│                      CONTROL PLANE (Go)                         │
│  Git Watcher → CEL Compiler → WASM/eBPF Builder → Hot Reload   │
└─────────────────────────────┬───────────────────────────────────┘
                              │ gRPC / ConfigMap
        ┌─────────────────────┼─────────────────────┐
        ▼                     ▼                     ▼
┌───────────────┐     ┌───────────────┐     ┌───────────────┐
│  eBPF XDP     │     │  eBPF TC      │     │  WASM/Envoy   │
│  (Fast Path)  │     │  (L7 Parse)   │     │ (Deep Inspect)│
└───────────────┘     └───────────────┘     └───────────────┘
        │                     │                     │
        └─────────────────────┼─────────────────────┘
                              ▼
                 ┌───────────────────────────┐
                 │    OBSERVABILITY PLANE    │
                 │  Prometheus + OpenTelemetry│
                 └───────────────────────────┘
```

---

## Rule DSL (CEL + YAML)

```yaml
# rules/owasp-a03-injection.yaml
version: "aegis/v1alpha1"
metadata:
  id: "owasp-a03-sqli-001"
  name: "SQL Injection - Union Based"
  severity: "critical"
  category: "injection"
  tags: ["owasp-a03", "sqli", "union"]
spec:
  condition: |
    request.path.matches(".*/api/.*") &&
    (request.query.has("id") || request.body.has("id")) &&
    (request.query["id"].matches("(?i)union.*select") ||
     request.body["id"].matches("(?i)union.*select"))
  action: "block"
  response:
    status: 403
    body: '{"error": "Blocked by Aegis", "rule_id": "owasp-a03-sqli-001"}'
```

**Key features:**
- **CEL expressions** — type-safe, sandboxed, fast evaluation
- **Per-rule observability** — hits, blocks, latency, FP/FN estimates
- **Hot reload < 500ms** — zero connection drop
- **Supply chain signed** — cosign/Sigstore, SLSA Level 2

---

## Quickstart

```bash
# 1. Install CLI
go install github.com/Amarilha/aegis/cmd/aegisctl@latest

# 2. Kind dev cluster (requires Linux 5.10+ for eBPF)
aegisctl dev up

# 3. Deploy Aegis
aegisctl deploy --rules ./rules

# 4. Test
curl -H "Host: api.example.com" http://localhost:8080/api/users?id=1%20union%20select%20*%20from%20users
# → 403 Blocked by Aegis
```

---

## Performance Targets

| Metric | Target | Validation |
|--------|--------|------------|
| Throughput | ≥ 50k req/s/core | `wrk` / `hey` on kind/k3s |
| Latency overhead (p99) | < 5ms | Mixed workload (legit + attack) |
| CPU at 50k req/s | ≤ 15% core | `kubectl top`, `bpftool` |
| Memory (WASM pod) | ≤ 200MB | `kubectl top` |
| Hot reload | < 500ms | Graceful reload under load |
| Detection rate | > 95% OWASP Benchmark | Automated CI pipeline |
| False positive rate | < 2% legit corpus | Custom 10k req corpus |

---

## Components

| Component | Language | Role |
|-----------|----------|------|
| `aegis-controller` | Go | Control plane: Git sync, CEL compile, WASM build, distribution |
| `aegis-ebpf-xdp` | Rust (aya-rs) | Fast path: L3/L4 filter, IP allow/deny, rate limit |
| `aegis-ebpf-tc` | Rust (aya-rs) | L7 HTTP parser: headers, query, path, method extraction |
| `aegis-wasm` | Rust (tinygo) | Deep inspection: body parsing, CEL eval, regex (RE2) |
| `aegisctl` | Go | DX CLI: `test`, `lint`, `bench`, `deploy`, `logs` |
| `aegis-helm` | Helm | K8s distribution: DaemonSet, Deployment, CRDs, RBAC |

---

## Development

```bash
# Prereqs: Go 1.23+, Rust 1.80+, tinygo 0.32+, kind, kubectl, helm, task
task dev-setup    # Creates kind cluster, loads images
task dev          # Hot-reload dev loop
task test         # Unit + integration tests
task ci           # Full CI pipeline (lint, test, build, security, sign)
task bench        # Run benchmarks
```

---

## Project Structure

```
aegis/
├── .github/workflows/     # CI/CD pipelines
├── charts/aegis/          # Helm chart
├── crds/                  # Kubernetes CRDs (Rule, RuleSet, Policy)
├── controller/            # aegis-controller (Go)
├── data-plane/            # eBPF (XDP/TC) + WASM (Rust)
├── cli/                   # aegisctl (Go)
├── benchmarks/            # Benchmark suites & datasets
├── tests/                 # Unit, integration, e2e, fuzzing, property
├── scripts/               # Dev helpers (kind, profiling, local dev)
├── docs/                  # Architecture, guides, rule authoring
├── Taskfile.yml           # Task runner (primary)
├── Makefile               # Legacy wrapper
├── go.work                # Go workspace
├── Cargo.toml             # Rust workspace
└── LICENSE                # MIT
```

---

## Roadmap

- [ ] **v0.1** — Core: CEL compiler, eBPF TC HTTP parser, WASM module, hot reload
- [ ] **v0.2** — Pipeline: CEL lint, fuzzing, OWASP Benchmark, Helm chart
- [ ] **v0.3** — Hardening: Security audit, SLSA Level 2, cosign, SBOM
- [ ] **v1.0** — Production: Multi-cluster, rule marketplace, Grafana dashboards

---

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md) and [GOVERNANCE.md](GOVERNANCE.md).

**Security issues:** See [SECURITY.md](SECURITY.md) — responsible disclosure via GitHub Security Advisories.

---

## License

MIT License — see [LICENSE](LICENSE).

> **Aegis** — The shield that moves at kernel speed.