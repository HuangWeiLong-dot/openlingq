package main

import "github.com/bwmarrin/discordgo"

var commands = []*discordgo.ApplicationCommand{
	{Name: "ping", Description: "Check that Captain Haddock is awake"},
	{Name: "links", Description: "Link to the OpenLingQ source code"},
}

var handlers = map[string]func(*discordgo.Session, *discordgo.InteractionCreate){
	"ping": func(s *discordgo.Session, i *discordgo.InteractionCreate) {
		reply(s, i, "Blistering barnacles, I'm here!")
	},
	"links": func(s *discordgo.Session, i *discordgo.InteractionCreate) {
		reply(s, i, "Code: <https://github.com/alexisbcz/openlingq>")
	},
}

func reply(s *discordgo.Session, i *discordgo.InteractionCreate, content string) {
	s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{Content: content},
	})
}
