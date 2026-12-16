package main

import (
	"fmt"
	"log"

	"github.com/bwmarrin/discordgo"
)

// welcome greets each newcomer in the welcome channel, or in the server's
// system channel when none is set, and points them at the useful channels.
func welcome(channelID string) func(*discordgo.Session, *discordgo.GuildMemberAdd) {
	return func(s *discordgo.Session, m *discordgo.GuildMemberAdd) {
		if m.User == nil || m.User.Bot {
			return
		}

		target := channelID
		if target == "" {
			guild, err := s.State.Guild(m.GuildID)
			if err != nil || guild.SystemChannelID == "" {
				log.Printf("welcome %s: no welcome channel", m.User.ID)
				return
			}
			target = guild.SystemChannelID
		}

		if _, err := s.ChannelMessageSendComplex(target, &discordgo.MessageSend{
			Content: welcomeMessage(s, m.GuildID, m.User.ID),
			// Ping the newcomer only, never roles or everyone.
			AllowedMentions: &discordgo.MessageAllowedMentions{Users: []string{m.User.ID}},
		}); err != nil {
			log.Printf("welcome %s: %v", m.User.ID, err)
		}
	}
}

func welcomeMessage(s *discordgo.Session, guildID, userID string) string {
	return fmt.Sprintf(`Ahoy %s, welcome aboard OpenLingQ! ⚓

OpenLingQ is a free, open-source app for learning languages by reading and listening to things you enjoy.
• Try it: <https://openlingq.richelieu.cloud>
• Say hi and tell us what you're learning in %s
• Found a bug or want a feature? Post in %s or %s
• Want to build it with us? %s`,
		"<@"+userID+">",
		channel(s, guildID, "introductions"),
		channel(s, guildID, "bug-reports"),
		channel(s, guildID, "feature-requests"),
		channel(s, guildID, "contributing"),
	)
}

// channel links a channel by name, falling back to plain #name.
func channel(s *discordgo.Session, guildID, name string) string {
	if guild, err := s.State.Guild(guildID); err == nil {
		for _, c := range guild.Channels {
			if c.Name == name {
				return "<#" + c.ID + ">"
			}
		}
	}

	return "#" + name
}
