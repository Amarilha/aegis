# Governance

## Project Governance Model

Aegis follows a **benevolent dictator for now (BDFN)** model transitioning to a **meritocratic governance** model as the community grows.

## Roles

### Maintainers
- **Lead Maintainer:** Igor Amarilha (@Amarilha) - final decision authority
- **Core Maintainers:** Contributors with sustained, significant contributions
- **Component Maintainers:** Owners of specific subsystems (controller, eBPF, WASM, CLI, docs)

### Contributors
Anyone who contributes code, documentation, rules, tests, or community support.

## Decision Making

### Technical Decisions
- **RFC Process:** Major changes require an RFC (Request for Comments)
- **Consensus Seeking:** Maintainers discuss until rough consensus
- **Final Authority:** Lead Maintainer decides if consensus cannot be reached

### RFC Process

1. **Open RFC:** Create issue with `[RFC]` prefix
2. **Discussion:** 2-week minimum discussion period
3. **Implementation:** Author implements (or assigns)
4. **Review:** Standard PR review
5. **Merge:** Maintainer merges

### RFC Template
```markdown
# RFC: [Title]

## Summary
One paragraph summary of the proposal.

## Motivation
Why are we doing this? What problem does it solve?

## Detailed Design
Technical details, API changes, migration path.

## Drawbacks
Why should we NOT do this?

## Alternatives
What other approaches were considered?

## Prior Art
Similar solutions in other projects.

## Unresolved Questions
Open questions needing community input.
```

## Adding Maintainers

### Criteria
- **Sustained contribution:** 6+ months of regular contributions
- **Technical competence:** Demonstrated expertise in relevant area
- **Community trust:** Positive interactions, helps others
- **Alignment:** Shares project vision and values

### Process
1. Existing maintainer nominates via private discussion
2. Consensus among current maintainers
3. Invitation extended
4. Public announcement

## Removing Maintainers

### Grounds
- Extended inactivity (12+ months)
- Violation of Code of Conduct
- Actions harmful to project

### Process
1. Private discussion among maintainers
2. Consensus decision
3. Private notification
4. Access revoked

## Security Governance

### Security Team
- Lead Maintainer + 2 Core Maintainers
- Responsible for vulnerability triage, disclosure coordination

### Reporting
See [SECURITY.md](SECURITY.md) for reporting process.

## Trademark & Branding

- **Name:** "Aegis" and "Aegis WAF" are project trademarks
- **Logo:** [To be designed] - usage requires permission
- **Domain:** aegis-waf.dev (or similar) - project-owned

## Financial Governance

- **No formal foundation yet** - project is self-funded
- **Sponsorships:** Accepted via GitHub Sponsors / OpenCollective (future)
- **Funds usage:** Infrastructure, CI/CD, swag, conference travel
- **Transparency:** Public ledger if funds > $1000/year

## License

- **Code:** MIT License (permissive, business-friendly)
- **Documentation:** CC-BY-4.0
- **Rules:** MIT (same as code)

## Community Channels

- **GitHub:** Issues, Discussions, PRs (primary)
- **Slack:** DevSecOps BR #aegis-waf
- **Mailing List:** aegis-dev@googlegroups.com (future)
- **Twitter/X:** @aegiswaf (future)

## Conflict Resolution

1. **Direct conversation** between parties
2. **Mediation** by neutral maintainer
3. **Maintainer vote** (simple majority)
4. **Lead Maintainer decision** (final)

## Amendment Process

Governance changes require:
1. RFC with `[GOVERNANCE]` prefix
2. 4-week discussion period
3. 2/3 majority of maintainers
4. Lead Maintainer approval

## History

- **2025-01:** Initial governance document (v1.0)
- **Future:** Transition to formal charter as project grows