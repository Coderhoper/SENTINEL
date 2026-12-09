# Sentinel Android app

Native Kotlin + Jetpack Compose application. Package: `dev.sentinel.mobile`. Minimum Android version: API 29.

## Build
Open this `android` directory in Android Studio using JDK 21. The project uses Android Gradle Plugin 8.13.2 and Kotlin 2.2.21. Let Android Studio install Android SDK platform 36 and build tools 36.0.0. CI uses Gradle 8.13.

## Current state
The Compose dashboard is a disconnected shell. Pairing, Supabase Auth, backend access-request approval, and command handling are not connected. No remote device access or file operations are active.

## Biometric signing primitive
`security/BiometricKeyManager.kt` creates an EC P-256 signing key in Android Keystore. The private key is non-exportable; signing requires strong biometric authentication for each use. The helper signs a caller-supplied challenge only after system biometric authentication succeeds. It does not access or store fingerprint templates.

This is a local cryptographic primitive only. The phone public key is not yet registered with the backend, and signed approvals are not yet connected to access-request workflows.

## Security requirements
- Do not store fingerprint or face data.
- Use BiometricPrompt only to authorize a non-exportable Android Keystore private key.
- Never export the phone private key.
- Keep service-role keys out of the APK.
- Use HTTPS only; cleartext traffic is disabled.
