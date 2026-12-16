// Command discord runs Captain Haddock, the OpenLingQ community bot.
package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/bwmarrin/discordgo"
)

func main() {
	token := mustEnv("DISCORD_TOKEN")
	guildID := mustEnv("DISCORD_GUILD_ID")

	s, err := discordgo.New("Bot " + token)
	if err != nil {
		log.Fatalf("create session: %v", err)
	}
	// Guild members is a privileged intent: turn on "Server Members Intent"
	// under Bot in the Developer Portal, or the gateway refuses to connect.
	s.Identify.Intents = discordgo.IntentsGuilds | discordgo.IntentsGuildMembers

	s.AddHandler(func(s *discordgo.Session, r *discordgo.Ready) {
		log.Printf("signed in as %s#%s", r.User.Username, r.User.Discriminator)
	})
	s.AddHandler(welcome(os.Getenv("DISCORD_WELCOME_CHANNEL_ID")))
	s.AddHandler(func(s *discordgo.Session, i *discordgo.InteractionCreate) {
		if i.Type != discordgo.InteractionApplicationCommand {
			return
		}
		if h, ok := handlers[i.ApplicationCommandData().Name]; ok {
			h(s, i)
		}
	})

	if err := s.Open(); err != nil {
		log.Fatalf("open gateway: %v", err)
	}
	defer s.Close()

	// Registering per guild makes changes show up at once, unlike global commands.
	if _, err := s.ApplicationCommandBulkOverwrite(s.State.User.ID, guildID, commands); err != nil {
		log.Fatalf("register commands: %v", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	<-ctx.Done()
	log.Print("shutting down")
}

func mustEnv(key string) string {
	v := os.Getenv(key)
	if v == "" {
		log.Fatalf("%s is not set", key)
	}
	return v
}
