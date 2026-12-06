package app.literay.spike

import org.json.JSONObject
import java.io.File
import java.time.LocalDate

/** Per-server, per-day traffic: {serverId: {"2026-12-06": [up, down]}}. Saved on each add (small file). */
class UsageStore(private val file: File) {
    private val o = try { JSONObject(file.readText()) } catch (_: Exception) { JSONObject() }

    @Synchronized fun add(id: String, up: Long, down: Long) {
        if (up <= 0 && down <= 0) return
        val s = o.optJSONObject(id) ?: JSONObject().also { o.put(id, it) }
        val d = LocalDate.now().toString()
        val a = s.optJSONArray(d)
        s.put(d, org.json.JSONArray(listOf((a?.optLong(0) ?: 0) + up.coerceAtLeast(0), (a?.optLong(1) ?: 0) + down.coerceAtLeast(0))))
        file.writeText(o.toString())
    }

    /** [up, down] for [daysAgo] days back (0 = today). */
    @Synchronized fun day(id: String, daysAgo: Long): Pair<Long, Long> =
        o.optJSONObject(id)?.optJSONArray(LocalDate.now().minusDays(daysAgo).toString())?.let { it.optLong(0) to it.optLong(1) } ?: (0L to 0L)

    @Synchronized fun total(id: String, days: Long): Long = (0 until days).sumOf { day(id, it).let { p -> p.first + p.second } }
    @Synchronized fun total(id: String): Long = allTime(id)
    private fun allTime(id: String): Long = o.optJSONObject(id)?.let { s -> s.keys().asSequence().sumOf { k -> s.getJSONArray(k).let { it.optLong(0) + it.optLong(1) } } } ?: 0L

    @Synchronized fun reset(id: String) { o.remove(id); file.writeText(o.toString()) }
}
