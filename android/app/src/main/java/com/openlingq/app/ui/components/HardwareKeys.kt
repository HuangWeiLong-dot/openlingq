package com.openlingq.app.ui.components

import android.view.KeyEvent
import androidx.compose.runtime.Composable
import androidx.compose.runtime.DisposableEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.rememberUpdatedState

/**
 * Keyboard shortcuts that work whatever has the focus, which Compose's key
 * modifiers don't: MainActivity hands every key here first. The newest
 * screen's handler answers; it acts on the key's release and claims its press.
 */
object HardwareKeys {
    private val handlers = ArrayDeque<(Int) -> (() -> Unit)?>()

    /** True when a screen took the key. */
    fun dispatch(event: KeyEvent): Boolean {
        val action = synchronized(handlers) { handlers.lastOrNull() }?.invoke(event.keyCode) ?: return false
        if (event.action == KeyEvent.ACTION_UP) action()
        return true
    }

    internal fun add(handler: (Int) -> (() -> Unit)?) = synchronized(handlers) { handlers.addLast(handler) }

    internal fun remove(handler: (Int) -> (() -> Unit)?) = synchronized(handlers) { handlers.remove(handler) }
}

/** While on screen, [onKey] maps a key code to what it does, or null to leave the key alone. */
@Composable
fun KeyShortcuts(onKey: (keyCode: Int) -> (() -> Unit)?) {
    val current by rememberUpdatedState(onKey)
    DisposableEffect(Unit) {
        val handler: (Int) -> (() -> Unit)? = { current(it) }
        HardwareKeys.add(handler)
        onDispose { HardwareKeys.remove(handler) }
    }
}

fun isEnter(keyCode: Int) = keyCode == KeyEvent.KEYCODE_ENTER || keyCode == KeyEvent.KEYCODE_NUMPAD_ENTER

/** 0 for the 1 key, up to 8 for 9 (top row or keypad); -1 otherwise. */
fun digitIndex(keyCode: Int) = when (keyCode) {
    in KeyEvent.KEYCODE_1..KeyEvent.KEYCODE_9 -> keyCode - KeyEvent.KEYCODE_1
    in KeyEvent.KEYCODE_NUMPAD_1..KeyEvent.KEYCODE_NUMPAD_9 -> keyCode - KeyEvent.KEYCODE_NUMPAD_1
    else -> -1
}
