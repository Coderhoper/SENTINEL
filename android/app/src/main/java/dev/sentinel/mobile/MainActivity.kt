package dev.sentinel.mobile

import android.os.Bundle
import androidx.activity.compose.setContent
import androidx.compose.foundation.BorderStroke
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.ColumnScope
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

private val SentinelNavy = Color(0xFF0B1424)
private val SentinelPanel = Color(0xFF121F33)
private val SentinelPanelRaised = Color(0xFF192A42)
private val SentinelGold = Color(0xFFC7A66A)
private val SentinelText = Color(0xFFF2F0E9)
private val SentinelMuted = Color(0xFFA8B3C2)
private val SentinelLine = Color(0xFF2A3B52)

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
                    secondary = Color(0xFF9CB6C9),
                    background = SentinelNavy,
                    surface = SentinelPanel,
                    onSurface = SentinelText,
                    onBackground = SentinelText,
                    outline = SentinelLine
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
                            .padding(horizontal = 22.dp, vertical = 26.dp),
                        verticalArrangement = Arrangement.spacedBy(18.dp)
                    ) {
                        Header()

                        StatusPanel(
                            status = status,
                            busy = busy
                        )

                        if (session == null) {
                            SectionCard(
                                eyebrow = "ACCOUNT ACCESS",
                                title = "Sign in to Sentinel",
                                description = "Authenticate with your Sentinel account to manage trusted device approvals."
                            ) {
                                OutlinedTextField(
                                    value = email,
                                    onValueChange = { email = it },
                                    label = { Text("Email address") },
                                    modifier = Modifier.fillMaxWidth(),
                                    singleLine = true,
                                    shape = RoundedCornerShape(13.dp)
                                )
                                OutlinedTextField(
                                    value = password,
                                    onValueChange = { password = it },
                                    label = { Text("Password") },
                                    modifier = Modifier.fillMaxWidth(),
                                    singleLine = true,
                                    shape = RoundedCornerShape(13.dp)
                                )
                                PrimaryAction(
                                    label = "Sign in securely",
                                    enabled = !busy && email.isNotBlank() && password.isNotEmpty(),
                                    onClick = { signIn() }
                                )
                            }
                        } else {
                            SectionCard(
                                eyebrow = "SECURE SESSION",
                                title = "Account connected",
                                description = session?.email ?: session?.userId.orEmpty()
                            ) {
                                SecondaryAction(
                                    label = "Sign out",
                                    enabled = !busy,
                                    onClick = { signOut() }
                                )
                            }

                            SectionCard(
                                eyebrow = "DEVICE ENROLLMENT",
                                title = "Approve a computer",
                                description = "Start pairing on your computer, then enter the session ID and six-digit code shown by the Sentinel desktop agent. Only approve a request you initiated."
                            ) {
                                OutlinedTextField(
                                    value = sessionId,
                                    onValueChange = { sessionId = it.trim() },
                                    label = { Text("Pairing session ID") },
                                    modifier = Modifier.fillMaxWidth(),
                                    singleLine = true,
                                    shape = RoundedCornerShape(13.dp)
                                )
                                OutlinedTextField(
                                    value = pairingCode,
                                    onValueChange = { pairingCode = it.filter(Char::isDigit).take(6) },
                                    label = { Text("Six-digit security code") },
                                    modifier = Modifier.fillMaxWidth(),
                                    singleLine = true,
                                    shape = RoundedCornerShape(13.dp)
                                )
                                PrimaryAction(
                                    label = "Verify and approve",
                                    enabled = !busy && sessionId.isNotBlank() && pairingCode.length == 6,
                                    onClick = { approvePairing() }
                                )
                                Text(
                                    "A biometric confirmation is required on this phone before the computer can be enrolled.",
                                    style = MaterialTheme.typography.bodySmall,
                                    color = SentinelMuted
                                )
                            }
                        }

                        FooterNote()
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

    @androidx.compose.runtime.Composable
    private fun Header() {
        Row(
            modifier = Modifier.fillMaxWidth(),
            verticalAlignment = Alignment.CenterVertically,
            horizontalArrangement = Arrangement.SpaceBetween
        ) {
            Column(verticalArrangement = Arrangement.spacedBy(5.dp)) {
                Text(
                    "S E N T I N E L",
                    color = SentinelGold,
                    fontSize = 13.sp,
                    fontWeight = FontWeight.Bold,
                    letterSpacing = 3.sp
                )
                Text(
                    "Personal security console",
                    color = SentinelText,
                    style = MaterialTheme.typography.headlineSmall,
                    fontWeight = FontWeight.SemiBold
                )
                Text(
                    "Your devices. Your approval. Your control.",
                    color = SentinelMuted,
                    style = MaterialTheme.typography.bodyMedium
                )
            }
            Box(
                modifier = Modifier
                    .size(48.dp)
                    .background(SentinelPanelRaised, RoundedCornerShape(15.dp)),
                contentAlignment = Alignment.Center
            ) {
                Text("S", color = SentinelGold, fontSize = 25.sp, fontWeight = FontWeight.Bold)
            }
        }
    }

    @androidx.compose.runtime.Composable
    private fun StatusPanel(status: String, busy: Boolean) {
        Surface(
            modifier = Modifier.fillMaxWidth(),
            color = SentinelPanelRaised,
            shape = RoundedCornerShape(16.dp),
            border = BorderStroke(1.dp, SentinelLine)
        ) {
            Row(
                modifier = Modifier.padding(16.dp),
                verticalAlignment = Alignment.CenterVertically,
                horizontalArrangement = Arrangement.spacedBy(12.dp)
            ) {
                if (busy) {
                    CircularProgressIndicator(
                        modifier = Modifier.size(22.dp),
                        color = SentinelGold,
                        strokeWidth = 2.dp
                    )
                } else {
                    Box(
                        modifier = Modifier
                            .size(9.dp)
                            .background(SentinelGold, RoundedCornerShape(50))
                    )
                }
                Column(verticalArrangement = Arrangement.spacedBy(4.dp)) {
                    Text(
                        "SYSTEM STATUS",
                        color = SentinelGold,
                        fontSize = 10.sp,
                        fontWeight = FontWeight.Bold,
                        letterSpacing = 1.8.sp
                    )
                    Text(
                        status,
                        color = SentinelText,
                        style = MaterialTheme.typography.bodyMedium
                    )
                }
            }
        }
    }

    @androidx.compose.runtime.Composable
    private fun SectionCard(
        eyebrow: String,
        title: String,
        description: String,
        content: @androidx.compose.runtime.Composable ColumnScope.() -> Unit
    ) {
        Card(
            modifier = Modifier.fillMaxWidth(),
            shape = RoundedCornerShape(20.dp),
            colors = CardDefaults.cardColors(containerColor = SentinelPanel),
            border = BorderStroke(1.dp, SentinelLine)
        ) {
            Column(
                modifier = Modifier.padding(19.dp),
                verticalArrangement = Arrangement.spacedBy(13.dp)
            ) {
                Text(
                    eyebrow,
                    color = SentinelGold,
                    fontSize = 10.sp,
                    fontWeight = FontWeight.Bold,
                    letterSpacing = 1.7.sp
                )
                Text(
                    title,
                    color = SentinelText,
                    style = MaterialTheme.typography.titleLarge,
                    fontWeight = FontWeight.SemiBold
                )
                Text(
                    description,
                    color = SentinelMuted,
                    style = MaterialTheme.typography.bodyMedium
                )
                Spacer(Modifier.height(1.dp))
                content(this)
            }
        }
    }

    @androidx.compose.runtime.Composable
    private fun PrimaryAction(label: String, enabled: Boolean, onClick: () -> Unit) {
        Button(
            onClick = onClick,
            enabled = enabled,
            modifier = Modifier.fillMaxWidth().height(52.dp),
            shape = RoundedCornerShape(13.dp),
            colors = ButtonDefaults.buttonColors(
                containerColor = SentinelGold,
                contentColor = SentinelNavy,
                disabledContainerColor = SentinelLine,
                disabledContentColor = SentinelMuted
            )
        ) {
            Text(label, fontWeight = FontWeight.Bold)
        }
    }

    @androidx.compose.runtime.Composable
    private fun SecondaryAction(label: String, enabled: Boolean, onClick: () -> Unit) {
        Button(
            onClick = onClick,
            enabled = enabled,
            modifier = Modifier.fillMaxWidth().height(48.dp),
            shape = RoundedCornerShape(13.dp),
            colors = ButtonDefaults.buttonColors(
                containerColor = SentinelPanelRaised,
                contentColor = SentinelText
            )
        ) {
            Text(label, fontWeight = FontWeight.Medium)
        }
    }

    @androidx.compose.runtime.Composable
    private fun FooterNote() {
        Text(
            "SECURITY BY DESIGN  •  BIOMETRICS STAY ON THIS DEVICE",
            color = SentinelMuted,
            fontSize = 9.sp,
            letterSpacing = 1.1.sp
        )
        Text(
            "Sentinel uses Android biometrics locally to gate approval. It never reads or stores fingerprint templates. Remote device commands are not enabled in this app build.",
            color = SentinelMuted,
            style = MaterialTheme.typography.bodySmall
        )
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
            status = "Biometric check unavailable (Android code $availability). Check that a strong fingerprint is enrolled and available. Approval was not sent."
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
