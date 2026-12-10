package dev.sentinel.mobile

import android.os.Bundle
import androidx.activity.compose.setContent
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.Button
import androidx.compose.material3.ButtonDefaults
import androidx.compose.material3.Card
import androidx.compose.material3.CardDefaults
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.material3.darkColorScheme
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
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

private val SentinelNavy = Color(0xFF101A27)
private val SentinelPanel = Color(0xFF192638)
private val SentinelPanelRaised = Color(0xFF213247)
private val SentinelGold = Color(0xFFD6B46A)
private val SentinelIvory = Color(0xFFF3F0E8)
private val SentinelMuted = Color(0xFFAAB5C2)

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
            MaterialTheme(
                colorScheme = darkColorScheme(
                    primary = SentinelGold,
                    onPrimary = SentinelNavy,
                    secondary = SentinelMuted,
                    background = SentinelNavy,
                    surface = SentinelPanel,
                    onSurface = SentinelIvory,
                    onBackground = SentinelIvory
                )
            ) {
                Surface(
                    modifier = Modifier.fillMaxSize(),
                    color = SentinelNavy
                ) {
                    Column(
                        modifier = Modifier
                            .fillMaxSize()
                            .verticalScroll(rememberScrollState())
                            .padding(horizontal = 22.dp, vertical = 28.dp),
                        verticalArrangement = Arrangement.spacedBy(18.dp)
                    ) {
                        BrandHeader()

                        StatusPanel(status = status, busy = busy)

                        if (session == null) {
                            SignInPanel(
                                email = email,
                                onEmailChange = { email = it },
                                password = password,
                                onPasswordChange = { password = it },
                                enabled = !busy && email.isNotBlank() && password.isNotEmpty(),
                                onSignIn = { signIn() }
                            )
                        } else {
                            AccountPanel(
                                accountLabel = session?.email ?: session?.userId.orEmpty(),
                                enabled = !busy,
                                onSignOut = { signOut() }
                            )
                            PairingPanel(
                                sessionId = sessionId,
                                onSessionIdChange = { sessionId = it.trim() },
                                pairingCode = pairingCode,
                                onPairingCodeChange = { pairingCode = it.filter(Char::isDigit).take(6) },
                                enabled = !busy && sessionId.isNotBlank() && pairingCode.length == 6,
                                onApprove = { approvePairing() }
                            )
                        }

                        SecurityFootnote()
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
        status = "Checking strong biometric availability…"
        val availability = biometric.availability()
        if (availability != androidx.biometric.BiometricManager.BIOMETRIC_SUCCESS) {
            status = "Strong biometrics are unavailable (Android status: $availability). Check fingerprint enrollment and device security settings."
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
            status = "Signing out…"
            withContext(Dispatchers.IO) { auth.signOut(activeSession) }
            session = null
            status = "Signed out."
            busy = false
        }
    }
}

@Composable
private fun BrandHeader() {
    Column(verticalArrangement = Arrangement.spacedBy(7.dp)) {
        Text(
            text = "S E N T I N E L",
            color = SentinelGold,
            fontSize = 13.sp,
            fontWeight = FontWeight.Bold,
            letterSpacing = 2.4.sp
        )
        Text(
            text = "Personal security console",
            color = SentinelIvory,
            fontSize = 27.sp,
            fontWeight = FontWeight.SemiBold
        )
        Text(
            text = "A clear view of your devices and security approvals.",
            color = SentinelMuted,
            style = MaterialTheme.typography.bodyMedium
        )
        Spacer(Modifier.height(2.dp))
        Spacer(
            Modifier
                .fillMaxWidth()
                .height(1.dp)
                .background(SentinelGold.copy(alpha = 0.55f))
        )
    }
}

@Composable
private fun StatusPanel(status: String, busy: Boolean) {
    Card(
        modifier = Modifier.fillMaxWidth(),
        shape = RoundedCornerShape(16.dp),
        colors = CardDefaults.cardColors(containerColor = SentinelPanelRaised)
    ) {
        Row(
            modifier = Modifier.padding(horizontal = 16.dp, vertical = 14.dp),
            verticalAlignment = Alignment.CenterVertically,
            horizontalArrangement = Arrangement.spacedBy(12.dp)
        ) {
            if (busy) {
                CircularProgressIndicator(
                    modifier = Modifier.size(20.dp),
                    color = SentinelGold,
                    strokeWidth = 2.dp
                )
            } else {
                Spacer(
                    Modifier
                        .size(9.dp)
                        .background(SentinelGold, RoundedCornerShape(50))
                )
            }
            Column(verticalArrangement = Arrangement.spacedBy(3.dp)) {
                Text(
                    text = if (busy) "IN PROGRESS" else "SYSTEM STATUS",
                    color = SentinelGold,
                    fontSize = 10.sp,
                    fontWeight = FontWeight.Bold,
                    letterSpacing = 1.5.sp
                )
                Text(text = status, color = SentinelIvory, style = MaterialTheme.typography.bodyMedium)
            }
        }
    }
}

@Composable
private fun SignInPanel(
    email: String,
    onEmailChange: (String) -> Unit,
    password: String,
    onPasswordChange: (String) -> Unit,
    enabled: Boolean,
    onSignIn: () -> Unit
) {
    Card(
        modifier = Modifier.fillMaxWidth(),
        shape = RoundedCornerShape(18.dp),
        colors = CardDefaults.cardColors(containerColor = SentinelPanel)
    ) {
        Column(
            modifier = Modifier.padding(20.dp),
            verticalArrangement = Arrangement.spacedBy(14.dp)
        ) {
            SectionEyebrow("ACCOUNT ACCESS")
            Text("Welcome back", color = SentinelIvory, style = MaterialTheme.typography.headlineSmall)
            Text(
                "Sign in with the credentials for your Sentinel account.",
                color = SentinelMuted,
                style = MaterialTheme.typography.bodyMedium
            )
            OutlinedTextField(
                value = email,
                onValueChange = onEmailChange,
                label = { Text("Email address") },
                modifier = Modifier.fillMaxWidth(),
                singleLine = true
            )
            OutlinedTextField(
                value = password,
                onValueChange = onPasswordChange,
                label = { Text("Password") },
                modifier = Modifier.fillMaxWidth(),
                singleLine = true
            )
            GoldActionButton(text = "Sign in securely", enabled = enabled, onClick = onSignIn)
        }
    }
}

@Composable
private fun AccountPanel(accountLabel: String, enabled: Boolean, onSignOut: () -> Unit) {
    Card(
        modifier = Modifier.fillMaxWidth(),
        shape = RoundedCornerShape(18.dp),
        colors = CardDefaults.cardColors(containerColor = SentinelPanel)
    ) {
        Column(
            modifier = Modifier.padding(18.dp),
            verticalArrangement = Arrangement.spacedBy(10.dp)
        ) {
            SectionEyebrow("SIGNED-IN ACCOUNT")
            Text(accountLabel, color = SentinelIvory, style = MaterialTheme.typography.titleMedium)
            Text("Your Sentinel account is authenticated.", color = SentinelMuted, style = MaterialTheme.typography.bodySmall)
            Button(
                onClick = onSignOut,
                enabled = enabled,
                colors = ButtonDefaults.buttonColors(
                    containerColor = SentinelPanelRaised,
                    contentColor = SentinelIvory
                ),
                shape = RoundedCornerShape(10.dp)
            ) {
                Text("Sign out")
            }
        }
    }
}

@Composable
private fun PairingPanel(
    sessionId: String,
    onSessionIdChange: (String) -> Unit,
    pairingCode: String,
    onPairingCodeChange: (String) -> Unit,
    enabled: Boolean,
    onApprove: () -> Unit
) {
    Card(
        modifier = Modifier.fillMaxWidth(),
        shape = RoundedCornerShape(18.dp),
        colors = CardDefaults.cardColors(containerColor = SentinelPanel)
    ) {
        Column(
            modifier = Modifier.padding(20.dp),
            verticalArrangement = Arrangement.spacedBy(14.dp)
        ) {
            SectionEyebrow("DEVICE ENROLLMENT")
            Text("Approve a computer", color = SentinelIvory, style = MaterialTheme.typography.headlineSmall)
            Text(
                "Enter the session ID and six-digit code displayed by the Sentinel desktop agent. Approve only a device you personally initiated.",
                color = SentinelMuted,
                style = MaterialTheme.typography.bodyMedium
            )
            OutlinedTextField(
                value = sessionId,
                onValueChange = onSessionIdChange,
                label = { Text("Pairing session ID") },
                modifier = Modifier.fillMaxWidth(),
                singleLine = true
            )
            OutlinedTextField(
                value = pairingCode,
                onValueChange = onPairingCodeChange,
                label = { Text("Six-digit pairing code") },
                modifier = Modifier.fillMaxWidth(),
                singleLine = true
            )
            GoldActionButton(
                text = "Verify identity & approve",
                enabled = enabled,
                onClick = onApprove
            )
        }
    }
}

@Composable
private fun SectionEyebrow(text: String) {
    Text(
        text = text,
        color = SentinelGold,
        fontSize = 10.sp,
        fontWeight = FontWeight.Bold,
        letterSpacing = 1.6.sp
    )
}

@Composable
private fun GoldActionButton(text: String, enabled: Boolean, onClick: () -> Unit) {
    Button(
        onClick = onClick,
        enabled = enabled,
        modifier = Modifier.fillMaxWidth().height(52.dp),
        shape = RoundedCornerShape(11.dp),
        colors = ButtonDefaults.buttonColors(
            containerColor = SentinelGold,
            contentColor = SentinelNavy,
            disabledContainerColor = SentinelGold.copy(alpha = 0.35f),
            disabledContentColor = SentinelNavy.copy(alpha = 0.6f)
        )
    ) {
        Text(text, fontWeight = FontWeight.Bold)
    }
}

@Composable
private fun SecurityFootnote() {
    Text(
        text = "SECURITY NOTE  •  Biometrics are processed by Android. Sentinel does not access fingerprint templates. Remote device commands are not enabled in this app build yet.",
        color = SentinelMuted,
        fontSize = 11.sp,
        lineHeight = 17.sp
    )
}
