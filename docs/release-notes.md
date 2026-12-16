# EntGuard Releases

* [v1.16.0](#v1.16.0)
* [v1.15.0](#v1.15.0)

---

## v1.16.0

* Added a connection limit and timeouts to the PostgreSQL service configuration to help prevent DoS attacks
* Added progressive delays after repeated failed login attempts. Known clients are not delayed by failed attempts made from other addresses
* Added a check against a list of commonly used passwords. Passwords on this list are rejected when creating a user or changing a password
* Added protection against TOTP code replay attacks. Now each code can be used only once
* Removed unused telemetry-related components (Telegraf, Prometheus and Grafana)
* Management UI usability improvements
* Updated the management UI to Angular 22
* Updated Go to 1.27.5
* Updated PostgreSQL to 16.16-alpine
* Other security improvements

## v1.15.0

* First public release
