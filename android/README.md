# Sentinel Android app

Native Kotlin + Jetpack Compose application. Package: dev.sentinel.mobile. Minimum Android version: API 29.

## Build
Open this android directory in Android Studio using JDK 21. The project uses Android Gradle Plugin 8.13.2 and Kotlin 2.2.21. Let Android Studio install the required Android SDK platform and build tools. For terminal builds, use a Gradle 8.13-compatible wrapper; the system Gradle 9.x installation is not guaranteed to be compatible with this Android Gradle Plugin.

## Current state
The first Compose dashboard is a deliberately disconnected shell. Pairing, Supabase Auth, Keystore-backed signing, and BiometricPrompt approval are not enabled yet. The disabled controls are intentional; do not treat this screen as a functional remote-management client.

## Security requirements
- Do not store fingerprint or face data.
- Use BiometricPrompt only to authorize a non-exportable Android Keystore private key.
- The phone private key must never leave Android Keystore.
- Keep service-role keys out of the APK.
- Use HTTPS only; never enable cleartext API traffic in production.

## Biometric signing primitive
`security/BiometricKeyManager.kt` creates an EC P-256 signing key in Android Keystore. The private key is non-exportable and signing requires strong biometric authentication. The helper signs a caller-supplied challenge only after the system biometric prompt succeeds. It does not access or store fingerprint templates. This is a local cryptographic primitive; it is not yet wired to server-side access-request approval, and the phone key is not yet registered with the backend.
