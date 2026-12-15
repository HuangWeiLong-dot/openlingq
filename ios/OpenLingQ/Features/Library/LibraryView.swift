import SwiftUI

struct LibraryView: View {
    @Environment(Session.self) private var session
    @State private var library: Library?
    @State private var error: String?
    @State private var importing = false
    @State private var path = NavigationPath()
    @State private var courseToDelete: Course?

    private var hasProcessing: Bool {
        library?.lessons.contains { $0.status == .processing } ?? false
    }

    var body: some View {
        NavigationStack(path: $path) {
            List {
                if let library {
                    if !library.courses.isEmpty {
                        Section("Books") {
                            ForEach(library.courses) { course in
                                NavigationLink(value: CourseRoute(course: course)) {
                                    CourseRow(course: course)
                                }
                                .swipeActions {
                                    Button("Delete", systemImage: "trash", role: .destructive) { courseToDelete = course }
                                }
                            }
                        }
                    }
                    Section {
                        ForEach(library.lessons) { lesson in
                            NavigationLink(value: LessonRoute(id: lesson.id)) {
                                LessonRow(lesson: lesson)
                            }
                        }
                        .onDelete { offsets in
                            let lessons = offsets.map { library.lessons[$0] }
                            lessons.forEach(delete)
                        }
                    } header: {
                        if !library.lessons.isEmpty { Text("Lessons") }
                    }
                }
            }
            .overlay { placeholder }
            .navigationTitle("Library")
            .toolbar {
                ToolbarItem(placement: .primaryAction) {
                    Button("Import", systemImage: "plus") { importing = true }
                        .accessibilityIdentifier("import")
                }
            }
            .safeAreaInset(edge: .bottom) { OfflineBanner().padding(.bottom, 8) }
            .refreshable { await load() }
            .task(id: session.user.studyLanguage) { await load() }
            .onAppear {
                // Back from a lesson that may have been finished or deleted.
                if library != nil { Task { await load() } }
            }
            .task(id: hasProcessing) {
                // Imports finish in the background; check on them until they're done.
                while hasProcessing, !Task.isCancelled {
                    try? await Task.sleep(for: .seconds(3))
                    await load()
                }
            }
            .sheet(isPresented: $importing) {
                ImportView { lesson in
                    library?.lessons.insert(lesson, at: 0)
                    if lesson.status == .ready { path.append(LessonRoute(id: lesson.id)) }
                }
                .tint(.primary)
            }
            .confirmationDialog(
                "Delete this book and all its chapters? Your words are kept.",
                isPresented: Binding(get: { courseToDelete != nil }, set: { if !$0 { courseToDelete = nil } }),
                titleVisibility: .visible,
                presenting: courseToDelete
            ) { course in
                Button("Delete book", role: .destructive) { delete(course) }
            }
            .errorAlert($error)
            .readingDestinations()
        }
        .onAppear {
            #if DEBUG
            if DebugLaunch.sheet == "import" { importing = true }
            if session.selectedTab == .library, path.isEmpty {
                if let lesson = DebugLaunch.lesson { path.append(LessonRoute(id: lesson)) }
            }
            #endif
        }
    }

    @ViewBuilder private var placeholder: some View {
        if let library {
            if library.lessons.isEmpty && library.courses.isEmpty {
                ContentUnavailableView {
                    Label("Nothing to read yet", systemImage: "books.vertical")
                } description: {
                    Text("Paste a text, or import an article or a YouTube video.")
                } actions: {
                    Button("Import") { importing = true }
                        .brandProminent()
                }
            }
        } else if let error {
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

    private func load() async {
        if library == nil { library = session.cache.load("library") }
        do {
            library = try await session.fetch(.get("lessons"), cacheKey: "library")
        } catch {
            if library == nil { self.error = error.localizedDescription }
        }
    }

    private func delete(_ lesson: Lesson) {
        library?.lessons.removeAll { $0.id == lesson.id }
        session.cache.remove("reader-\(lesson.id)")
        Task {
            do {
                try await session.perform(.delete("lessons/\(lesson.id)"))
                if let library { session.cache.save(library, "library") }
            } catch {
                self.error = error.localizedDescription
                await load()
            }
        }
    }

    private func delete(_ course: Course) {
        library?.courses.removeAll { $0.id == course.id }
        Task {
            do {
                try await session.perform(.delete("courses/\(course.id)"))
                if let library { session.cache.save(library, "library") }
            } catch {
                self.error = error.localizedDescription
                await load()
            }
        }
    }
}

private struct CourseRow: View {
    let course: Course

    var body: some View {
        HStack(spacing: 12) {
            Image(systemName: "book.closed.fill")
                .font(.title3)
                .foregroundStyle(.primary)
                .frame(width: 40, height: 40)
                .background(Color(.tertiarySystemFill), in: RoundedRectangle(cornerRadius: 8, style: .continuous))
            VStack(alignment: .leading, spacing: 3) {
                Text(course.title).lineLimit(2)
                HStack(spacing: 4) {
                    if let author = course.author, !author.isEmpty { Text(author) }
                    if let count = course.lessonsCount { Text("\(count) chapters") }
                }
                .font(.footnote)
                .foregroundStyle(.secondary)
            }
        }
    }
}

struct CourseView: View {
    let course: Course

    @Environment(Session.self) private var session
    @State private var detail: CourseDetail?
    @State private var error: String?

    var body: some View {
        List {
            if let detail {
                Section {
                    ForEach(detail.lessons) { lesson in
                        NavigationLink(value: LessonRoute(id: lesson.id)) {
                            LessonRow(lesson: lesson)
                        }
                    }
                } header: {
                    let done = detail.lessons.filter { $0.completedAt != nil }.count
                    Text("\(done) of \(detail.lessons.count) read")
                }
            }
        }
        .overlay {
            if detail == nil {
                if let error {
                    ContentUnavailableView("Couldn't load", systemImage: "wifi.exclamationmark", description: Text(error))
                } else {
                    ProgressView()
                }
            }
        }
        .navigationTitle(course.title)
        .refreshable { await load() }
        .task { await load() }
    }

    private func load() async {
        let key = "course-\(course.id)"
        if detail == nil { detail = session.cache.load(key) }
        do {
            detail = try await session.fetch(.get("courses/\(course.id)"), cacheKey: key)
        } catch {
            if detail == nil { self.error = error.localizedDescription }
        }
    }
}
