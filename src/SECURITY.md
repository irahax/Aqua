# Security policy

Aqua is a frontend to the system's APT and dpkg tools. Its security depends on the host distribution, configured repositories, signing keys, package maintainer scripts, and local privilege policy.

## Security design

- Aqua does not ship or configure a repository in this release.
- Package authentication and repository signature verification are delegated to APT; Aqua does not enable unauthenticated installs or insecure repositories.
- Package names are passed as process arguments and are not interpolated into shell command text.
- Privileged package changes require a terminal confirmation and an APT simulation preview.
- Non-interactive package mutations are refused.
- User theme preferences are not written into a caller-owned home directory by a root process.
- Terminal and bidirectional control characters are removed from package metadata rendered by Aqua; unsafe control characters in arguments are rejected.

## Limitations

Aqua is not a sandbox for package maintainer scripts. Installing a package executes its maintainer scripts with system privileges under the host package manager's normal policy. `aqua security` is a focused configuration check, not a complete security scanner.

## Reporting

Until Percent Linux publishes its official repository and security contact, do not send private credentials or sensitive system data in public issue reports. Include the Aqua version, distribution, architecture, and a minimal reproduction when reporting a bug.
