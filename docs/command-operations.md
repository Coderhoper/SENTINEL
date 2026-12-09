# Command API

The authenticated API accepts POST /v1/devices/{id}/commands. The caller must provide a Supabase access token. The backend verifies that the target device is active and owned by the authenticated user, validates the typed payload, signs a short-lived envelope, and inserts a queued command.

Enabled command types in this milestone:
- heartbeat: empty JSON object
- collect_status: empty JSON object
- report_location: latitude, longitude, and accuracy_meters
- list_files: root_token and relative path
- move_to_quarantine: root_token and relative path

Other database-supported command types are deliberately disabled until their handlers and consent flows are implemented. The command expiry is two minutes. The signing private key is read only by the backend from COMMAND_SIGNING_KEY_FILE. Generate a key using go run ./cmd/keygen -out /secure/path/sentinel-command-signing.key. Protect the file with OS-level access controls and backups; never commit or paste it into chat.

The agent-side replay cache is not yet durable across process restarts. Do not enable live command polling until persistent replay state, device revocation checks, authenticated transport, and command-result auditing are implemented.
