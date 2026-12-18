package com.openlingq.app.ui.guided

import androidx.compose.foundation.BorderStroke
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.sizeIn
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.outlined.AcUnit
import androidx.compose.material.icons.outlined.Check
import androidx.compose.material.icons.outlined.LocalFireDepartment
import androidx.compose.material.icons.outlined.TrackChanges
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.Icon
import androidx.compose.material3.LinearProgressIndicator
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.SegmentedButton
import androidx.compose.material3.SegmentedButtonDefaults
import androidx.compose.material3.SingleChoiceSegmentedButtonRow
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.Immutable
import androidx.compose.runtime.ReadOnlyComposable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.luminance
import androidx.compose.ui.res.pluralStringResource
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.clearAndSetSemantics
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.heading
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import com.openlingq.app.R
import com.openlingq.app.data.StudyDay
import com.openlingq.app.data.StudyStats
import com.openlingq.app.ui.components.SectionCard
import com.openlingq.app.ui.settings.appLocale
import com.openlingq.app.ui.theme.trackColor
import java.text.NumberFormat
import java.time.LocalDate
import java.time.format.TextStyle

/** The web's emerald (right), orange (streak) and sky (freeze), light or dark. */
@Immutable
data class GuidedColors(val right: Color, val streak: Color, val freeze: Color)

@Composable
@ReadOnlyComposable
fun guidedColors(): GuidedColors =
    if (MaterialTheme.colorScheme.surface.luminance() < 0.5f) {
        GuidedColors(right = Color(0xFF34D399), streak = Color(0xFFFB923C), freeze = Color(0xFF38BDF8))
    } else {
        GuidedColors(right = Color(0xFF047857), streak = Color(0xFFEA580C), freeze = Color(0xFF0284C7))
    }

@Composable
fun streakText(streak: Int): String =
    if (streak == 0) stringResource(R.string.guided_no_streak) else pluralStringResource(R.plurals.guided_streak, streak, streak)

/** The streak, today's XP against the daily goal, the last seven days, and the goal to choose. */
@Composable
fun StudyStatsCard(stats: StudyStats, modifier: Modifier = Modifier, goals: List<Int>? = null, onGoal: ((Int) -> Unit)? = null) {
    val colors = guidedColors()
    val number = NumberFormat.getIntegerInstance(appLocale())
    SectionCard(null, modifier) {
        Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(8.dp)) {
            Icon(
                Icons.Outlined.LocalFireDepartment,
                null,
                tint = if (stats.streak > 0) colors.streak else MaterialTheme.colorScheme.onSurfaceVariant,
            )
            Column(Modifier.weight(1f)) {
                Text(streakText(stats.streak), style = MaterialTheme.typography.titleMedium, modifier = Modifier.semantics { heading() })
                Text(
                    if (stats.studiedToday || stats.streak == 0) pluralStringResource(R.plurals.guided_longest, stats.longest, stats.longest)
                    else stringResource(R.string.guided_study_today),
                    style = MaterialTheme.typography.bodySmall,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                )
            }
        }
        GoalProgress(stats)
        Week(stats.week)
        Row(horizontalArrangement = Arrangement.spacedBy(16.dp), verticalAlignment = Alignment.CenterVertically) {
            Row(Modifier.weight(1f), verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(6.dp)) {
                Icon(Icons.Outlined.AcUnit, null, Modifier.size(16.dp), tint = MaterialTheme.colorScheme.onSurfaceVariant)
                Text(
                    if (stats.freezes == 0) stringResource(R.string.guided_no_freeze)
                    else pluralStringResource(R.plurals.guided_freezes, stats.freezes, stats.freezes),
                    style = MaterialTheme.typography.bodySmall,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                )
            }
            Text(
                stringResource(R.string.guided_total_xp, number.format(stats.totalXp)),
                style = MaterialTheme.typography.bodySmall,
                color = MaterialTheme.colorScheme.onSurfaceVariant,
            )
        }
        Text(
            stringResource(R.string.guided_freezes_hint),
            style = MaterialTheme.typography.bodySmall,
            color = MaterialTheme.colorScheme.onSurfaceVariant,
        )
        if (goals != null && onGoal != null) GoalPicker(stats.dailyGoal, goals, onGoal)
    }
}

/** Today's XP against the goal, as a bar and in words. */
@Composable
fun GoalProgress(stats: StudyStats, modifier: Modifier = Modifier) {
    val number = NumberFormat.getIntegerInstance(appLocale())
    val words = stringResource(R.string.guided_goal, number.format(stats.todayXp), number.format(stats.dailyGoal))
    Column(modifier, verticalArrangement = Arrangement.spacedBy(6.dp)) {
        Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(6.dp)) {
            Icon(if (stats.goalMet) Icons.Outlined.Check else Icons.Outlined.TrackChanges, null, Modifier.size(16.dp))
            Text(
                stringResource(if (stats.goalMet) R.string.guided_goal_met else R.string.guided_today),
                style = MaterialTheme.typography.labelLarge,
                modifier = Modifier.weight(1f),
            )
            Text(words, style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
        }
        LinearProgressIndicator(
            progress = { (stats.todayXp.toFloat() / stats.dailyGoal.coerceAtLeast(1)).coerceIn(0f, 1f) },
            modifier = Modifier.fillMaxWidth().clearAndSetSemantics { contentDescription = words },
            trackColor = trackColor(),
        )
    }
}

/** The last seven days: goal reached (a check), some XP (the number), or kept by a freeze (a snowflake). */
@Composable
private fun Week(week: List<StudyDay>) {
    if (week.isEmpty()) return
    val locale = appLocale()
    val colors = guidedColors()
    Column(verticalArrangement = Arrangement.spacedBy(4.dp)) {
        Text(
            stringResource(R.string.guided_week),
            style = MaterialTheme.typography.labelMedium,
            color = MaterialTheme.colorScheme.onSurfaceVariant,
        )
        Row(Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.SpaceBetween) {
            week.forEach { day ->
                val date = runCatching { LocalDate.parse(day.day) }.getOrNull()
                val name = date?.dayOfWeek?.getDisplayName(TextStyle.FULL, locale) ?: day.day
                val label = when {
                    day.frozen -> stringResource(R.string.guided_day_frozen, name)
                    day.goalMet -> stringResource(R.string.guided_day_xp, name, day.xp) + ", " + stringResource(R.string.guided_day_goal_met)
                    else -> stringResource(R.string.guided_day_xp, name, day.xp)
                }
                Column(
                    horizontalAlignment = Alignment.CenterHorizontally,
                    verticalArrangement = Arrangement.spacedBy(2.dp),
                    modifier = Modifier.clearAndSetSemantics { contentDescription = label },
                ) {
                    Text(
                        date?.dayOfWeek?.getDisplayName(TextStyle.NARROW, locale) ?: "",
                        style = MaterialTheme.typography.labelSmall,
                        color = MaterialTheme.colorScheme.onSurfaceVariant,
                    )
                    val tint = when {
                        day.frozen -> colors.freeze
                        day.xp > 0 -> colors.streak
                        else -> MaterialTheme.colorScheme.outlineVariant
                    }
                    Surface(
                        shape = CircleShape,
                        color = if (day.goalMet || day.frozen) tint.copy(alpha = 0.15f) else Color.Transparent,
                        border = BorderStroke(if (day.goalMet || day.frozen) 1.5.dp else 1.dp, tint),
                        modifier = Modifier.sizeIn(minWidth = 32.dp, minHeight = 32.dp),
                    ) {
                        Box(contentAlignment = Alignment.Center, modifier = Modifier.size(32.dp)) {
                            when {
                                day.frozen -> Icon(Icons.Outlined.AcUnit, null, Modifier.size(16.dp), tint = tint)
                                day.goalMet -> Icon(Icons.Outlined.Check, null, Modifier.size(16.dp), tint = tint)
                                day.xp > 0 -> Text("${day.xp}", style = MaterialTheme.typography.labelSmall, fontWeight = FontWeight.Medium)
                            }
                        }
                    }
                }
            }
        }
    }
}

/** 10, 20, 30 or 50 XP a day. */
@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun GoalPicker(goal: Int, goals: List<Int>, onGoal: (Int) -> Unit, modifier: Modifier = Modifier) {
    Column(modifier, verticalArrangement = Arrangement.spacedBy(6.dp)) {
        Text(stringResource(R.string.guided_goal_label), style = MaterialTheme.typography.labelLarge)
        Text(
            stringResource(R.string.guided_goal_hint),
            style = MaterialTheme.typography.bodySmall,
            color = MaterialTheme.colorScheme.onSurfaceVariant,
        )
        SingleChoiceSegmentedButtonRow(Modifier.fillMaxWidth()) {
            goals.forEachIndexed { index, xp ->
                val description = stringResource(R.string.guided_goal_option, xp)
                SegmentedButton(
                    selected = xp == goal,
                    onClick = { if (xp != goal) onGoal(xp) },
                    shape = SegmentedButtonDefaults.itemShape(index, goals.size),
                    modifier = Modifier.semantics { contentDescription = description },
                    label = { Text(stringResource(R.string.guided_goal_short, xp), maxLines = 1) },
                )
            }
        }
    }
}
