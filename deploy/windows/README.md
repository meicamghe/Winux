# Windows Server deployment direction

The central control plane is intended to run as a native Windows Service on Windows Server. PostgreSQL, VictoriaMetrics, and NATS are separate managed services and may run on dedicated hosts.

A production installer is not yet implemented. Do not install the current starter as an internet-facing or untrusted-network service. Configure Windows Firewall to expose only the required HTTPS/mTLS endpoint (planned TCP/8443) to approved branch Collector/Agent addresses. Keep storage and message-bus ports on restricted internal interfaces.
