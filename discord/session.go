package discord

import (
	"log"

	"github.com/bwmarrin/discordgo"

	"github.com/janimationd/JacuzziBot/discord/discordutil"
	"github.com/janimationd/JacuzziBot/discord/handlers"
	"github.com/janimationd/JacuzziBot/discord/session"
	"github.com/janimationd/JacuzziBot/discord/slashCommands"
	"github.com/janimationd/JacuzziBot/discord/slashCommands/tama"
)

var commands = []*discordutil.SlashCommand{
	&slashCommands.Help,
	&slashCommands.Points,
	&slashCommands.Give,
	&slashCommands.SetTimezone,
	&slashCommands.Gamble,
	&slashCommands.Award,
	&slashCommands.CreatePrediction,
	&slashCommands.Roll,
	&slashCommands.UpgradeFlair,
	&slashCommands.DowngradeFlair,
	&slashCommands.EnableEventReminders,
	&slashCommands.DisableEventReminders,

	// Tama minigame commands
	&tama.TamaHelp,
	&tama.RegisterTamaChannel,
	&tama.BuyTamaEgg,
	&tama.SellTama,
	//&tama.ClaimTamaEgg,
	&tama.TransferTama,
	&tama.NameTama,
	&tama.CheckTama,
	&tama.CareTama,
	&tama.FeedTama,
	&tama.ScheduleTamaPlaytime,
	&tama.ListTamaPlaytimes,
	&tama.CancelTamaPlaytime,
	&tama.BackupTamas,
	&tama.RestoreTamas,
	&tama.WipeTamas,
}

var registeredCommands []*discordutil.SlashCommand

func registerSlashCommands() {
	router := newRouter(commands, handlers.PredictionButtons, handlers.PredictionModals, handlers.DirectMessageButtons)

	// Build the list of command definitions to sync
	var commandDefs []*discordgo.ApplicationCommand
	onlyInServers := []discordgo.InteractionContextType{discordgo.InteractionContextGuild}
	for _, slashCommand := range commands {
		slashCommand.Command.Contexts = &onlyInServers
		commandDefs = append(commandDefs, slashCommand.Command)
	}

	// Single API call to sync all commands at once
	updatedCmds, err := session.Handle.ApplicationCommandBulkOverwrite(
		session.Handle.State.User.ID,
		session.Handle.State.Application.GuildID,
		commandDefs,
	)

	if err != nil {
		log.Println("Failed to bulk overwrite slash commands:", err)
	} else {
		// Update the commands with the IDs Discord assigned
		for _, cmd := range updatedCmds {
			if sc := router.commands[cmd.Name]; sc != nil {
				sc.Command = cmd
				registeredCommands = append(registeredCommands, sc)
			}
		}
		log.Printf("Synced %d commands.\n", len(updatedCmds))
	}

	session.Handle.AddHandler(router.handle)
	log.Println("Registered command handler.")
}

func deregisterSlashCommands() {
	for _, slashCommand := range registeredCommands {
		if slashCommand != nil {
			err := session.Handle.ApplicationCommandDelete(session.Handle.State.User.ID, "", slashCommand.Command.ID)
			if err != nil {
				log.Printf("Couldn't deregister command with name \"%s\" (%s): %s\n",
					slashCommand.Command.Name, slashCommand.Command.ID, err.Error())
				continue
			}
			log.Printf("Deregistered command with name \"%s\" (%s).\n",
				slashCommand.Command.Name, slashCommand.Command.ID)
		}
	}

	// If you need to cleanup any leftover command registrations, do so here.
	// You can copy the command ID from a previous run in the server's settings under "Integrations",
	// then right click on the slash command and copy its ID.
	//session.ApplicationCommandDelete(session.State.User.ID, "", "1455810415937458304")
}

// Setup the Discord API listener and callbacks for handling various incoming events.
func Open() error {
	// Load bot config/auth details
	// SENSITIVE!!!
	auth, err := LoadAuth()
	if err != nil {
		log.Println("Error loading auth:", err)
		return err
	}

	// Create Discord session
	session.Handle, err = discordgo.New("Bot " + auth.Token)
	if err != nil {
		log.Println("Error creating Discord session,", err)
		return err
	}

	// Configure session to allow caching of message details.
	// We only do this to allow us to deduct points from users who delete their messages, otherwise
	// we can't know the author of a deleted message.
	session.Handle.State.MaxMessageCount = 200
	session.Handle.Identify.Intents =
		session.Handle.Identify.Intents | discordgo.IntentsGuildMessages | discordgo.IntentsMessageContent

	// Register handlers
	session.Handle.AddHandler(handlers.MessageCreateHandler)
	session.Handle.AddHandler(handlers.MessageDeleteHandler)
	session.Handle.AddHandler(handlers.AddReactionHandler)
	session.Handle.AddHandler(handlers.RemoveReactionHandler)
	session.Handle.AddHandler(handlers.VoiceCallHandler)

	// Open connection
	err = session.Handle.Open()
	if err != nil {
		log.Println("Error opening connection,", err)
		return err
	}
	err = session.Handle.UpdateCustomStatus("♨️ The water's fine")
	if err != nil {
		log.Printf("Error updating bot's status: %s\n", err.Error())
	}

	registerSlashCommands()

	log.Println("Discord session opened and waiting for events.")
	return nil
}

func Close() {
	// We don't deregister on shutdown anymore, but keeping this code here in case we ever need to.
	//deregisterSlashCommands()

	// Cleanly close Discord session
	err := session.Handle.Close()
	if err != nil {
		log.Println("Failed to close Discord session:", err)
		return
	}

	log.Println("Discord session closed.")
}
