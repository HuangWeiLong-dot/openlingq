import SwiftUI

struct VocabularyView: View {
    enum Filter: String, CaseIterable, Identifiable {
        case learning, known, ignored, all
        var id: Self { self }

        var label: LocalizedStringKey {
            switch self {
            case .learning: "Learning"
            case .known: "Known"
            case .ignored: "Ignored"
            case .all: "All"
            }
        }
    }

    @Environment(Session.self) private var session
    @State private var filter: Filter = .learning
    @State private var search = ""
    @State private var terms: [Term] = []
    @State private var page = 0
    @State private var lastPage = 1
    @State private var total: Int?
    @State private var loading = false
    @State private var loaded = false
    @State private var editing: Term?
    @State private var error: String?
    @State private var loadedRevision = -1

    private var query: String { "\(filter.rawValue)|\(search)|\(session.user.studyLanguage ?? "")" }
    private var cacheKey: String? { search.isEmpty ? "terms-\(filter.rawValue)" : nil }

    var body: some View {
        NavigationStack {
            List {
                Section {
                    Picker("Status", selection: $filter) {
                        ForEach(Filter.allCases) { Text($0.label).tag($0) }
                    }
                    .pickerStyle(.segmented)
                    .listRowBackground(Color.clear)
                    .listRowInsets(EdgeInsets())
                }

                Section {
                    ForEach(terms) { term in
                        Button { editing = term } label: { TermRow(term: term) }
                            .foregroundStyle(.primary)
                            .onAppear { if term.id == terms.last?.id { Task { await loadMore() } } }
                    }
                    .onDelete { offsets in
                        offsets.map { terms[$0] }.forEach(forget)
                    }
                    if loading && !terms.isEmpty {
                        HStack { Spacer(); ProgressView(); Spacer() }
                    }
                } header: {
                    if let total, !terms.isEmpty { Text("\(total) words") }
                }
            }
            .overlay {
                if loaded && terms.isEmpty {
                    ContentUnavailableView {
                        Label(search.isEmpty ? "No words here" : "No results", systemImage: "character.book.closed")
                    } description: {
                        Text(error ?? String(localized: "Words you tap while reading show up here."))
                    }
                } else if !loaded {
                    ProgressView()
                }
            }
            .navigationTitle("Vocabulary")
            .searchable(text: $search, placement: .navigationBarDrawer(displayMode: .always), prompt: Text("Search words or meanings"))
            .safeAreaInset(edge: .bottom) { OfflineBanner().padding(.bottom, 8) }
            .refreshable { await reload() }
            .task(id: query) {
                if !search.isEmpty { try? await Task.sleep(for: .milliseconds(300)) }
                guard !Task.isCancelled else { return }
                await reload()
            }
            .onAppear {
                if loadedRevision != session.vocabularyRevision, loaded { Task { await reload() } }
            }
            .sheet(item: $editing) { term in
                TermEditor(term: term) { saved in
                    if let index = terms.firstIndex(where: { $0.id == saved.id }) { terms[index] = saved }
                }
                .tint(.primary)
            }
            .errorAlert($error)
        }
    }

    private func reload() async {
        loadedRevision = session.vocabularyRevision
        if !loaded, let cacheKey, let cached: TermsPage = session.cache.load(cacheKey) {
            show(cached, replacing: true)
        }
        await fetch(page: 1)
    }

    private func loadMore() async {
        guard !loading, page < lastPage else { return }
        await fetch(page: page + 1)
    }

    private func fetch(page number: Int) async {
        loading = true
        defer { loading = false; loaded = true }
        do {
            let result: TermsPage = try await session.fetch(
                .get("terms", query: [
                    "status": filter == .all ? nil : filter.rawValue,
                    "search": search.isEmpty ? nil : search,
                    "page": String(number),
                ]),
                cacheKey: number == 1 ? cacheKey : nil
            )
            show(result, replacing: number == 1)
        } catch {
            if terms.isEmpty { self.error = error.localizedDescription }
        }
    }

    private func show(_ result: TermsPage, replacing: Bool) {
        if replacing {
            terms = result.data
        } else {
            let known = Set(terms.map(\.id))
            terms += result.data.filter { !known.contains($0.id) }
        }
        page = result.currentPage
        lastPage = result.lastPage
        total = result.total
    }

    private func forget(_ term: Term) {
        terms.removeAll { $0.id == term.id }
        total = total.map { max(0, $0 - 1) }
        Task {
            await session.write(.delete("terms/\(term.id)"))
            session.vocabularyRevision += 1
            loadedRevision = session.vocabularyRevision
        }
    }
}

private struct TermRow: View {
    let term: Term

    var body: some View {
        HStack(alignment: .firstTextBaseline) {
            VStack(alignment: .leading, spacing: 3) {
                Text(term.text)
                    .font(.system(.body, design: .serif).weight(.semibold))
                if let meaning = term.meaning ?? term.lemma?.meaning, !meaning.isEmpty {
                    Text(meaning)
                        .font(.subheadline)
                        .foregroundStyle(.secondary)
                        .lineLimit(2)
                }
            }
            Spacer()
            VStack(alignment: .trailing, spacing: 4) {
                StatusBadge(status: .saved(term.status))
                if term.status == .learning, let due = term.dueAt {
                    Group {
                        if due <= .now { Text("Due now") } else { Text(due, format: .relative(presentation: .named)) }
                    }
                        .font(.caption2)
                        .foregroundStyle(.tertiary)
                }
            }
        }
        .contentShape(Rectangle())
    }
}

/// Edits a word's meaning and status from the vocabulary list.
struct TermEditor: View {
    let term: Term
    var onSave: (Term) -> Void

    @Environment(Session.self) private var session
    @Environment(\.dismiss) private var dismiss
    @State private var meaning = ""
    @State private var status: TermStatus = .learning

    var body: some View {
        NavigationStack {
            Form {
                Section {
                    Text(term.text)
                        .font(.system(.title, design: .serif).bold())
                    if let lemma = term.lemma {
                        Text("A form of \(lemma.text)")
                            .foregroundStyle(.secondary)
                    }
                }
                Section("Meaning") {
                    TextField("Your own translation or note", text: $meaning, axis: .vertical)
                        .lineLimit(2...6)
                }
                Section("Status") {
                    Picker("Status", selection: $status) {
                        ForEach(TermStatus.allCases, id: \.self) { status in
                            Label(status.label, systemImage: status.symbol).tag(status)
                        }
                    }
                    .pickerStyle(.inline)
                    .labelsHidden()
                }
                if let context = term.context, !context.isEmpty {
                    Section("Example") {
                        Text(context)
                            .font(.system(.body, design: .serif))
                            .foregroundStyle(.secondary)
                    }
                }
                if let due = term.dueAt, term.status == .learning {
                    Section {
                        LabeledContent("Next review") {
                            Text(due, format: .dateTime.day().month().hour().minute())
                        }
                    }
                }
            }
            .navigationTitle("Edit word")
            .navigationBarTitleDisplayMode(.inline)
            .toolbar {
                ToolbarItem(placement: .cancellationAction) { Button("Cancel") { dismiss() } }
                ToolbarItem(placement: .confirmationAction) { Button("Save", action: save).bold() }
            }
            .onAppear {
                meaning = term.meaning ?? ""
                status = term.status
            }
        }
        .presentationDetents([.medium, .large])
    }

    private func save() {
        struct Body: Encodable {
            let language, text: String
            let status: TermStatus
            let meaning: String
        }
        let trimmed = meaning.trimmingCharacters(in: .whitespacesAndNewlines)
        var updated = term
        updated.meaning = trimmed.isEmpty ? nil : trimmed
        updated.status = status
        onSave(updated)
        Haptics.success()
        dismiss()
        Task {
            await session.write(.send("POST", "terms", Body(language: term.language, text: term.text, status: status, meaning: trimmed)))
            session.vocabularyRevision += 1
        }
    }
}
