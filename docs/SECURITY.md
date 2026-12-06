# Security Baseline

- All branch-to-central traffic uses TLS with mutual certificate authentication (mTLS).
- Standard branch connectivity is outbound-only TCP/8443.
- Do not expose PostgreSQL, NATS, or VictoriaMetrics directly to branch networks.
- Store credentials in an encrypted secret store; never in source control or plaintext config.
- Use least-privilege service identities and scoped RBAC by site/resource.
- Audit administrative actions, policy changes, enrollment, and certificate operations.
- Support certificate rotation, revocation, and device de-enrollment.
- Sign release artifacts and installers.
- Enforce payload size limits, request timeouts, rate limits, and bounded queues.
- Agentless credentials must be scoped and independently rotatable.
- The current starter has no production authentication or mTLS implementation and must not be exposed to untrusted networks.
