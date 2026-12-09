package dev.sentinel.mobile

import android.os.Bundle
import androidx.activity.compose.setContent
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.Button
import androidx.compose.material3.Card
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.material3.darkColorScheme
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.unit.dp
import androidx.fragment.app.FragmentActivity
import androidx.lifecycle.lifecycleScope
import dev.sentinel.mobile.auth.AuthSession
import dev.sentinel.mobile.auth.SupabaseAuthClient
import dev.sentinel.mobile.auth.TokenVault
import dev.sentinel.mobile.pairing.PairingApprovalClient
import dev.sentinel.mobile.security.BiometricKeyManager
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext

class MainActivity : FragmentActivity() {
    private lateinit var auth: SupabaseAuthClient
    private lateinit var biometric: BiometricKeyManager
    private val pairing = PairingApprovalClient()

    private var session by mutableStateOf<AuthSession?>(null)
    private var busy by mutableStateOf(false)
    private var status by mutableStateOf("Checking secure session…")
    private var email by mutableStateOf("")
    private var password by mutableStateOf("")
    private var sessionId by mutableStateOf("")
    private var pairingCode by mutableStateOf("")

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        auth = SupabaseAuthClient(TokenVault(this))
        biometric = BiometricKeyManager(this)

        setContent {
            MaterialTheme(colorScheme = darkColorScheme()) {
                Surface(Modifier.fillMaxSize()) {
                    Column(
                        Modifier.fillMaxSize().verticalScroll(rememberScrollState()).padding(24.dp),
                        verticalArrangement = Arrangement.spacedBy(14.dp)
                    ) {
                        Text("SENTINEL", style = MaterialTheme.typography.labelLarge, color = MaterialTheme.colorScheme.primary)
                        Text("Device security", style = MaterialTheme.typography.headlineLarge)
                        Text("Your devices. Your approval. Your control.")

                        if (session == null) {
                            Card(Modifier.fillMaxWidth()) {
                                Column(Modifier.padding(18.dp), verticalArrangement = Arrangement.spacedBy(12.dp)) {
                                    Text("Sign in", style = MaterialTheme.typography.titleLarge)
                                    Text("Use the email and password for your Sentinel Supabase account.")
                                    OutlinedTextField(
                                        value = email, onValueChange = { email = it },
                                        label = { Text("Email") }, modifier = Modifier.fillMaxWidth(),
                                        singleLine = true
                                    )
                                    OutlinedTextField(
                                        value = password, onValueChange = { password = it },
                                        label = { Text("Password") }, modifier = Modifier.fillMaxWidth(),
                                        singleLine = true
                                    )
                                    Button(
                                        onClick = { signIn() },
                                        enabled = !busy && email.isNotBlank() && password.isNotEmpty(),
                                        modifier = Modifier.fillMaxWidth()
                                    ) { Text("Sign in securely") }
                                }
                            }
                        } else {
                            Card(Modifier.fillMaxWidth()) {
                                Column(Modifier.padding(18.dp), verticalArrangement = Arrangement.spacedBy(10.dp)) {
                                    Text("Authenticated", style = MaterialTheme.typography.titleLarge)
                                    Text(session?.email ?: session?.userId.orEmpty())
                                    Button(onClick = { signOut() }, enabled = !busy) { Text("Sign out") }
                                }
                            }
                            Card(Modifier.fillMaxWidth()) {
                                Column(Modifier.padding(18.dp), verticalArrangement = Arrangement.spacedBy(12.dp)) {
                                    Text("Approve a computer pairing", style = MaterialTheme.typography.titleLarge)
                                    Text("On the computer, run the Sentinel agent with --pair. Enter the session ID and six-digit code shown in its terminal. Confirm only if you initiated this pairing.")
                                    OutlinedTextField(
                                        value = sessionId, onValueChange = { sessionId = it.trim() },
                                        label = { Text("Pairing session ID") }, modifier = Modifier.fillMaxWidth(),
                                        singleLine = true
                                    )
                                    OutlinedTextField(
                                        value = pairingCode, onValueChange = { pairingCode = it.filter(Char::isDigit).take(6) },
                                        label = { Text("Six-digit pairing code") }, modifier = Modifier.fillMaxWidth(),
                                        singleLine = true
                                    )
                                    Button(
                                        onClick = { approvePairing() },
                                        enabled = !busy && sessionId.isNotBlank() && pairingCode.length == 6,
                                        modifier = Modifier.fillMaxWidth()
                                    ) { Text("Verify with biometrics and approve") }
                                }
                            }
                        }

                        if (busy) CircularProgressIndicator()
                        Text(status, style = MaterialTheme.typography.bodyMedium, color = MaterialTheme.colorScheme.secondary)
                        Text(
                            "Biometrics are used locally to gate approval. Sentinel never reads fingerprint templates. Remote device commands are not enabled by this app yet.",
                            style = MaterialTheme.typography.bodySmall
                        )
                    }
                }
            }
        }

        if (auth.isConfigured()) {
            lifecycleScope.launch {
                busy = true
                val restored = withContext(Dispatchers.IO) { auth.restoreSession() }
                session = restored
                status = if (restored == null) "Sign in to continue." else "Secure session restored."
                busy = false
            }
        } else {
            status = "Configuration required: add sentinelSupabasePublicKey to your local Gradle properties."
        }
    }

    private fun signIn() {
        if (!auth.isConfigured()) {
            status = "Supabase public key is not configured in local Gradle properties."
            return
        }
        lifecycleScope.launch {
            busy = true
            status = "Signing in…"
            try {
                val result = withContext(Dispatchers.IO) { auth.signIn(email, password) }
                session = result
                password = ""
                status = "Signed in. Pairing approvals require biometric confirmation."
            } catch (error: Exception) {
                status = error.message ?: "Sign-in failed."
            } finally {
                busy = false
            }
        }
    }

    private fun approvePairing() {
        val activeSession = session ?: return
        val availability = biometric.availability()
        if (availability != androidx.biometric.BiometricManager.BIOMETRIC_SUCCESS) {
            status = "Strong biometrics are unavailable or not enrolled on this phone. Pairing approval is blocked."
            return
        }
        busy = true
        status = "Waiting for biometric confirmation…"
        val challenge = "sentinel-pairing-approval-v1:$sessionId:$pairingCode".toByteArray(Charsets.UTF_8)
        biometric.approve(this, challenge) { result ->
            result.onFailure { error ->
                busy = false
                status = error.message ?: "Biometric approval cancelled."
            }
            result.onSuccess {
                lifecycleScope.launch {
                    status = "Biometric check passed. Sending approval…"
                    try {
                        val outcome = withContext(Dispatchers.IO) {
                            pairing.approve(activeSession, sessionId, pairingCode)
                        }
                        status = if (outcome == "approved") {
                            "Computer pairing approved. The desktop agent should now complete enrollment."
                        } else {
                            "Pairing response: $outcome"
                        }
                        if (outcome == "approved") {
                            sessionId = ""
                            pairingCode = ""
                        }
                    } catch (error: Exception) {
                        status = error.message ?: "Pairing approval failed."
                    } finally {
                        busy = false
                    }
                }
            }
        }
    }

    private fun signOut() {
        val activeSession = session
        lifecycleScope.launch {
            busy = true
            withContext(Dispatchers.IO) { auth.signOut(activeSession) }
            session = null
            status = "Signed out."
            busy = false
        }
    }
}
