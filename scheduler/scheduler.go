package scheduler

import (
	"context"
	"log"
	"time"

	"github.com/janimationd/JacuzziBot/db"
	"github.com/janimationd/JacuzziBot/models"
)

// The registered event handlers.
var eventRegistry = map[string]models.EventHandler{}

// Register an event handler.
func RegisterHandler(handlerName string, handler models.EventHandler, overwriteIfPresent bool) {
	if overwriteIfPresent || eventRegistry[handlerName] == nil {
		eventRegistry[handlerName] = handler
	}
}

// This ensures both that the event is in the database already (indexed by event.ID) and that the handler is
// registered (indexed by event.Handler). Caller chooses whether to overwrite if values for those keys already exist.
func RegisterEventAndHandler(
	event *models.ScheduledEvent,
	handler models.EventHandler,
	overwriteIfPresent bool,
) error {
	// Add to the database.
	_, err := db.ScheduleEvent(event, overwriteIfPresent)
	if err != nil {
		return err
	}
	RegisterHandler(event.Handler, handler, overwriteIfPresent)
	return nil
}

const checkInterval = 1 * time.Second

// Setup and run the schedule.
func Run(ctx context.Context) {
	for {
		// Use a single now calculation and pass it down into the events to maintain zero-gap timing.
		now := time.Now()
		select {
		case <-ctx.Done():
			log.Println("Done signal received; shutting down scheduler.")
			return
		default:
			checkEvents(now)
		}
		// This won't be perfectly accurate, but that's fine.
		loopEndTime := time.Now()
		loopDuration := loopEndTime.Sub(now)
		sleepDuration := max(checkInterval-loopDuration, 0)
		time.Sleep(sleepDuration)
	}
}

// Handle every event that's due, one at a time.
//
// Handlers run outside of any database transaction, so they can take as long as they need and use the database freely.
// That means the schedule can change while they're running, which SaveHandledEvent accounts for. If the bot crashes
// before an event is saved, then the event will be handled again after a restart.
func checkEvents(now time.Time) {
	events, err := db.GetAllEvents("")
	if err != nil {
		log.Printf("Couldn't fetch scheduled events: %s\n", err.Error())
		return
	}
	for _, event := range events {
		checkEvent(event, now)
	}
}

func checkEvent(event *models.ScheduledEvent, now time.Time) {
	handler := eventRegistry[event.Handler]
	if handler == nil {
		log.Printf("Event %s had non existent handler %s\n", event.ID, event.Handler)
		return
	}

	if event.IsDue(now) {
		// Handlers of earlier events might have taken a while, so make sure this one wasn't cancelled or rescheduled.
		var err error
		event, err = db.GetEvent(event.ID)
		if err != nil {
			log.Printf("Couldn't fetch event: %s\n", err.Error())
			return
		}
		if event == nil {
			return
		}
	}

	original := *event
	if !event.CheckAndHandle(handler, now) {
		return
	}

	saved, err := db.SaveHandledEvent(&original, event)
	if err != nil {
		log.Printf("Couldn't save event %s after handling it: %s\n", event.ID, err.Error())
	} else if !saved {
		log.Printf("Event %s was cancelled or rescheduled while it was being handled.\n", event.ID)
	} else if event.IsDone() {
		log.Printf("Event %s is done; deleted it\n", event.ID)
	}
}
