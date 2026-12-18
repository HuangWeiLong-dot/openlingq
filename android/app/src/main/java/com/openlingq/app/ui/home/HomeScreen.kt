package com.openlingq.app.ui.home

import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.widthIn
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.outlined.ArrowForward
import androidx.compose.material.icons.outlined.Add
import androidx.compose.material.icons.outlined.AutoStories
import androidx.compose.material3.Button
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Scaffold
import androidx.compose.material3.Text
import androidx.compose.material3.TopAppBar
import androidx.compose.material3.pulltorefresh.PullToRefreshBox
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.res.pluralStringResource
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.LifecycleResumeEffect
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.lifecycle.viewmodel.compose.viewModel
import com.openlingq.app.R
import com.openlingq.app.data.CourseProgress
import com.openlingq.app.data.StartAttempt
import com.openlingq.app.data.Stats
import com.openlingq.app.data.StudyStats
import com.openlingq.app.ui.guided.GoalProgress
import com.openlingq.app.ui.guided.guidedColors
import com.openlingq.app.ui.guided.streakText
import com.openlingq.app.ui.theme.neutralOutlinedButtonColors
import androidx.compose.material3.OutlinedButton
import androidx.compose.material.icons.outlined.LocalFireDepartment
import androidx.compose.material.icons.outlined.School
import com.openlingq.app.ui.components.EmptyState
import com.openlingq.app.ui.settings.appLocale
import com.openlingq.app.ui.settings.languageName
import com.openlingq.app.ui.components.ErrorState
import com.openlingq.app.ui.components.LessonRow
import com.openlingq.app.ui.components.Loading
import com.openlingq.app.ui.components.Readable
import com.openlingq.app.ui.components.SectionCard
import com.openlingq.app.ui.components.appContainer
import java.text.NumberFormat

@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun HomeScreen(
    onOpenLesson: (Long) -> Unit,
    onReview: () -> Unit,
    onImport: () -> Unit,
    onCourses: () -> Unit = {},
    onOpenCourse: (slug: String, title: String) -> Unit = { _, _ -> },
    onPlay: (StartAttempt) -> Unit = {},
    model: HomeViewModel = viewModel(),
) {
    val state by model.state.collectAsStateWithLifecycle()
    val session by appContainer().session.state.collectAsStateWithLifecycle()
    val user = (session as? com.openlingq.app.data.SessionState.SignedIn)?.session
    val studyLanguageName = user?.user?.studyLanguage.orEmpty().let { code ->
        languageName(code, user?.instance?.languages?.firstOrNull { it.code == code }?.name ?: code, appLocale())
    }
    LifecycleResumeEffect(Unit) {
        if (state.dashboard != null) model.refresh()
        onPauseOrDispose { }
    }

    Scaffold(
        topBar = {
            TopAppBar(
                title = {
                    Column {
                        Text(stringResource(R.string.greeting, user?.user?.name?.substringBefore(' ').orEmpty()))
                        Text(
                            stringResource(R.string.studying, studyLanguageName),
                            style = MaterialTheme.typography.bodySmall,
                            color = MaterialTheme.colorScheme.onSurfaceVariant,
                        )
                    }
                },
            )
        },
    ) { padding ->
        val dashboard = state.dashboard
        PullToRefreshBox(
            isRefreshing = state.refreshing && dashboard != null,
            onRefresh = model::refresh,
            modifier = Modifier.padding(padding).fillMaxSize(),
        ) {
            when {
                dashboard != null -> Readable {
                    LazyColumn(
                        contentPadding = PaddingValues(16.dp),
                        verticalArrangement = Arrangement.spacedBy(16.dp),
                        modifier = Modifier.fillMaxSize(),
                    ) {
                        val stats = dashboard.stats ?: Stats()
                        item { ReviewCard(stats.due, onReview) }
                        dashboard.study?.let { study ->
                            item { GuidedCard(study, dashboard.guided, onCourses, onOpenCourse, onPlay) }
                        }
                        if (dashboard.recent.isEmpty()) {
                            item {
                                EmptyState(
                                    Icons.Outlined.AutoStories,
                                    stringResource(R.string.home_empty_title),
                                    stringResource(R.string.home_empty_hint),
                                    Modifier.widthIn(max = 720.dp),
                                ) {
                                    Button(onClick = onImport) {
                                        Icon(Icons.Outlined.Add, null)
                                        Text(stringResource(R.string.import_lesson), Modifier.padding(start = 8.dp))
                                    }
                                }
                            }
                        } else {
                            item {
                                Column {
                                    Text(stringResource(R.string.continue_reading), style = MaterialTheme.typography.titleMedium)
                                    dashboard.recent.take(3).forEach { lesson ->
                                        LessonRow(
                                            lesson,
                                            Modifier.clip(MaterialTheme.shapes.medium).clickable { onOpenLesson(lesson.id) },
                                            horizontalPadding = 0.dp,
                                        )
                                    }
                                }
                            }
                        }
                        item { StatsGrid(stats) }
                        if (stats.history.size > 1) {
                            item {
                                SectionCard(stringResource(R.string.history_title), hint = stringResource(R.string.history_hint)) {
                                    HistoryChart(stats.history)
                                }
                            }
                        }
                    }
                }
                state.error != null -> ErrorState(state.error!!, model::refresh)
                else -> Loading()
            }
        }
    }
}

@Composable
private fun ReviewCard(due: Int, onReview: () -> Unit) {
    SectionCard(null) {
        Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(16.dp)) {
            Column(Modifier.weight(1f), verticalArrangement = Arrangement.spacedBy(2.dp)) {
                Text(
                    stringResource(R.string.stats_due),
                    style = MaterialTheme.typography.labelMedium,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                )
                Text(
                    if (due > 0) NumberFormat.getIntegerInstance().format(due) else stringResource(R.string.nothing_due),
                    style = if (due > 0) MaterialTheme.typography.headlineMedium else MaterialTheme.typography.titleMedium,
                    fontWeight = FontWeight.SemiBold,
                )
                Text(
                    stringResource(if (due > 0) R.string.review_srs_hint else R.string.nothing_due_hint),
                    style = MaterialTheme.typography.bodySmall,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                )
            }
        }
        if (due > 0) {
            Button(onClick = onReview, modifier = Modifier.fillMaxWidth()) {
                Text(pluralStringResource(R.plurals.review_words, due, due))
                Icon(Icons.AutoMirrored.Outlined.ArrowForward, null, Modifier.padding(start = 8.dp))
            }
        }
    }
}

/** The streak, today's XP against the goal, and the guided course to carry on with. */
@Composable
private fun GuidedCard(
    study: StudyStats,
    course: CourseProgress?,
    onCourses: () -> Unit,
    onOpenCourse: (String, String) -> Unit,
    onPlay: (StartAttempt) -> Unit,
) {
    val colors = guidedColors()
    SectionCard(null) {
        Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(8.dp)) {
            Icon(
                Icons.Outlined.LocalFireDepartment,
                null,
                tint = if (study.streak > 0) colors.streak else MaterialTheme.colorScheme.onSurfaceVariant,
            )
            Column(Modifier.weight(1f)) {
                Text(streakText(study.streak), style = MaterialTheme.typography.titleMedium)
                if (!study.studiedToday && study.streak > 0) {
                    Text(
                        stringResource(R.string.guided_study_today),
                        style = MaterialTheme.typography.bodySmall,
                        color = MaterialTheme.colorScheme.onSurfaceVariant,
                    )
                }
            }
        }
        GoalProgress(study)
        if (course != null) {
            Column(
                Modifier.fillMaxWidth().clip(MaterialTheme.shapes.medium).clickable { onOpenCourse(course.slug, course.title) },
                verticalArrangement = Arrangement.spacedBy(2.dp),
            ) {
                Text(course.title, style = MaterialTheme.typography.titleSmall)
                Text(
                    stringResource(R.string.guided_progress, course.completedCount, course.lessonsCount),
                    style = MaterialTheme.typography.bodySmall,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                )
            }
            val next = course.next
            if (next != null) {
                Button(onClick = { onPlay(StartAttempt(lessonId = next.id)) }, modifier = Modifier.fillMaxWidth()) {
                    Text(stringResource(R.string.guided_home_next, next.title), maxLines = 2)
                    Icon(Icons.AutoMirrored.Outlined.ArrowForward, null, Modifier.padding(start = 8.dp))
                }
            }
            OutlinedButton(colors = neutralOutlinedButtonColors(), onClick = onCourses, modifier = Modifier.fillMaxWidth()) {
                Text(stringResource(R.string.guided_browse))
            }
        } else {
            Column(verticalArrangement = Arrangement.spacedBy(2.dp)) {
                Text(stringResource(R.string.guided_home_start), style = MaterialTheme.typography.titleSmall)
                Text(
                    stringResource(R.string.guided_home_start_hint),
                    style = MaterialTheme.typography.bodySmall,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                )
            }
            Button(onClick = onCourses, modifier = Modifier.fillMaxWidth()) {
                Icon(Icons.Outlined.School, null)
                Text(stringResource(R.string.guided_browse), Modifier.padding(start = 8.dp))
            }
        }
    }
}

@Composable
private fun StatsGrid(stats: Stats) {
    val number = NumberFormat.getIntegerInstance()
    val tiles = listOf(
        R.string.stats_known to stats.known,
        R.string.stats_learning to stats.learning,
        R.string.stats_lessons to stats.completed,
        R.string.stats_reviewed_today to stats.reviewedToday,
    )
    Column(verticalArrangement = Arrangement.spacedBy(12.dp)) {
        tiles.chunked(2).forEach { row ->
            Row(horizontalArrangement = Arrangement.spacedBy(12.dp)) {
                row.forEach { (label, value) ->
                    SectionCard(null, Modifier.weight(1f)) {
                        Column(verticalArrangement = Arrangement.spacedBy(2.dp)) {
                            Text(
                                stringResource(label),
                                style = MaterialTheme.typography.labelMedium,
                                color = MaterialTheme.colorScheme.onSurfaceVariant,
                                maxLines = 1,
                            )
                            Text(
                                number.format(value),
                                style = MaterialTheme.typography.headlineMedium,
                                fontWeight = FontWeight.SemiBold,
                            )
                        }
                    }
                }
            }
        }
    }
}
