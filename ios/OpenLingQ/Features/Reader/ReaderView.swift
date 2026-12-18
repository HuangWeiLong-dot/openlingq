import SwiftUI

struct ReaderView: View {
    let lessonID: Int

    @Environment(Session.self) private var session
    @State private var model: ReaderModel?

    var body: some View {
        if let model {
            ReaderScreen(model: model)
        } else {
            Color.clear.onAppear { model = ReaderModel(session: session, lessonID: lessonID) }
        }
    }
}

private struct ReaderScreen: View {
    let model: ReaderModel
    @State private var audio: AudioController?
    @State private var confirmingDelete = false
    @State private var error: String?
    @Environment(\.dismiss) private var dismiss
    @Environment(\.openURL) private var openURL

    private var sheetShown: Binding<Bool> {
        Binding(get: { model.selection != nil }, set: { if !$0 { model.selection = nil } })
    }

    var body: some View {
        content
            .navigationBarTitleDisplayMode(.inline)
            .toolbar(.hidden, for: .tabBar)
            .toolbar { toolbar }
            .task(id: model.lessonID) {
                await model.load()
                setUpAudio()
                #if DEBUG
                if let word = DebugLaunch.word {
                    model.select(word: word)
                    if let status = DebugLaunch.setStatus { await model.save(word, status: status, context: model.selectedContext) }
                }
                #endif
                await model.waitUntilProcessed()
                setUpAudio()
            }
            .onDisappear {
                audio?.pause()
                Speaker.shared.stop()
            }
            .sheet(isPresented: sheetShown) {
                WordSheet(model: model)
                    .presentationDetents([.fraction(0.5), .large])
                    .presentationBackgroundInteraction(.enabled(upThrough: .fraction(0.5)))
                    .presentationContentInteraction(.scrolls)
                    .presentationDragIndicator(.visible)
                    .presentationBackground(Color(.systemBackground))
                    .tint(.primary)
            }
            .confirmationDialog("Delete this lesson? Your words are kept.", isPresented: $confirmingDelete, titleVisibility: .visible) {
                Button("Delete lesson", role: .destructive, action: delete)
            }
            .errorAlert($error)
    }

    @ViewBuilder private var content: some View {
        if let lesson = model.lesson {
            switch lesson.status {
            case .processing:
                ContentUnavailableView {
                    ProgressView().controlSize(.large)
                } description: {
                    VStack(spacing: 6) {
                        Text("Preparing this lesson…").font(.headline).foregroundStyle(.primary)
                        Text("Downloading and splitting it into sentences. This page updates by itself.")
                    }
                }
            case .failed:
                ContentUnavailableView {
                    Label("This import failed", systemImage: "exclamationmark.triangle")
                } description: {
                    Text(lesson.error ?? "")
                }
            case .ready:
                reading(lesson)
            }
        } else if let loadError = model.loadError {
            ContentUnavailableView {
                Label("Couldn't open this lesson", systemImage: "wifi.exclamationmark")
            } description: {
                Text(loadError)
            } actions: {
                Button("Try again") { Task { await model.load() } }
            }
        } else {
            ProgressView()
        }
    }

    private func reading(_ lesson: Lesson) -> some View {
        ScrollViewReader { proxy in
            ScrollView {
                VStack(alignment: .leading, spacing: 24) {
                    header(lesson)
                    LessonTextView(
                        model: model,
                        activeSentence: activeSentence,
                        onPlaySentence: audio == nil ? nil : { index in
                            if let start = model.sentences[index].sentence.startMs { audio?.play(fromMs: start) }
                        }
                    )
                    FinishCard(model: model)
                }
                .padding(.horizontal, 20)
                .padding(.vertical, 16)
                .frame(maxWidth: 720)
                .frame(maxWidth: .infinity)
            }
            .contentMargins(.bottom, model.selection == nil ? 0 : 340, for: .scrollContent)
            .onChange(of: activeSentence) { _, index in
                guard let index, model.selection == nil else { return }
                withAnimation(.easeInOut) { proxy.scrollTo(index, anchor: .center) }
            }
            .onChange(of: model.selection) { _, selection in
                // Keep the tapped word above the sheet.
                guard let selection, model.timed else { return }
                withAnimation { proxy.scrollTo(selection.sentence, anchor: .top) }
            }
        }
        .safeAreaInset(edge: .bottom) {
            VStack(spacing: 8) {
                OfflineBanner()
                if let audio { AudioBar(audio: audio) }
            }
            .padding(.bottom, 8)
        }
        .overlay(alignment: .top) {
            if let known = model.justFinished {
                Label("+\(known) known words", systemImage: "checkmark.seal.fill")
                    .font(.headline)
                    .foregroundStyle(.white)
                    .padding(.horizontal, 18)
                    .padding(.vertical, 10)
                    .background(Color.knownSwatch, in: Capsule())
                    .shadow(radius: 8, y: 4)
                    .padding(.top, 8)
                    .transition(.move(edge: .top).combined(with: .opacity))
                    .task {
                        try? await Task.sleep(for: .seconds(2.5))
                        withAnimation { model.justFinished = nil }
                    }
            }
        }
        .animation(.spring, value: model.justFinished)
    }

    private func header(_ lesson: Lesson) -> some View {
        VStack(alignment: .leading, spacing: 12) {
            if let course = lesson.course {
                Text(course.title)
                    .font(.subheadline.weight(.medium))
                    .foregroundStyle(.secondary)
            }
            Text(lesson.title)
                .font(.system(.title, design: .serif).bold())
                .frame(maxWidth: .infinity, alignment: model.language?.rtl == true ? .trailing : .leading)
            HStack(spacing: 14) {
                Text("\(model.uniqueWords.count) unique words")
                HStack(spacing: 5) {
                    RoundedRectangle(cornerRadius: 3).fill(Color.newSwatch.opacity(0.5)).frame(width: 10, height: 10)
                    Text("\(model.newWords.count) new")
                }
                Spacer(minLength: 0)
                Gauge(value: model.knownShare) {
                    EmptyView()
                } currentValueLabel: {
                    Text(model.knownShare, format: .percent.precision(.fractionLength(0)))
                }
                .gaugeStyle(.accessoryCircularCapacity)
                .tint(Color.knownSwatch)
                .scaleEffect(0.62)
                .frame(width: 40, height: 40)
                .accessibilityLabel(Text("Known"))
            }
            .font(.footnote)
            .foregroundStyle(.secondary)

            if let video = lesson.youtubeId, let url = URL(string: "https://www.youtube.com/watch?v=\(video)") {
                Link(destination: url) {
                    Label("Watch on YouTube", systemImage: "play.rectangle.fill")
                        .frame(maxWidth: .infinity)
                }
                .buttonStyle(.bordered)
                .tint(.red)
            }
        }
    }

    private var activeSentence: Int? {
        guard let audio else { return nil }
        let now = audio.currentMs
        return model.sentences.first { item in
            guard let start = item.sentence.startMs, let end = item.sentence.endMs else { return false }
            return now >= start && now < end
        }?.index
    }

    @ToolbarContentBuilder private var toolbar: some ToolbarContent {
        if let lesson = model.lesson {
            ToolbarItem(placement: .primaryAction) {
                Menu {
                    if let source = lesson.sourceUrl.flatMap(URL.init(string:)) {
                        Button("Open the original", systemImage: "safari") { openURL(source) }
                    }
                    Button("Delete lesson", systemImage: "trash", role: .destructive) { confirmingDelete = true }
                } label: {
                    Label("More", systemImage: "ellipsis.circle")
                }
            }
        }
    }

    private func setUpAudio() {
        guard audio == nil, model.reader?.hasAudio == true, model.lesson?.status == .ready else { return }
        audio = AudioController(url: model.session.client.audioURL(lesson: model.lessonID), token: model.session.client.token)
    }

    private func delete() {
        Task {
            do {
                try await model.session.perform(.delete("lessons/\(model.lessonID)"))
                model.session.cache.remove("reader-\(model.lessonID)")
                dismiss()
            } catch {
                self.error = error.localizedDescription
            }
        }
    }
}

private struct FinishCard: View {
    let model: ReaderModel

    var body: some View {
        VStack(alignment: .leading, spacing: 12) {
            Text(model.completed ? "Lesson finished" : "Finished reading?")
                .font(.headline)
            Group {
                if model.newWords.isEmpty {
                    Text("No new words left on this page.")
                } else {
                    Text("The \(model.newWords.count) words you didn't tap will be marked as known.")
                }
            }
            .font(.subheadline)
            .foregroundStyle(.secondary)

            Button {
                Task {
                    await model.finish()
                    if let next = model.reader?.next {
                        try? await Task.sleep(for: .seconds(1.2))
                        await model.open(next.id)
                    }
                }
            } label: {
                Label(model.reader?.next == nil ? "Finish lesson" : "Finish and go to the next", systemImage: "checkmark.circle")
                    .frame(maxWidth: .infinity)
                    .padding(.vertical, 4)
            }
            .brandProminent()
            .accessibilityIdentifier("finish-lesson")

            if model.reader?.previous != nil || model.reader?.next != nil {
                HStack {
                    if let previous = model.reader?.previous {
                        Button {
                            Task { await model.open(previous.id) }
                        } label: {
                            Label(previous.title, systemImage: "chevron.backward").lineLimit(1)
                        }
                    }
                    Spacer()
                    if let next = model.reader?.next {
                        Button {
                            Task { await model.open(next.id) }
                        } label: {
                            HStack(spacing: 4) {
                                Text(next.title).lineLimit(1)
                                Image(systemName: "chevron.forward")
                            }
                        }
                    }
                }
                .font(.subheadline)
            }
        }
        .padding(18)
        .background(Color(.secondarySystemBackground), in: RoundedRectangle(cornerRadius: 16, style: .continuous))
    }
}

private struct AudioBar: View {
    let audio: AudioController

    var body: some View {
        HStack(spacing: 18) {
            Button { audio.skip(seconds: -5) } label: { Image(systemName: "gobackward.5") }
                .accessibilityLabel(Text("Back 5 seconds"))
            Button(action: audio.toggle) {
                Image(systemName: audio.isPlaying ? "pause.fill" : "play.fill")
                    .font(.title2)
                    .frame(width: 48, height: 48)
                    .background(Color.brand, in: Circle())
                    .foregroundStyle(Color.onBrand)
                    .contentTransition(.symbolEffect(.replace))
            }
            .accessibilityLabel(audio.isPlaying ? Text("Pause") : Text("Play"))
            Button { audio.skip(seconds: 5) } label: { Image(systemName: "goforward.5") }
                .accessibilityLabel(Text("Forward 5 seconds"))
            Button(action: audio.cycleRate) {
                Text("\(audio.rate, format: .number.precision(.fractionLength(0...2)))×")
                    .font(.footnote.monospacedDigit().weight(.semibold))
                    .frame(width: 46)
            }
            .accessibilityLabel(Text("Playback speed"))
        }
        .font(.title3)
        .buttonStyle(.plain)
        .padding(.horizontal, 18)
        .padding(.vertical, 6)
        .background(.regularMaterial, in: Capsule())
        .shadow(color: .black.opacity(0.12), radius: 10, y: 4)
    }
}
