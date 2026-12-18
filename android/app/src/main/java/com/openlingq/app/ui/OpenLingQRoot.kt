package com.openlingq.app.ui

import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.WindowInsets
import androidx.compose.foundation.layout.consumeWindowInsets
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.statusBarsPadding
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.Home
import androidx.compose.material.icons.filled.LocalLibrary
import androidx.compose.material.icons.filled.Settings
import androidx.compose.material.icons.filled.Style
import androidx.compose.material.icons.filled.Translate
import androidx.compose.material.icons.outlined.Home
import androidx.compose.material.icons.outlined.LocalLibrary
import androidx.compose.material.icons.outlined.Settings
import androidx.compose.material.icons.outlined.Style
import androidx.compose.material.icons.outlined.Translate
import androidx.compose.material3.Badge
import androidx.compose.material3.BadgedBox
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.NavigationBar
import androidx.compose.material3.NavigationBarItem
import androidx.compose.material3.NavigationRail
import androidx.compose.material3.NavigationRailItem
import androidx.compose.material3.Scaffold
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.platform.LocalWindowInfo
import androidx.compose.ui.unit.dp
import androidx.compose.ui.res.stringResource
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.navigation.NavDestination.Companion.hasRoute
import androidx.navigation.NavDestination.Companion.hierarchy
import androidx.navigation.NavGraph.Companion.findStartDestination
import androidx.navigation.NavHostController
import androidx.navigation.compose.NavHost
import androidx.navigation.compose.composable
import androidx.navigation.compose.currentBackStackEntryAsState
import androidx.navigation.compose.rememberNavController
import androidx.navigation.toRoute
import com.openlingq.app.R
import com.openlingq.app.data.SessionState
import com.openlingq.app.ui.components.Loading
import com.openlingq.app.ui.components.OfflineBanner
import com.openlingq.app.ui.components.appContainer
import com.openlingq.app.data.StartAttempt
import com.openlingq.app.ui.guided.CoursesScreen
import com.openlingq.app.ui.guided.PathScreen
import com.openlingq.app.ui.guided.PlayerScreen
import com.openlingq.app.ui.home.HomeScreen
import com.openlingq.app.ui.library.CourseScreen
import com.openlingq.app.ui.library.ImportScreen
import com.openlingq.app.ui.library.LibraryScreen
import com.openlingq.app.ui.reader.ReaderScreen
import com.openlingq.app.ui.review.ReviewScreen
import com.openlingq.app.ui.settings.LanguagePickerScreen
import com.openlingq.app.ui.settings.SettingsScreen
import com.openlingq.app.ui.signin.SignInScreen
import com.openlingq.app.ui.vocabulary.VocabularyScreen
import kotlin.reflect.KClass
import kotlinx.serialization.Serializable

@Serializable object HomeRoute
@Serializable object LibraryRoute
@Serializable object VocabularyRoute
@Serializable object ReviewRoute
@Serializable object SettingsRoute
@Serializable object ImportRoute
@Serializable object LanguageRoute
@Serializable data class ReaderRoute(val id: Long)
@Serializable data class CourseRoute(val id: Long, val title: String)
@Serializable object CoursesRoute
@Serializable data class GuidedPathRoute(val slug: String, val title: String)

/** A lesson ([lessonId]) or a unit test ([unitId]) to play; the other is -1. */
@Serializable data class PlayerRoute(val lessonId: Long = -1, val unitId: Long = -1) {
    val start get() = StartAttempt(lessonId = lessonId.takeIf { it > 0 }, unitId = unitId.takeIf { it > 0 })

    companion object {
        fun of(start: StartAttempt) = PlayerRoute(start.lessonId ?: -1, start.unitId ?: -1)
    }
}

private data class Tab(
    val route: Any,
    val type: KClass<*>,
    val label: Int,
    val icon: ImageVector,
    val selectedIcon: ImageVector,
)

private val tabs = listOf(
    Tab(HomeRoute, HomeRoute::class, R.string.nav_home, Icons.Outlined.Home, Icons.Filled.Home),
    Tab(LibraryRoute, LibraryRoute::class, R.string.nav_library, Icons.Outlined.LocalLibrary, Icons.Filled.LocalLibrary),
    Tab(VocabularyRoute, VocabularyRoute::class, R.string.nav_vocabulary, Icons.Outlined.Translate, Icons.Filled.Translate),
    Tab(ReviewRoute, ReviewRoute::class, R.string.nav_review, Icons.Outlined.Style, Icons.Filled.Style),
    Tab(SettingsRoute, SettingsRoute::class, R.string.nav_settings, Icons.Outlined.Settings, Icons.Filled.Settings),
)

@Composable
fun OpenLingQRoot() {
    val container = appContainer()
    val state by container.session.state.collectAsStateWithLifecycle()
    when (val current = state) {
        SessionState.Loading -> Surface(Modifier.fillMaxSize()) { Loading() }
        is SessionState.SignedOut -> SignInScreen(current.lastServer)
        is SessionState.SignedIn -> {
            LaunchedEffect(current.session.token) {
                // A Google redirect that arrived while signed in has nothing left to finish.
                container.authCallback.value = null
                container.account.refresh()
            }
            if (current.session.user.studyLanguage == null) {
                LanguagePickerScreen(onChosen = {}, onBack = null)
            } else {
                MainNavigation()
            }
        }
    }
}

@Composable
private fun MainNavigation() {
    val nav = rememberNavController()
    val entry by nav.currentBackStackEntryAsState()
    val destination = entry?.destination
    val showTabs = destination == null || tabs.any { tab -> destination.hierarchy.any { it.hasRoute(tab.type) } }
    val wide = with(LocalDensity.current) { LocalWindowInfo.current.containerSize.width.toDp() } >= 600.dp
    val container = appContainer()
    val due by container.learning.dueCount.collectAsStateWithLifecycle()

    fun select(tab: Tab) = nav.navigate(tab.route) {
        popUpTo(nav.graph.findStartDestination().id) { saveState = true }
        launchSingleTop = true
        restoreState = true
    }

    fun isSelected(tab: Tab) = destination?.hierarchy?.any { it.hasRoute(tab.type) } == true

    @Composable
    fun TabIcon(tab: Tab) {
        val selected = isSelected(tab)
        val icon = if (selected) tab.selectedIcon else tab.icon
        if (tab.type == ReviewRoute::class && due > 0) {
            // Sky like the web's primary; it stands out from the paler sky indicator of the selected tab.
            val colors = MaterialTheme.colorScheme
            BadgedBox(
                badge = {
                    Badge(
                        containerColor = colors.primary,
                        contentColor = colors.onPrimary,
                    ) { Text(if (due > 99) "99+" else "$due") }
                },
            ) { Icon(icon, null) }
        } else {
            Icon(icon, null)
        }
    }

    Row(Modifier.fillMaxSize()) {
        if (wide && showTabs) {
            NavigationRail(containerColor = MaterialTheme.colorScheme.surfaceContainerLow) {
                tabs.forEach { tab ->
                    NavigationRailItem(
                        selected = isSelected(tab),
                        onClick = { select(tab) },
                        icon = { TabIcon(tab) },
                        label = { Text(stringResource(tab.label)) },
                    )
                }
            }
        }
        Scaffold(
            modifier = Modifier.weight(1f),
            contentWindowInsets = WindowInsets(0),
            bottomBar = {
                if (!wide && showTabs) {
                    NavigationBar {
                        tabs.forEach { tab ->
                            NavigationBarItem(
                                selected = isSelected(tab),
                                onClick = { select(tab) },
                                icon = { TabIcon(tab) },
                                label = { Text(stringResource(tab.label), maxLines = 1) },
                            )
                        }
                    }
                }
            },
        ) { padding ->
            Column(Modifier.padding(padding).consumeWindowInsets(padding)) {
                Box(Modifier.weight(1f)) { AppNavHost(nav) }
                OfflineBanner()
            }
        }
    }
}

@Composable
private fun AppNavHost(nav: NavHostController) {
    NavHost(nav, startDestination = HomeRoute) {
        composable<HomeRoute> {
            HomeScreen(
                onOpenLesson = { nav.navigate(ReaderRoute(it)) },
                onReview = { nav.navigate(ReviewRoute) { launchSingleTop = true } },
                onImport = { nav.navigate(ImportRoute) },
                onCourses = { nav.navigate(CoursesRoute) },
                onOpenCourse = { slug, title -> nav.navigate(GuidedPathRoute(slug, title)) },
                onPlay = { nav.navigate(PlayerRoute.of(it)) },
            )
        }
        composable<LibraryRoute> {
            LibraryScreen(
                onOpenLesson = { nav.navigate(ReaderRoute(it)) },
                onOpenCourse = { id, title -> nav.navigate(CourseRoute(id, title)) },
                onImport = { nav.navigate(ImportRoute) },
                onGuidedCourses = { nav.navigate(CoursesRoute) },
            )
        }
        composable<VocabularyRoute> { VocabularyScreen() }
        composable<ReviewRoute> { ReviewScreen(onKeepReading = { nav.navigate(LibraryRoute) { launchSingleTop = true } }) }
        composable<SettingsRoute> { SettingsScreen(onChangeLanguage = { nav.navigate(LanguageRoute) }) }
        composable<LanguageRoute> {
            LanguagePickerScreen(onChosen = { nav.popBackStack() }, onBack = { nav.popBackStack() })
        }
        composable<ImportRoute> {
            ImportScreen(
                onBack = { nav.popBackStack() },
                onCreated = { lesson, ready ->
                    nav.popBackStack()
                    if (ready) nav.navigate(ReaderRoute(lesson)) else nav.navigate(LibraryRoute) { launchSingleTop = true }
                },
            )
        }
        composable<CourseRoute> { entry ->
            val route = entry.toRoute<CourseRoute>()
            CourseScreen(
                id = route.id,
                title = route.title,
                onBack = { nav.popBackStack() },
                onOpenLesson = { nav.navigate(ReaderRoute(it)) },
            )
        }
        composable<CoursesRoute> {
            CoursesScreen(
                onBack = { nav.popBackStack() },
                onOpenCourse = { slug, title -> nav.navigate(GuidedPathRoute(slug, title)) },
            )
        }
        composable<GuidedPathRoute> { entry ->
            val route = entry.toRoute<GuidedPathRoute>()
            PathScreen(
                slug = route.slug,
                title = route.title,
                onBack = { nav.popBackStack() },
                onPlay = { nav.navigate(PlayerRoute.of(it)) },
                onOpenReading = { nav.navigate(ReaderRoute(it)) },
            )
        }
        composable<PlayerRoute> { entry ->
            PlayerScreen(
                start = entry.toRoute<PlayerRoute>().start,
                onClose = { nav.popBackStack() },
                onCourse = { slug, title ->
                    // Back to the path the lesson was opened from, or to its course's path from Home.
                    if (nav.previousBackStackEntry?.destination?.hasRoute<GuidedPathRoute>() == true) {
                        nav.popBackStack()
                    } else {
                        nav.navigate(GuidedPathRoute(slug, title)) { popUpTo<PlayerRoute> { inclusive = true } }
                    }
                },
                onPlayNext = { next -> nav.navigate(PlayerRoute.of(next)) { popUpTo<PlayerRoute> { inclusive = true } } },
                onReview = { nav.navigate(ReviewRoute) { popUpTo<PlayerRoute> { inclusive = true } } },
            )
        }
        composable<ReaderRoute> { entry ->
            ReaderScreen(
                id = entry.toRoute<ReaderRoute>().id,
                onBack = { nav.popBackStack() },
                onOpenLesson = { id ->
                    nav.navigate(ReaderRoute(id)) { popUpTo<ReaderRoute> { inclusive = true } }
                },
            )
        }
    }
}
