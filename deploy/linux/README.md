# Linux development and Collector direction

Linux is a supported monitored endpoint platform. A branch Collector may also run on Linux where operationally appropriate. The central production host remains Windows Server by current project decision.

The current repository does not yet include a Linux Agent or Collector binary. Future builds must support offline installation, signed artifacts, durable local buffering, and outbound mTLS to central TCP/8443.
