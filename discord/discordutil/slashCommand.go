package discordutil

import (
	"github.com/bwmarrin/discordgo"
)

// Handles something that a user did, such as running a command or clicking a button.
type InteractionHandler = func(session *discordgo.Session, interaction *discordgo.InteractionCreate)

type SlashCommand struct {
	// The Command that the user will execute. Can have a bunch of settings, including "Options"
	// which are the Command parameters, e.g. "/test-Command option1 [option2] [option3]".
	Command *discordgo.ApplicationCommand

	// The Handler, which is our code that's executed when the command is executed by a user.
	Handler InteractionHandler

	// Optional. Suggests values while the user is typing the command's options.
	Autocomplete InteractionHandler

	// Optional. Handles clicks on the buttons that this command creates, indexed by custom ID. If a custom ID has
	// arguments (e.g. "Action|10"), then only include the part before the first "|".
	Buttons map[string]InteractionHandler
}
