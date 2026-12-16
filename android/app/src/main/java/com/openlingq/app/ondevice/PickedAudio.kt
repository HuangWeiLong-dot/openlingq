package com.openlingq.app.ondevice

import android.content.Context
import android.net.Uri
import android.provider.OpenableColumns
import java.io.IOException
import okhttp3.MediaType
import okhttp3.MediaType.Companion.toMediaTypeOrNull
import okhttp3.RequestBody
import okio.BufferedSink
import okio.source

/** A recording picked with the system file picker. */
data class PickedAudio(val uri: Uri, val name: String, val mimeType: String?, val size: Long) {
    /** The name without its extension, for a default lesson title. */
    val title: String get() = name.substringBeforeLast('.').ifBlank { name }

    /** Streams the file straight from its provider, so it's never copied. */
    fun body(context: Context): RequestBody = object : RequestBody() {
        override fun contentType(): MediaType? = mimeType?.toMediaTypeOrNull()

        override fun contentLength(): Long = size

        override fun writeTo(sink: BufferedSink) {
            val stream = context.contentResolver.openInputStream(uri) ?: throw IOException("Can't read $name")
            stream.source().use { sink.writeAll(it) }
        }
    }

    companion object {
        fun from(context: Context, uri: Uri): PickedAudio {
            val resolver = context.contentResolver
            var name = uri.lastPathSegment ?: "audio"
            var size = -1L
            resolver.query(uri, arrayOf(OpenableColumns.DISPLAY_NAME, OpenableColumns.SIZE), null, null, null)?.use { cursor ->
                if (cursor.moveToFirst()) {
                    cursor.getColumnIndex(OpenableColumns.DISPLAY_NAME).takeIf { it >= 0 && !cursor.isNull(it) }?.let { name = cursor.getString(it) }
                    cursor.getColumnIndex(OpenableColumns.SIZE).takeIf { it >= 0 && !cursor.isNull(it) }?.let { size = cursor.getLong(it) }
                }
            }
            return PickedAudio(uri, name, resolver.getType(uri), size)
        }
    }
}
