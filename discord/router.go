package discord

import (
	"fmt"
	"log"
	"maps"
	"strings"

	"github.com/bwmarrin/discordgo"

	"github.com/janimationd/JacuzziBot/discord/discordutil"
)

// Sends each interaction to the code that handles it.
type router struct {
	// Indexed by command name
	commands map[string]*discordutil.SlashCommand
	// Indexed by custom ID, without any arguments
	buttons map[string]discordutil.InteractionHandler
	modals  map[string]discordutil.InteractionHandler
	// Buttons on direct messages, where there's no server or member. Indexed like buttons.
	directMessageButtons map[string]discordutil.InteractionHandler
}

func newRouter(
	commands []*discordutil.SlashCommand,
	buttons map[string]discordutil.InteractionHandler,
	modals map[string]discordutil.InteractionHandler,
	directMessageButtons map[string]discordutil.InteractionHandler,
) *router {
	result := &router{
		commands:             map[string]*discordutil.SlashCommand{},
		buttons:              maps.Clone(buttons),
		modals:               modals,
		directMessageButtons: directMessageButtons,
	}
	for _, command := range commands {
		if result.commands[command.Command.Name] != nil {
			panic(fmt.Errorf("Multiple commands are named %s", command.Command.Name))
		}
		result.commands[command.Command.Name] = command
		for customId, handler := range command.Buttons {
			if result.buttons[customId] != nil {
				panic(fmt.Errorf("Multiple buttons have the custom ID %s", customId))
			}
			result.buttons[customId] = handler
		}
	}
	return result
}

// Find what the interaction is for, and the code that handles it (nil if there isn't any).
func (this *router) find(interaction *discordgo.InteractionCreate) (string, discordutil.InteractionHandler) {
	switch interaction.Type {
	case discordgo.InteractionApplicationCommand:
		name := interaction.ApplicationCommandData().Name
		if command := this.commands[name]; command != nil {
			return name, command.Handler
		}
		return name, nil
	case discordgo.InteractionApplicationCommandAutocomplete:
		name := interaction.ApplicationCommandData().Name
		if command := this.commands[name]; command != nil {
			return name, command.Autocomplete
		}
		return name, nil
	case discordgo.InteractionMessageComponent:
		name, _, _ := strings.Cut(interaction.MessageComponentData().CustomID, "|")
		return name, this.buttons[name]
	case discordgo.InteractionModalSubmit:
		name, _, _ := strings.Cut(interaction.ModalSubmitData().CustomID, "|")
		return name, this.modals[name]
	}
	return interaction.Type.String(), nil
}

func (this *router) handle(session *discordgo.Session, interaction *discordgo.InteractionCreate) {
	if interaction.GuildID == "" {
		this.handleDirectMessage(session, interaction)
		return
	}

	name, handler := this.find(interaction)
	if handler == nil {
		log.Printf("Couldn't match incoming interaction to a handler: %s.\n", name)
		return
	}
	log.Printf("Matched incoming interaction to handler: %s.\n", name)
	handler(session, interaction)
}

// Nearly everything that the bot does needs a server, and would crash without one.
func (this *router) handleDirectMessage(session *discordgo.Session, interaction *discordgo.InteractionCreate) {
	if interaction.Type == discordgo.InteractionMessageComponent {
		name, _, _ := strings.Cut(interaction.MessageComponentData().CustomID, "|")
		if handler := this.directMessageButtons[name]; handler != nil {
			log.Printf("Matched incoming direct message interaction to handler: %s.\n", name)
			handler(session, interaction)
			return
		}
	}
	log.Println("Refused an interaction in a direct message.")
	if interaction.Type != discordgo.InteractionApplicationCommandAutocomplete {
		discordutil.ReplyPrivately(session, interaction, "Sorry, that only works in a server.")
	}
}
