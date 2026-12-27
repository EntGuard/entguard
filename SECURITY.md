# Security Policy

EntGuard is developed and maintained by PANTHEON.tech s.r.o. (Bratislava, Slovakia),
which acts as the open-source software steward of this project under the EU Cyber
Resilience Act (Regulation (EU) 2024/2847).

## Supported versions

Security fixes are provided for the latest minor release line only: the
`MAJOR.MINOR` version of the most recent release published on the
[releases page](https://github.com/entguard/entguard/releases/latest).
Fixes are delivered as a new patch release in that line.

When a new minor or major version is released, the previous line stops
receiving security fixes. To stay supported, upgrade to the latest release.

For example, while the latest release is 1.15.2, only 1.15.x is supported.
Once 1.16.0 is published, only 1.16.x is supported, and 1.15.x is not.

Pre-releases (release candidates, development builds) are not supported.

This policy covers the open-source edition. Support terms for EntGuard
Enterprise are set out in the customer agreement.

Security fixes are always released in this open-source edition, free of charge,
and where feasible separately from feature changes.

## Reporting a vulnerability

Preferred: GitHub private vulnerability reporting
(Security tab > Report a vulnerability).
Alternative: secalert@pantheon.tech

Please include affected version, component (orchestrator, egserver, egvpn,
healthcheck, management UI), reproduction steps and impact.
Do not open public issues for security problems.

## What happens next

- Acknowledgement within 3 business days.
- Triage and severity assessment (CVSS v4) within 10 business days.
- Fix target: 90 days from report, sooner for critical issues.
- Coordinated disclosure: we agree a publication date with the reporter and
  credit them unless they prefer otherwise.
- Fixed vulnerabilities are published as GitHub Security Advisories with CVE IDs
  and listed in the release notes.

## Actively exploited vulnerabilities and severe incidents

PANTHEON.tech notifies actively exploited vulnerabilities and severe incidents
to the competent national CSIRT and ENISA through the CRA Single Reporting
Platform within the deadlines of Article 14 CRA, and informs affected users
with mitigation guidance.

## Secure development

All changes go through pull request review and CI (build, unit and integration
tests, static analysis, dependency vulnerability scanning). Releases are built
in CI, signed, and published with an SBOM and build provenance.

## Contact for authorities

Market surveillance authorities and CSIRTs: secalert@pantheon.tech
