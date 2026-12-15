import SwiftUI

struct LessonRoute: Hashable {
    let id: Int
}

struct CourseRoute: Hashable {
    let course: Course
}

extension View {
    /// Lessons and courses open the same way from every tab.
    func readingDestinations() -> some View {
        navigationDestination(for: LessonRoute.self) { ReaderView(lessonID: $0.id) }
            .navigationDestination(for: CourseRoute.self) { CourseView(course: $0.course) }
    }
}

/// A lesson as a row of the library, the home screen and a course.
struct LessonRow: View {
    let lesson: Lesson

    var body: some View {
        HStack(spacing: 12) {
            ZStack {
                RoundedRectangle(cornerRadius: 8, style: .continuous)
                    .fill(Color.accentColor.opacity(0.12))
                if lesson.status == .processing {
                    ProgressView()
                } else {
                    Image(systemName: lesson.status == .failed ? "exclamationmark.triangle" : lesson.kind.symbol)
                        .foregroundStyle(lesson.status == .failed ? AnyShapeStyle(.red) : AnyShapeStyle(.tint))
                }
            }
            .frame(width: 40, height: 40)

            VStack(alignment: .leading, spacing: 3) {
                Text(lesson.title)
                    .font(.body)
                    .lineLimit(2)
                HStack(spacing: 6) {
                    switch lesson.status {
                    case .processing: Text("Preparing this lesson…")
                    case .failed: Text("This import failed")
                    case .ready: Text(lesson.kind.label)
                    }
                    if lesson.completedAt != nil {
                        Image(systemName: "checkmark.circle.fill")
                            .foregroundStyle(Color.knownSwatch)
                            .accessibilityLabel(Text("Lesson finished"))
                    }
                }
                .font(.footnote)
                .foregroundStyle(.secondary)
            }
        }
        .padding(.vertical, 2)
    }
}
