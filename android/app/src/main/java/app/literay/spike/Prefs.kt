package app.literay.spike

import android.content.Context
import org.json.JSONArray

/** App settings shared by the Apps, Websites and Settings screens and read by the VPN service. */
class Prefs(ctx: Context) {
    private val sp = ctx.getSharedPreferences("literay", Context.MODE_PRIVATE)

    /** "bypass": listed apps go direct, the rest use the VPN. "proxy_only": only listed apps use the VPN. (Same names as the Windows app.) */
    var appsMode: String
        get() = sp.getString("apps_mode", "bypass") ?: "bypass"
        set(v) { sp.edit().putString("apps_mode", v).apply() }

    /** Android package names. */
    var apps: Set<String>
        get() = sp.getStringSet("apps", emptySet()) ?: emptySet()
        set(v) { sp.edit().putStringSet("apps", v).apply() }

    /** Domain suffixes that bypass the VPN, lowercase, no scheme or path. */
    var sites: List<String>
        get() = try { JSONArray(sp.getString("sites", "[]")).let { a -> (0 until a.length()).map { a.getString(it) } } } catch (_: Exception) { emptyList() }
        set(v) { sp.edit().putString("sites", JSONArray(v).toString()).apply() }

    /** Link of the server chosen on the Servers tab. */
    var selected: String
        get() = sp.getString("selected", "") ?: ""
        set(v) { sp.edit().putString("selected", v).apply() }
}
