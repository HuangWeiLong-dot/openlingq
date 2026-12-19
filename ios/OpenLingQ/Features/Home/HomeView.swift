import Charts
import SwiftUI

struct HomeView: View {
    @Environment(Session.self) private var session
    @State private var dashboard: Dashboard?
    @State private var error: String?
    @State private var path = NavigationPath()
    @State private var loadedRevision = -1
    @State private var playing: PlayRequest?

    var body: some View {
        NavigationStack(path: $path) {
            List {
                if let dashboard, let stats = dashboard.stats {
                    Section {
                        StatsGrid(stats: stats)
                            .listRowInsets(EdgeInsets())
                            .listRowBackground(Color.clear)
                    }
                    if session.due > 0 || stats.due > 0 {
                        Section {
                            Button {
                                session.selectedTab = .review
                            } label: {
                                Label {
                                    Text("Review \(max(session.due, stats.due)) words")
                                        .fontWeight(.semibold)
                                } icon: {
                                    Image(systemName: "rectangle.stack.fill")
                                }
                                .frame(maxWidth: .infinity)
                                .padding(.vertical, 6)
                            }
                            .brandProminent()
                            .listRowInsets(EdgeInsets())
                            .listRowBackground(Color.clear)
                        } footer: {
                            Text("Spaced repetition: each word returns just before you'd forget it.")
                        }
                    }
                    GuidedSection(dashboard: dashboard) { playing = .lesson($0) }
                    Section {
                        HistoryChart(history: stats.history)
                            .frame(height: 160)
                            .padding(.vertical, 8)
                    } header: {
                        Text("Known words")
                    } footer: {
                        Text("Your vocabulary over the last 30 days.")
                    }
                }

                Section("Continue reading") {
                    if let recent = dashboard?.recent, !recent.isEmpty {
                        ForEach(recent) { lesson in
                            NavigationLink(value: LessonRoute(id: lesson.id)) {
                                LessonRow(lesson: lesson)
                            }
                        }
                    } else if dashboard != nil {
                        VStack(alignment: .leading, spacing: 8) {
                            Text("Nothing to read yet")
                                .font(.headline)
                            Text("Paste a text, or import an article or a YouTube video.")
                                .foregroundStyle(.secondary)
                            Button("Import") { session.selectedTab = .library }
                                .buttonStyle(.bordered)
                        }
                        .padding(.vertical, 6)
                    }
                }
            }
            .overlay {
                if dashboard == nil {
                    if let error {
                        ContentUnavailableView {
                            Label("Couldn't load", systemImage: "wifi.exclamationmark")
                        } description: {
                            Text(error)
                        } actions: {
                            Button("Try again") { Task { await load() } }
                        }
                    } else {
                        ProgressView()
                    }
                }
            }
            .navigationTitle(greeting)
            .toolbar {
                if let language = session.language {
                    ToolbarItem(placement: .topBarTrailing) {
                        Text(language.localizedName)
                            .font(.subheadline.weight(.medium))
                            .foregroundStyle(.secondary)
                    }
                }
            }
            .safeAreaInset(edge: .bottom) { OfflineBanner().padding(.bottom, 8) }
            .refreshable { await load() }
            .task(id: session.user.studyLanguage) { await load() }
            .onAppear {
                if dashboard != nil, loadedRevision != session.vocabularyRevision { Task { await load() } }
            }
            .readingDestinations()
            .guidedDestinations()
            .fullScreenCover(item: $playing, onDismiss: { Task { await load() } }) { request in
                PlayerView(request: request, backend: session)
                    .environment(session)
            }
        }
        .onAppear {
            #if DEBUG
            if session.selectedTab == .home, let lesson = DebugLaunch.lesson, path.isEmpty {
                path.append(LessonRoute(id: lesson))
            }
            if session.selectedTab == .home, path.isEmpty, let screen = DebugLaunch.guided {
                path.append(GuidedRoute.courses)
                if screen != "courses" { path.append(GuidedRoute.path(screen)) }
            }
            #endif
        }
    }

    private var greeting: String {
        let first = session.user.name.split(separator: " ").first.map(String.init) ?? ""
        return first.isEmpty ? String(localized: "Hi there") : String(localized: "Hi \(first)")
    }

    private func load() async {
        loadedRevision = session.vocabularyRevision
        if dashboard == nil { dashboard = session.cache.load(Session.dashboardKey) }
        do {
            dashboard = try await session.fetch(.get("dashboard"), cacheKey: Session.dashboardKey)
            error = nil
            if let due = dashboard?.stats?.due { session.due = due }
        } catch {
            if dashboard == nil { self.error = error.localizedDescription }
        }
    }
}

private struct StatsGrid: View {
    let stats: Stats

    var body: some View {
        LazyVGrid(columns: [GridItem(.adaptive(minimum: 150), spacing: 12)], spacing: 12) {
            Tile(title: "Known words", value: stats.known, symbol: "checkmark.seal.fill", tint: .knownSwatch)
            Tile(title: "Learning", value: stats.learning, symbol: "graduationcap.fill", tint: .learningSwatch)
            Tile(title: "Due for review", value: stats.due, symbol: "rectangle.stack.fill", tint: .primary)
            Tile(title: "Reviewed today", value: stats.reviewedToday, symbol: "flame.fill", tint: .orange)
        }
    }

    private struct Tile: View {
        let title: LocalizedStringKey
        let value: Int
        let symbol: String
        let tint: Color

        var body: some View {
            VStack(alignment: .leading, spacing: 6) {
                Image(systemName: symbol)
                    .font(.title3)
                    .foregroundStyle(tint)
                Text(value, format: .number)
                    .font(.title.bold())
                    .contentTransition(.numericText())
                Text(title)
                    .font(.footnote)
                    .foregroundStyle(.secondary)
            }
            .frame(maxWidth: .infinity, alignment: .leading)
            .padding(14)
            .background(Color(.secondarySystemGroupedBackground), in: RoundedRectangle(cornerRadius: 14, style: .continuous))
            .accessibilityElement(children: .combine)
        }
    }
}

private struct HistoryChart: View {
    let history: [Stats.Day]

    private var points: [(date: Date, total: Int)] {
        history.compactMap { day in day.date.map { ($0, day.total) } }
    }

    var body: some View {
        Chart(points, id: \.date) { point in
            AreaMark(x: .value("Day", point.date, unit: .day), y: .value("Known words", point.total))
                .interpolationMethod(.monotone)
                .foregroundStyle(
                    LinearGradient(colors: [Color.primary.opacity(0.18), Color.primary.opacity(0.01)], startPoint: .top, endPoint: .bottom)
                )
            LineMark(x: .value("Day", point.date, unit: .day), y: .value("Known words", point.total))
                .interpolationMethod(.monotone)
                .foregroundStyle(Color.primary)
                .lineStyle(StrokeStyle(lineWidth: 2.5, lineCap: .round))
        }
        .chartXAxis {
            AxisMarks(values: .stride(by: .day, count: 7)) { _ in
                AxisGridLine()
                AxisValueLabel(format: .dateTime.day().month(.abbreviated))
            }
        }
        .chartYAxis {
            AxisMarks(position: .leading)
        }
    }
}

/// The streak and daily goal, and the guided course played last with its next lesson.
private struct GuidedSection: View {
    let dashboard: Dashboard
    let onPlay: (Int) -> Void

    var body: some View {
        if let study = dashboard.study {
            Section {
                StudyStatsCard(stats: study)
                    .listRowInsets(EdgeInsets())
                    .listRowBackground(Color.clear)
            }
        }
        Section {
            if let guided = dashboard.guided {
                NavigationLink(value: GuidedRoute.path(guided.slug)) {
                    VStack(alignment: .leading, spacing: 6) {
                        Text(guided.title)
                            .font(.headline)
                        HStack(spacing: 10) {
                            ProgressView(value: Double(guided.completedCount), total: Double(max(1, guided.lessonsCount)))
                                .frame(maxWidth: 120)
                                .tint(Color.knownSwatch)
                                .accessibilityHidden(true)
                            Text("\(guided.completedCount) of \(guided.lessonsCount) lessons done")
                                .font(.footnote)
                                .monospacedDigit()
                                .foregroundStyle(.secondary)
                        }
                    }
                    .padding(.vertical, 2)
                    .accessibilityElement(children: .combine)
                }
                .accessibilityIdentifier("home-guided-course")
                if let next = guided.next {
                    Button {
                        onPlay(next.id)
                    } label: {
                        Label {
                            Text("Next: \(next.title)")
                                .fontWeight(.semibold)
                                .lineLimit(2)
                        } icon: {
                            Image(systemName: "play.fill")
                        }
                        .frame(maxWidth: .infinity)
                        .padding(.vertical, 6)
                    }
                    .brandProminent()
                    .listRowInsets(EdgeInsets())
                    .listRowBackground(Color.clear)
                    .accessibilityIdentifier("home-guided-next")
                }
            } else {
                NavigationLink(value: GuidedRoute.courses) {
                    VStack(alignment: .leading, spacing: 4) {
                        Text("Start a guided course")
                            .font(.headline)
                        Text("Five-minute lessons from your first words, with every word joining your reviews.")
                            .font(.subheadline)
                            .foregroundStyle(.secondary)
                    }
                    .padding(.vertical, 2)
                }
                .accessibilityIdentifier("home-guided-start")
            }
        } header: {
            HStack {
                Text("Guided courses")
                Spacer()
                if dashboard.guided != nil {
                    NavigationLink(value: GuidedRoute.courses) {
                        Text("Browse courses")
                            .font(.footnote.weight(.medium))
                            .textCase(nil)
                    }
                    .accessibilityIdentifier("home-guided-browse")
                }
            }
        }
    }
}

extension Session {
    /// The dashboard names the course in the interface language, so its cache is kept by it.
    static var dashboardKey: String { "dashboard-\(APIClient.acceptLanguage)" }
}
