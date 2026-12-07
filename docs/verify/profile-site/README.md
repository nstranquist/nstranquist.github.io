# Profile site feature map

This map defines the public behavior that must work before `nstranquist.github.io` is published. The generated HTML remains the source artifact.

- [Catalog and public proof](features/catalog-and-public-proof.md)
- [Privacy-safe aggregate arrivals](features/aggregate-arrivals.md)
- [Career history and resume](features/career-and-resume.md)

## Automated production proof

- [Managed-browser scenario](scenarios/canonical-profile-arrival.yaml)
- Keep browser and visual-regression evidence outside this repository so commits do not trigger another Pages deployment and stale the evidence.

Do not add cookies, visitor identifiers, IP addresses, user agents, referrers, or raw URLs to evidence or telemetry.
