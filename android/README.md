# Android app scaffold

Create the native project in Android Studio:
- Template: Empty Activity
- Language: Kotlin
- UI: Jetpack Compose
- Minimum SDK: API 29 (Android 10)
- Package: `dev.sentinel.mobile`

Initial packages:
- `auth/` — Supabase Auth session handling
- `biometric/` — AndroidX BiometricPrompt and Keystore-backed signing
- `devices/` — device list and status
- `approvals/` — operation-specific approval UI
- `network/` — HTTPS API client
- `files/` — protected-root browser (later milestone)

Do not store biometric data. Use BiometricPrompt to authorize use of a Keystore key. Keep API secrets out of the APK.
