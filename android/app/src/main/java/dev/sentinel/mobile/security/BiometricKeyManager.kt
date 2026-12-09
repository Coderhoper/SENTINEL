package dev.sentinel.mobile.security

import android.content.Context
import android.os.Build
import android.security.keystore.KeyGenParameterSpec
import android.security.keystore.KeyProperties
import androidx.biometric.BiometricManager
import androidx.biometric.BiometricPrompt
import androidx.core.content.ContextCompat
import androidx.fragment.app.FragmentActivity
import java.security.KeyPairGenerator
import java.security.Signature
import java.security.spec.ECGenParameterSpec

/**
 * Creates a non-exportable Android Keystore key and requires strong biometric
 * authentication each time it is used. Biometric templates never leave Android.
 */
class BiometricKeyManager(private val context: Context) {
    companion object {
        private const val KEY_ALIAS = "sentinel-phone-approval-v1"
    }

    fun availability(): Int = BiometricManager.from(context).canAuthenticate(
        BiometricManager.Authenticators.BIOMETRIC_STRONG
    )

    fun createKeyIfMissing() {
        val store = java.security.KeyStore.getInstance("AndroidKeyStore").apply { load(null) }
        if (store.containsAlias(KEY_ALIAS)) return

        val generator = KeyPairGenerator.getInstance(
            KeyProperties.KEY_ALGORITHM_EC,
            "AndroidKeyStore"
        )
        val builder = KeyGenParameterSpec.Builder(
            KEY_ALIAS,
            KeyProperties.PURPOSE_SIGN
        )
            .setAlgorithmParameterSpec(ECGenParameterSpec("secp256r1"))
            .setDigests(KeyProperties.DIGEST_SHA256)
            .setUserAuthenticationRequired(true)
            .setInvalidatedByBiometricEnrollment(true)

        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.R) {
            builder.setUserAuthenticationParameters(
                0,
                KeyProperties.AUTH_BIOMETRIC_STRONG
            )
        } else {
            @Suppress("DEPRECATION")
            builder.setUserAuthenticationValidityDurationSeconds(-1)
        }
        generator.initialize(builder.build())
        generator.generateKeyPair()
    }

    fun publicKeyBase64(): String {
        val store = java.security.KeyStore.getInstance("AndroidKeyStore").apply { load(null) }
        val certificate = store.getCertificate(KEY_ALIAS)
            ?: error("Sentinel phone key has not been enrolled")
        return android.util.Base64.encodeToString(
            certificate.publicKey.encoded,
            android.util.Base64.NO_WRAP
        )
    }

    fun approve(
        activity: FragmentActivity,
        challenge: ByteArray,
        onResult: (Result<ByteArray>) -> Unit
    ) {
        try {
            createKeyIfMissing()
            val store = java.security.KeyStore.getInstance("AndroidKeyStore").apply { load(null) }
            val privateKey = store.getKey(KEY_ALIAS, null) as java.security.PrivateKey
            val signature = Signature.getInstance("SHA256withECDSA")
            signature.initSign(privateKey)

            val prompt = BiometricPrompt(
                activity,
                ContextCompat.getMainExecutor(activity),
                object : BiometricPrompt.AuthenticationCallback() {
                    override fun onAuthenticationSucceeded(result: BiometricPrompt.AuthenticationResult) {
                        try {
                            val authorizedSignature = result.cryptoObject?.signature
                                ?: error("Biometric authorization did not return a signing operation")
                            authorizedSignature.update(challenge)
                            onResult(Result.success(authorizedSignature.sign()))
                        } catch (error: Exception) {
                            onResult(Result.failure(error))
                        }
                    }

                    override fun onAuthenticationError(code: Int, message: CharSequence) {
                        onResult(Result.failure(IllegalStateException("Biometric approval failed: $message")))
                    }

                    override fun onAuthenticationFailed() {
                        // The system prompt remains available for another biometric attempt.
                    }
                }
            )
            val info = BiometricPrompt.PromptInfo.Builder()
                .setTitle("Approve Sentinel action")
                .setSubtitle("Authenticate to authorize this specific request")
                .setNegativeButtonText("Cancel")
                .setAllowedAuthenticators(BiometricManager.Authenticators.BIOMETRIC_STRONG)
                .build()
            prompt.authenticate(info, BiometricPrompt.CryptoObject(signature))
        } catch (error: Exception) {
            onResult(Result.failure(error))
        }
    }
}
