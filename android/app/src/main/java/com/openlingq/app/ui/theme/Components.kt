package com.openlingq.app.ui.theme

import androidx.compose.foundation.text.selection.TextSelectionColors
import androidx.compose.material3.AssistChipDefaults
import androidx.compose.material3.ButtonDefaults
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedTextFieldDefaults
import androidx.compose.material3.SliderDefaults
import androidx.compose.ui.graphics.Color
import androidx.compose.runtime.Composable

// Material colours these components with primary. The primary is a light yellow, which works as a
// fill but not as text or thin lines on white, so they stay neutral like the web's links and
// outline buttons, and focused fields use the ring colour.

@Composable
fun neutralTextButtonColors() = ButtonDefaults.textButtonColors(contentColor = MaterialTheme.colorScheme.onSurface)

@Composable
fun neutralOutlinedButtonColors() = ButtonDefaults.outlinedButtonColors(contentColor = MaterialTheme.colorScheme.onSurface)

@Composable
fun neutralTonalButtonColors() = ButtonDefaults.filledTonalButtonColors(
    containerColor = MaterialTheme.colorScheme.surfaceContainerHigh,
    contentColor = MaterialTheme.colorScheme.onSurface,
)

@Composable
fun neutralAssistChipColors() = AssistChipDefaults.assistChipColors(
    leadingIconContentColor = MaterialTheme.colorScheme.onSurfaceVariant,
    trailingIconContentColor = MaterialTheme.colorScheme.onSurfaceVariant,
)

@Composable
fun fieldColors() = LocalRingColor.current.let { ring ->
    OutlinedTextFieldDefaults.colors(
        focusedBorderColor = ring,
        focusedLabelColor = MaterialTheme.colorScheme.onSurface,
        cursorColor = MaterialTheme.colorScheme.onSurface,
        selectionColors = TextSelectionColors(handleColor = ring, backgroundColor = ring.copy(alpha = 0.4f)),
    )
}

/** Material draws progress and slider tracks in secondaryContainer, which is yellow here like the indicator. */
@Composable
fun trackColor(): Color = MaterialTheme.colorScheme.surfaceContainerHighest

@Composable
fun sliderColors() = SliderDefaults.colors(inactiveTrackColor = trackColor())
