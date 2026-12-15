package com.openlingq.app.data

import java.net.URI

object ServerAddress {
    private val ipv4 = Regex("""^\d{1,3}(\.\d{1,3}){3}$""")

    /**
     * Turns what someone typed into a server URL without a trailing slash, or
     * null when it can't be one. Without a scheme, local addresses (localhost,
     * IPs, names without a dot, .local) get http://, since self-hosters
     * usually serve plain http on their LAN; everything else gets https://.
     */
    fun normalize(input: String): String? {
        val trimmed = input.trim().trimEnd('/')
        if (trimmed.isEmpty() || trimmed.any { it.isWhitespace() }) return null

        val withScheme = when {
            trimmed.contains("://") -> trimmed
            else -> "${if (isLocal(hostOf(trimmed))) "http" else "https"}://$trimmed"
        }
        val uri = runCatching { URI(withScheme) }.getOrNull() ?: return null
        val scheme = uri.scheme?.lowercase()
        val host = uri.host?.lowercase()
        if (scheme !in setOf("http", "https") || host.isNullOrEmpty()) return null

        val port = if (uri.port == -1) "" else ":${uri.port}"
        val path = uri.rawPath.orEmpty().trimEnd('/')
        return "$scheme://$host$port$path"
    }

    fun apiBase(server: String) = "${server.trimEnd('/')}/api/v1/"

    private fun hostOf(address: String): String {
        val authority = address.substringBefore('/')
        return if (authority.startsWith("[")) authority.substringBefore(']') + "]"
        else authority.substringBefore(':').lowercase()
    }

    private fun isLocal(host: String) =
        host == "localhost" || ipv4.matches(host) || host.startsWith("[") || !host.contains('.') || host.endsWith(".local")
}
