# Threat model and non-goals

Sentinel is for devices the owner owns or is explicitly authorized to administer.

Non-goals:
- Hidden monitoring or covert surveillance.
- Bypassing operating-system login or access controls.
- Capturing keystrokes, passwords, browser sessions, or screen content covertly.
- Arbitrary remote shell execution.
- Remote access to folders that have not been explicitly protected and authorized.

The desktop agent must be visible in installed applications/services, have a documented uninstall path, and provide a local disable control.
