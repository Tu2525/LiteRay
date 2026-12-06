package app.literay.spike

import android.app.Activity
import android.content.Intent
import android.net.VpnService
import android.os.Bundle
import androidx.activity.compose.setContent
import androidx.activity.ComponentActivity
import androidx.compose.foundation.layout.*
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Modifier
import androidx.compose.ui.unit.dp
import kotlinx.coroutines.delay

private fun fmt(b: Long): String = when {
    b < 1024 -> "$b B"
    b < 1024 * 1024 -> String.format(java.util.Locale.US, "%.1f KB", b / 1024.0)
    b < 1024L * 1024 * 1024 -> String.format(java.util.Locale.US, "%.1f MB", b / (1024.0 * 1024))
    else -> String.format(java.util.Locale.US, "%.1f GB", b / (1024.0 * 1024 * 1024))
}

class MainActivity : ComponentActivity() {
    private var pending = ""
    private val perm = registerForActivityResult(androidx.activity.result.contract.ActivityResultContracts.StartActivityForResult()) {
        if (it.resultCode == Activity.RESULT_OK) startService(Intent(this, SpikeVpnService::class.java).putExtra("config", pending))
    }
    override fun onCreate(s: Bundle?) {
        super.onCreate(s)
        setContent { MaterialTheme { Column(Modifier.fillMaxSize().padding(16.dp).statusBarsPadding(), verticalArrangement = Arrangement.spacedBy(8.dp)) {
            var cfg by remember { mutableStateOf(java.io.File(filesDir, "cfg.json").takeIf { it.exists() }?.readText() ?: "") }
            var st by remember { mutableStateOf("idle") }
            var traffic by remember { mutableStateOf("") }
            LaunchedEffect(Unit) {
                while (true) {
                    st = Status.msg
                    traffic = "up ${fmt(Status.up)}/s  down ${fmt(Status.down)}/s\nsession up ${fmt(Status.upTotal)}  down ${fmt(Status.downTotal)}  conns ${Status.conns}"
                    delay(500)
                }
            }
            Text("LiteRay spike: $st")
            Text(traffic)
            OutlinedTextField(cfg, { cfg = it }, Modifier.weight(1f).fillMaxWidth(), label = { Text("sing-box JSON (with tun inbound)") })
            Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                Button({ pending = cfg; val i = VpnService.prepare(this@MainActivity); if (i != null) perm.launch(i) else startService(Intent(this@MainActivity, SpikeVpnService::class.java).putExtra("config", cfg)) }) { Text("Connect") }
                Button({ startService(Intent(this@MainActivity, SpikeVpnService::class.java).setAction("stop")) }) { Text("Disconnect") }
            }
        } } }
    }
}
