# SENTINEL Dashboard Prototype

This directory contains a standalone browser prototype for the SENTINEL command centre.

## Run locally

Open `index.html` in a modern browser. Tailwind CSS is loaded from its CDN, so an internet connection is required for styling.

## Included interactions

- Clickable endpoint cards on the Command Centre and Devices views.
- Endpoint inspection drawer with status, IP address, last-seen value, findings, and metadata.
- Mark a finding as reviewed.
- Demo scan and isolation/release controls.
- Activity log and endpoint search.

## Important limitations

This is a UI prototype only. Endpoint data is seeded in browser memory. Scan, isolation, release, and finding-review actions do not call the Go API, Supabase, or a device agent. Do not use it to make real security decisions or represent its status as live telemetry.

The repository's current milestone is the authenticated API and pairing foundation. Live dashboard integration should follow the documented API contract and security invariants: authenticated operator sessions, typed allowlisted commands, signed and expiring command envelopes, replay protection, and auditable results. Never add service-role credentials to browser code.
