# Contributing to Aegis

Thank you for your interest in contributing to Aegis! This document outlines the process for contributing code, documentation, rules, and ideas.

## Ways to Contribute

- **Code:** Core components (controller, eBPF, WASM, CLI)
- **Rules:** OWASP Top 10 rules, custom business logic rules
- **Documentation:** Guides, API docs, architecture decisions
- **Testing:** Benchmarks, fuzzing targets, integration tests
- **Community:** Issue triage, discussions, mentoring

## Getting Started

### Prerequisites

- Go 1.23+
- Rust 1.80+
- TinyGo 0.32+
- Kind 0.24+
- kubectl 1.29+
- Helm 3.14+
- Task (https://taskfile.dev)

### Development Setup

```bash
# Clone and enter
git clone https://github.com/Amarilha/aegis.git
cd aegis

# Create dev environment
task dev-setup

# Start dev loop (hot reload)
task dev
```

## Development Workflow

### 1. Pick an Issue

- Check [Good First Issues](https://github.com/Amarilha/aegis/labels/good%20first%20issue)
- Comment to claim it
- Ask questions if unclear

### 2. Create a Branch

```bash
git checkout -b feat/your-feature-name
# or
git checkout -b fix/your-bug-fix
```

### 3. Make Changes

Follow the coding standards below.

### 4. Test Locally

```bash
# Run full CI pipeline locally
task ci

# Or individual stages
task test
task lint
task security
```

### 5. Submit PR

- Fill out the PR template
- Link related issues
- Ensure CI passes
- Request review from maintainers

## Coding Standards

### Go (Controller, CLI)

- Follow [Effective Go](https://go.dev/doc/effective_go)
- Run `golangci-lint` (config in `.golangci.yml`)
- Coverage: ≥ 80% for new code
- Use `go:generate` for code generation
- Document public APIs with godoc comments

### Rust (Data Plane)

- Follow [Rust API Guidelines](https://rust-lang.github.io/api-guidelines/)
- Run `cargo clippy -- -D warnings`
- Use `thiserror` for errors, `anyhow` for application errors
- Document unsafe blocks with `// SAFETY:` comments
- Prefer safe abstractions over raw pointers

### CEL Rules

- Use the rule template in `rules/_template.yaml`
- Test with `task cel-lint`
- Add unit tests in `controller/pkg/compiler/*_test.go`
- Follow naming: `owasp-{category}-{attack}-{number}.yaml`

### Commits

Use [Conventional Commits](https://www.conventionalcommits.org/):

```
feat(controller): add hot reload for CEL rules
fix(ebpf-tc): handle HTTP/2 header parsing
docs(rules): add OWASP A03 SQLi examples
test(bench): add throughput benchmark for 100k req/s
```

## Pull Request Requirements

### Mandatory

- [ ] All CI checks pass
- [ ] Tests added/updated for new functionality
- [ ] Documentation updated (README, docs/, godoc)
- [ ] No breaking changes without migration guide
- [ ] Security review for new attack surface

### Recommended

- [ ] Benchmark results for performance changes
- [ ] Screenshots for UI/CLI changes
- [ ] Changelog entry in `CHANGELOG.md`

## Rule Contribution Guidelines

### Rule Structure

```yaml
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

### Requirements

- **ID format:** `owasp-{category}-{attack}-{NNN}` or `custom-{domain}-{NNN}`
- **Severity:** critical, high, medium, low, info
- **Category:** injection, broken-auth, sensitive-data, xml-external-entities, broken-access-control, security-misconfiguration, xss, insecure-deserialization, vulnerable-components, logging-monitoring
- **Condition:** Valid CEL expression returning bool
- **Test cases:** At least 5 positive (attack) and 5 negative (legitimate) test cases
- **False positive validation:** Must pass against legitimate corpus

### Testing Rules

```bash
# Lint all rules
task cel-lint

# Test specific rule
go test -v -run TestRule_owasp_a03_sqli_001 ./controller/pkg/compiler/...

# Run against OWASP Benchmark
task bench-detection
```

## Code Review Process

1. **Automated checks** must pass (CI)
2. **Maintainer review** - at least 1 approval
3. **Security review** - for data plane changes
4. **Performance review** - for hot path changes
5. **Merge** - squash and merge by maintainer

## Release Process

Releases are automated via GitHub Actions on tags:

```bash
git tag v0.1.0
git push origin v0.1.0
```

This triggers:
- Multi-arch Docker builds
- Cosign signing
- SLSA provenance generation
- Helm chart publishing
- GitHub Release creation

## Community

- **Slack:** [DevSecOps BR](https://devsecopsbr.slack.com) #aegis-waf
- **Discussions:** GitHub Discussions
- **Issues:** GitHub Issues (bugs, features, questions)
- **Security:** GitHub Security Advisories (private)

## Code of Conduct

See [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md).

## License

By contributing, you agree that your contributions will be licensed under the MIT License (see [LICENSE](LICENSE)).