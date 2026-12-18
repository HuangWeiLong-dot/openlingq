import SwiftUI

/// The streak, today's XP against the daily goal, and the last seven days.
struct StudyStatsCard: View {
    let stats: StudyStats

    var body: some View {
        VStack(alignment: .leading, spacing: 14) {
            HStack(alignment: .firstTextBaseline) {
                Label {
                    VStack(alignment: .leading, spacing: 2) {
                        streakTitle
                            .font(.headline)
                        Group {
                            if stats.studiedToday || stats.streak == 0 {
                                Text("Longest: \(stats.longest) days")
                            } else {
                                Text("Study today to keep your streak going.")
                            }
                        }
                        .font(.footnote)
                        .foregroundStyle(.secondary)
                    }
                } icon: {
                    Image(systemName: "flame.fill")
                        .foregroundStyle(stats.streak > 0 ? Color.orange : Color.secondary)
                }
                Spacer(minLength: 8)
            }
            .accessibilityElement(children: .combine)
            .accessibilityIdentifier("streak")

            VStack(alignment: .leading, spacing: 6) {
                HStack {
                    Label {
                        stats.goalMet ? Text("Daily goal reached") : Text("Today")
                    } icon: {
                        Image(systemName: stats.goalMet ? "checkmark.circle.fill" : "target")
                    }
                    .font(.subheadline.weight(.medium))
                    Spacer()
                    Text("\(stats.todayXp) of \(stats.dailyGoal) XP today")
                        .font(.subheadline)
                        .monospacedDigit()
                        .foregroundStyle(.secondary)
                }
                ProgressView(value: stats.goalProgress)
                    .tint(.orange)
                    .accessibilityHidden(true)
            }
            .accessibilityElement(children: .combine)
            .accessibilityIdentifier("daily-goal-progress")

            WeekStrip(week: stats.week)

            HStack {
                Label {
                    freezesText
                } icon: {
                    Image(systemName: "snowflake")
                }
                .accessibilityHint(Text("A freeze keeps your streak through a day you miss. Each week of streak earns one, up to two."))
                Spacer()
                Text("\(stats.totalXp) XP in all")
                    .monospacedDigit()
            }
            .font(.footnote)
            .foregroundStyle(.secondary)
        }
        .padding(16)
        .frame(maxWidth: .infinity, alignment: .leading)
        .background(Color(.secondarySystemGroupedBackground), in: RoundedRectangle(cornerRadius: 14, style: .continuous))
    }

    private var streakTitle: Text {
        stats.streak == 0 ? Text("No streak yet") : Text("\(stats.streak)-day streak")
    }

    private var freezesText: Text {
        stats.freezes == 0 ? Text("No streak freeze") : Text("\(stats.freezes) streak freezes")
    }
}

/// Seven days, oldest first: a check for the goal reached, a snowflake for a
/// day kept by a freeze, the XP otherwise. Each day is read out in full.
struct WeekStrip: View {
    let week: [StudyStats.Day]

    var body: some View {
        HStack(spacing: 6) {
            ForEach(week, id: \.day) { day in
                VStack(spacing: 4) {
                    Text(day.date ?? .now, format: .dateTime.weekday(.narrow))
                        .font(.caption2)
                        .foregroundStyle(.secondary)
                    ZStack {
                        Circle()
                            .fill(fill(day))
                        Circle()
                            .strokeBorder(stroke(day), style: StrokeStyle(lineWidth: 1.5, dash: !day.goalMet && day.xp > 0 && !day.frozen ? [3, 2] : []))
                        if day.frozen {
                            Image(systemName: "snowflake")
                                .font(.caption2.weight(.bold))
                                .foregroundStyle(Color.newSwatch)
                        } else if day.goalMet {
                            Image(systemName: "checkmark")
                                .font(.caption2.weight(.bold))
                                .foregroundStyle(.orange)
                        } else if day.xp > 0 {
                            Text("\(day.xp)")
                                .font(.system(size: 10, weight: .medium))
                                .monospacedDigit()
                                .minimumScaleFactor(0.6)
                        }
                    }
                    .frame(width: 30, height: 30)
                }
                .frame(maxWidth: .infinity)
                .accessibilityElement(children: .ignore)
                .accessibilityLabel(label(day))
            }
        }
        .accessibilityElement(children: .contain)
        .accessibilityLabel(Text("The last seven days"))
    }

    private func fill(_ day: StudyStats.Day) -> Color {
        if day.frozen { return Color.newSwatch.opacity(0.15) }
        if day.goalMet { return Color.orange.opacity(0.15) }
        return .clear
    }

    private func stroke(_ day: StudyStats.Day) -> Color {
        if day.frozen { return .newSwatch }
        if day.goalMet { return .orange }
        if day.xp > 0 { return Color.orange.opacity(0.6) }
        return Color(.separator)
    }

    private func label(_ day: StudyStats.Day) -> Text {
        let name = (day.date ?? .now).formatted(.dateTime.weekday(.wide))
        if day.frozen { return Text("\(name): kept by a streak freeze") }
        if day.goalMet { return Text("\(name): \(day.xp) XP, goal reached") }
        return Text("\(name): \(day.xp) XP")
    }
}

/// Chooses the daily goal; saved on the server, or queued offline.
struct DailyGoalPicker: View {
    @Environment(Session.self) private var session
    let goal: Int
    var goals: [Int] = StudyStats.defaultGoals
    let onChange: (StudyStats?) -> Void

    @State private var selection: Int?

    var body: some View {
        Picker(selection: Binding(get: { selection ?? goal }, set: choose)) {
            ForEach(goals, id: \.self) { xp in
                Text("\(xp) XP a day").tag(xp)
            }
        } label: {
            VStack(alignment: .leading, spacing: 2) {
                Text("Daily goal")
                Text("Guided lessons, flashcard reviews and finished readings all count.")
                    .font(.footnote)
                    .foregroundStyle(.secondary)
            }
        }
        .accessibilityIdentifier("daily-goal")
        .onChange(of: goal) { selection = nil }
    }

    private func choose(_ xp: Int) {
        guard xp != (selection ?? goal) else { return }
        selection = xp
        Haptics.selection()
        Task {
            let stats = await session.setDailyGoal(xp)
            onChange(stats)
        }
    }
}
