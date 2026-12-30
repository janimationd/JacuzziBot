package workflows

import (
	"fmt"

	"github.com/janimationd/JacuzziBot/db"
	"github.com/janimationd/JacuzziBot/utils"
)

// Describe who was refunded for a prediction that was cancelled or expired. refunds is indexed by user ID.
func DescribePredictionRefunds(refunds map[string]db.PredictionPayout) string {
	if len(refunds) == 0 {
		return "\n## Nobody bet, so no refunds required"
	}
	message := "\n## Refunds"
	for bettorId, refund := range refunds {
		message += fmt.Sprintf("\n- <@%s>: refunded their %s point%s, *now at %s*",
			bettorId, utils.FormatUIFloat(refund.Amount), utils.Plural(refund.Amount),
			utils.FormatUIFloat(refund.User.Points))
	}
	return message
}
