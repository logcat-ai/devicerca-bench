# Governance

DeviceRCA-Bench is built and maintained by logcat.ai.

## Maintenance and releases

- **Versions and refreshes:** New dataset versions, scoring rules, and scheduled held-out refreshes are published and tagged in this repository alongside updated manifests, checksums, and release cards.
- **Scoring rules:** Changes to grading rules are versioned under `benchscore/` with regression tests; historical rules versions remain unchanged so past scores stay reproducible.
- **Key challenges and errata:** Anyone may challenge a public item's key by opening an issue using the key-challenge template. Every challenge and its resolution are recorded permanently in `ERRATA.md`.
- **Contributions:** Pull requests to the grader, validator, and documentation are welcome under the terms in `CONTRIBUTING.md` (Apache-2.0 for code, CC BY 4.0 for documentation, DCO sign-off required). Maintainers review and merge changes.
