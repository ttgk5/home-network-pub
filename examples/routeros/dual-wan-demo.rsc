# DEMO ONLY -- sanitized pseudo-configuration
# The public repository intentionally avoids a live, paste-ready configuration.

# Example design vocabulary:
#   WAN A: isp-a
#   WAN B: isp-b
#   Main LAN: 192.168.10.0/24
#
# Intended behavior:
#   - explicit health observation for each WAN
#   - one selected default egress
#   - management plane remains reachable during a selector change
#   - no automatic exposure of arbitrary RouterOS commands to the web dashboard
#
# Build and validate the real configuration against the target RouterOS version
# and live interface inventory before applying anything.
