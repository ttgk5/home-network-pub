# Sanitized topology

Status: `PLANNED / DEMO`

The diagram intentionally uses generic names and documentation-only addressing.

```mermaid
flowchart LR
    A[ISP-A] --> R[core-router]
    B[ISP-B] --> R
    R --> L[Main LAN\n192.168.10.0/24]
    R --> V[VPN-only LAN\n192.168.20.0/24]
    L --> H[hypervisor\n192.168.10.20]
    L --> W[workstation\n192.168.10.30]
    V --> G[vpn-gateway\n10.20.0.1]
    G --> C[cloud egress\n198.51.100.10]
    R -. WireGuard .-> M[road-warrior client]
```

## Design intent

- `core-router` terminates two WANs.
- Main LAN uses ordinary local Internet egress.
- VPN-only LAN is modeled as fail-closed: its traffic is allowed only through the VPN path.
- Remote administration uses an authenticated VPN path rather than direct management exposure.
- The operations dashboard is not a general-purpose router shell.

## Addressing

| Segment | Example range | Purpose |
| --- | --- | --- |
| Main LAN | `192.168.10.0/24` | normal trusted clients |
| VPN-only LAN | `192.168.20.0/24` | controlled egress through VPN |
| Tunnel / service | `10.20.0.0/24` | example overlay / service addressing |
| Public example | `198.51.100.0/24` | RFC 5737 documentation only |
