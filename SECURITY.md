# Security Policy

## Supported Versions

| Version | Supported          |
| ------- | ------------------ |
| 0.1.x   | :white_check_mark: |

## Reporting a Vulnerability

We take security vulnerabilities seriously. If you discover a security issue, please report it **privately** via [GitHub Security Advisories](https://github.com/Amarilha/aegis/security/advisories/new).

**Do not** open a public issue for security vulnerabilities.

### What to Include

- Description of the vulnerability
- Steps to reproduce
- Potential impact
- Suggested fix (if any)
- Your contact information for follow-up

### Response Timeline

- **Acknowledgment:** Within 48 hours
- **Initial Assessment:** Within 5 business days
- **Fix Timeline:** Depends on severity (Critical: 7 days, High: 14 days, Medium: 30 days, Low: 60 days)
- **Disclosure:** Coordinated disclosure after fix is released

## Security Features

- **Supply Chain Security:** SLSA Level 2 provenance, cosign keyless signing, SBOM generation
- **Runtime Hardening:** Non-root containers, distroless base images, minimal capabilities, seccomp profiles
- **eBPF Safety:** Kernel verifier validation, CO-RE for portability, bounded loops, no unbounded recursion
- **WASM Sandboxing:** Proxy-WASM ABI, capability-based security, linear memory limits
- **Rule Validation:** CEL sandboxing, cost limiting, static analysis before deployment

## Responsible Disclosure

We follow [Coordinated Vulnerability Disclosure](https://en.wikipedia.org/wiki/Coordinated_vulnerability_disclosure) practices. We will:
1. Acknowledge your report
2. Investigate and validate
3. Develop and test a fix
4. Release patched versions
5. Publish advisory with credit (if desired)

## Bug Bounty

Currently no formal bug bounty program. We offer:
- Public acknowledgment in release notes and SECURITY.md
- Swag (stickers, shirts) for significant findings
- Direct line to maintainers for future collaboration

## Scope

**In Scope:**
- Aegis controller, data plane components (eBPF, WASM), CLI
- CEL compiler and rule evaluation engine
- Helm chart and Kubernetes manifests
- CI/CD pipelines and build infrastructure

**Out of Scope:**
- Underlying kernel eBPF verifier bugs (report to kernel security)
- WASM runtime vulnerabilities (report to Wasmtime/Wasmer)
- Kubernetes/Envoy vulnerabilities (report upstream)
- Third-party dependencies (report to respective maintainers)

## Contact

Security team: security@aegis.example.com (or GitHub Security Advisories)