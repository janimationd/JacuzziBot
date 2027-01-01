package handlers

import (
	"os"
	"testing"

	"github.com/bwmarrin/discordgo"

	"github.com/janimationd/JacuzziBot/discord/discordtest"
)

// People can reply and react to the bot's direct messages, which don't belong to any server.
func TestDirectMessagesDontAffectPoints(t *testing.T) {
	fake := discordtest.New(t)
	message := &discordgo.Message{ID: "message", ChannelID: "dm", Author: &discordgo.User{ID: discordtest.UserId}}
	reaction := &discordgo.MessageReaction{UserID: discordtest.UserId, MessageID: "message", ChannelID: "dm"}

	MessageCreateHandler(fake.Session, &discordgo.MessageCreate{Message: message})
	MessageDeleteHandler(fake.Session, &discordgo.MessageDelete{Message: message})
	AddReactionHandler(fake.Session, &discordgo.MessageReactionAdd{MessageReaction: reaction})
	RemoveReactionHandler(fake.Session, &discordgo.MessageReactionRemove{MessageReaction: reaction})

	files, err := os.ReadDir("db")
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 0 {
		t.Errorf("A database was created for direct messages: %v", files)
	}
}
