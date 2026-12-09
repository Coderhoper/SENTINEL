package dev.sentinel.mobile

import android.os.Bundle
import androidx.activity.ComponentActivity
import androidx.activity.compose.setContent
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.*
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.unit.dp

class MainActivity : ComponentActivity() {
    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        setContent { MaterialTheme(colorScheme = darkColorScheme()) { SentinelHome() } }
    }
}

@Composable
private fun SentinelHome() {
    Surface(modifier = Modifier.fillMaxSize()) {
        LazyColumn(modifier = Modifier.fillMaxSize().padding(20.dp), verticalArrangement = Arrangement.spacedBy(16.dp)) {
            item {
                Text("SENTINEL", style = MaterialTheme.typography.labelLarge, color = MaterialTheme.colorScheme.primary)
                Text("Device security", style = MaterialTheme.typography.headlineLarge)
                Text("Your devices. Your approval. Your control.")
            }
            item {
                Card(shape = RoundedCornerShape(20.dp), colors = CardDefaults.cardColors(containerColor = MaterialTheme.colorScheme.surfaceVariant)) {
                    Column(Modifier.padding(18.dp)) {
                        Text("DEVICE OVERVIEW", style = MaterialTheme.typography.labelMedium)
                        Spacer(Modifier.height(12.dp))
                        Text("No devices enrolled", style = MaterialTheme.typography.titleLarge)
                        Text("Pair your Windows or Ubuntu computer to begin monitoring its security status.")
                        Spacer(Modifier.height(12.dp))
                        Button(onClick = {}, enabled = false) { Text("Pair a computer — setup pending") }
                    }
                }
            }
            item {
                Text("SECURITY APPROVALS", style = MaterialTheme.typography.titleMedium)
                Card { Column(Modifier.padding(16.dp)) { Text("No pending requests"); Text("Sensitive actions will appear here for explicit approval.") } }
            }
            item {
                Text("SECURITY STATUS", style = MaterialTheme.typography.titleMedium)
                Card {
                    Column(Modifier.padding(16.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
                        StatusLine("Phone authentication", "Not configured")
                        StatusLine("Trusted device key", "Not enrolled")
                        StatusLine("Cloud connection", "Not configured")
                    }
                }
            }
            item { Text("Sentinel is not connected to a backend yet. No device access or file operations are active.", style = MaterialTheme.typography.bodySmall) }
        }
    }
}

@Composable
private fun StatusLine(label: String, value: String) {
    Row(Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.SpaceBetween, verticalAlignment = Alignment.CenterVertically) {
        Text(label, style = MaterialTheme.typography.bodyMedium)
        Text(value, style = MaterialTheme.typography.labelMedium, color = MaterialTheme.colorScheme.secondary)
    }
}
