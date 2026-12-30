package db

import (
	"fmt"
	"log"
	"math/rand/v2"
	"time"

	"github.com/janimationd/JacuzziBot/models"
	"github.com/janimationd/JacuzziBot/utils"
	bolt "go.etcd.io/bbolt"
)

// Choose a random interaction with a very specific probabilty distribution. The second return value will be true if
// instigator is a Bully, and that fact caused it to pick on the target.
func chooseRandomInteraction(instigator *models.Tama, target *models.Tama) (models.TamaInteraction, bool) {
	weights := make([]int, models.TamaInteractionMax)
	playBaseWeight := 4
	giftBaseWeight := 2
	pickOnBaseWeight := 2
	weights[models.Play] = playBaseWeight
	weights[models.Gift] = giftBaseWeight
	weights[models.PickOn] = pickOnBaseWeight

	// Bullies have increased chance to pick on other pets.
	isABully := instigator.NegativeTraits.Contains(models.Bully)
	if isABully {
		weights[models.PickOn] += 1
	}

	// When a pet is courting another, it has twice the chance to give gifts.
	if instigator.IsCourting(target) {
		weights[models.Gift] *= 2
	}

	totalWeight := 0
	for i := range models.TamaInteractionMax {
		totalWeight += weights[i]
	}

	roll := rand.IntN(totalWeight)
	for i := range models.TamaInteractionMax {
		if roll < weights[i] {
			// If this is a PickOn from a Bully which wouldn't have happened otherwise.
			if i == models.PickOn && isABully && roll == pickOnBaseWeight {
				return i, true
			}
			return i, false
		}
		roll -= weights[i]
	}

	panic(fmt.Sprintf("Shouldn't have gotten here! Remaining roll: %d", roll))
}

func chooseRandomGiftOutcome() models.GiftOutcome {
	weights := make([]int, models.GiftOutcomeMax)
	weights[models.Likes] = 3
	weights[models.Indifferent] = 2
	weights[models.Hates] = 1

	totalWeight := 0
	for i := range models.GiftOutcomeMax {
		totalWeight += weights[i]
	}

	roll := rand.IntN(totalWeight)
	for i := range models.GiftOutcomeMax {
		if roll < weights[i] {
			return i
		}
		roll -= weights[i]
	}

	panic(fmt.Sprintf("Shouldn't have gotten here! Remaining roll: %d", roll))
}

func documentDirectionalInteractionResult(
	this *models.Tama,
	other *models.Tama,
	desiredChange models.RelationshipScore,
	result models.RelationshipScoreModificationResult,
	indent string,
) string {
	var summary string

	// Document primary and secondary effects
	if desiredChange != 0 {
		if desiredChange+result.FriendlyBonus == result.FinalDelta {
			summary += fmt.Sprintf("\n%s  - %s :arrow_right: %s attitude **%s%d**",
				indent, this.GetNameAndId(), other.GetNameAndId(),
				utils.SignString(result.FinalDelta), result.FinalDelta)
		} else if result.FinalDelta == 0 {
			if result.LoveEvent == models.LovePreventedDecrease {
				summary += fmt.Sprintf(
					"\n%s  - Since they're in love, %s avoided losing %d attitude towards %s :people_hugging: (66%% chance).",
					indent, this.GetNameAndId(), desiredChange, other.GetNameAndId())
			} else if result.AnnoyingBlockedIncrease {
				summary += fmt.Sprintf(
					"\n%s  - %s's Annoying trait blocked attitude increase (33%% chance).",
					indent, other.GetNameAndId())
			} else {
				var verb string
				var limit models.RelationshipScore
				if desiredChange > 0 {
					verb = "improve"
					limit = models.TamaRelationshipScoreLimit
				} else {
					verb = "worsen"
					limit = -models.TamaRelationshipScoreLimit
				}
				summary += fmt.Sprintf("\n%s  - %s :arrow_right: %s cannot %s any more (already at %s%d).",
					indent, this.GetNameAndId(), other.GetNameAndId(), verb, utils.SignString(limit), limit)
			}
		} else {
			var limit models.RelationshipScore
			if desiredChange > 0 {
				limit = models.TamaRelationshipScoreLimit
			} else {
				limit = -models.TamaRelationshipScoreLimit
			}
			summary += fmt.Sprintf("\n%s  - %s :arrow_right: %s attitude **%s%d** (capped at %s%d)",
				indent, this.GetNameAndId(), other.GetNameAndId(),
				utils.SignString(result.FinalDelta), result.FinalDelta,
				utils.SignString(limit), limit)
		}
	}
	if result.FriendlyBonus != 0 {
		summary += fmt.Sprintf(" Included %s%d bonus because of %s's' Friendly trait (33%% chance).",
			utils.SignString(result.FriendlyBonus), result.FriendlyBonus,
			other.GetNameAndId())
	}
	if result.MoodDelta != 0 {
		summary += fmt.Sprintf("\n%s    - Also %s%d to %s's mood (33%% chance).",
			indent, utils.SignString(result.MoodDelta), result.MoodDelta, this.GetNameAndId())
		if result.JustDied {
			summary += fmt.Sprintf("\n%s      - **Because of this %s has become so sad it died!** :skull:",
				indent, this.GetNameAndId())
		}
	}
	if result.LoveEvent == models.FellInLove {
		summary += fmt.Sprintf("\n%s    - Because of this, %s and %s fell in love! :heart:",
			indent, this.GetNameAndId(), other.GetNameAndId())
	}
	if result.LoveEvent == models.FellOutOfLove {
		summary += fmt.Sprintf("\n%s    - Because of this, %s and %s fell out of love! :broken_heart:",
			indent, this.GetNameAndId(), other.GetNameAndId())
	}

	return summary
}

type TamaInteractionResult struct {
	// The summary string of what happened (for displaying to the players).
	Summary string
	// Any Tamas that died as a result of this interaction.
	NewlyDeadTamas []*models.Tama
}

// One Tama interacts with another, randomly choosing an interaction type. Returns a string describing the interaction.
func TamaInteract(
	serverId string,
	instigatorId models.JacuzziId,
	targetId models.JacuzziId,
	indent string,
) (TamaInteractionResult, error) {
	result := TamaInteractionResult{
		Summary:        fmt.Sprintf("%s- ", indent),
		NewlyDeadTamas: make([]*models.Tama, 0),
	}

	err := updateServer(serverId, func(tx *bolt.Tx) error {
		// Fetch current state of both Tamas
		instigator, err := tamaTable.getById(tx, instigatorId)
		if err != nil {
			return err
		}
		target, err := tamaTable.getById(tx, targetId)
		if err != nil {
			return err
		}

		// Choose a random interaction
		interaction, bullyTraitCausedPickOn := chooseRandomInteraction(instigator, target)

		desiredInstigatorRelationshipChange := models.RelationshipScore(0)
		var instigatorResult models.RelationshipScoreModificationResult
		desiredTargetRelationshipChange := models.RelationshipScore(0)
		var targetResult models.RelationshipScoreModificationResult

		// Execute the interaction
		switch interaction {
		case models.Play:
			// A -> B += 1, B -> A += 1
			desiredInstigatorRelationshipChange = 1
			instigatorResult = instigator.ModifyRelationshipScoreWith(
				target, desiredInstigatorRelationshipChange, interaction)
			desiredTargetRelationshipChange = 1
			targetResult = target.ModifyRelationshipScoreWith(
				instigator, desiredTargetRelationshipChange, interaction)
			result.Summary += fmt.Sprintf("**%s played with %s**!",
				instigator.GetNameAndId(), target.GetNameAndId())
		case models.Gift:
			result.Summary += fmt.Sprintf("**%s gave %s a gift, and %s** ",
				instigator.GetNameAndId(), target.GetNameAndId(), target.GetNameAndId())
			// Choose the outcome of the gift giving
			giftOutcome := chooseRandomGiftOutcome()
			switch giftOutcome {
			case models.Likes:
				// B -> A += 2
				desiredTargetRelationshipChange = 2
				targetResult = target.ModifyRelationshipScoreWith(
					instigator, desiredTargetRelationshipChange, interaction)
				result.Summary += "liked it!"
			case models.Indifferent:
				// A -> B -= 1
				desiredInstigatorRelationshipChange = -1
				instigatorResult = instigator.ModifyRelationshipScoreWith(
					target, desiredInstigatorRelationshipChange, interaction)
				result.Summary += "didn't care for it!"
			case models.Hates:
				// A -> B -= 2, B -> A -= 1
				desiredInstigatorRelationshipChange = -2
				instigatorResult = instigator.ModifyRelationshipScoreWith(
					target, desiredInstigatorRelationshipChange, interaction)
				desiredTargetRelationshipChange = -1
				targetResult = target.ModifyRelationshipScoreWith(
					instigator, desiredTargetRelationshipChange, interaction)
				result.Summary += "hated it!"
			default:
				panic(fmt.Sprintf("Unknown GiftOutcome %d!", giftOutcome))
			}
		case models.PickOn:
			// B -> A -= 2
			desiredTargetRelationshipChange = -2
			targetResult = target.ModifyRelationshipScoreWith(
				instigator, desiredTargetRelationshipChange, interaction)
			result.Summary += fmt.Sprintf("**%s picked on %s**!",
				instigator.GetNameAndId(), target.GetNameAndId())
		default:
			panic(fmt.Sprintf("Unknown TamaInteraction %d!", interaction))
		}

		// Document any special reasons for the interaction
		if bullyTraitCausedPickOn {
			result.Summary += fmt.Sprintf(
				"\n%s  - This only happened because of %s's Bully trait.",
				indent, instigator.GetNameAndId())
		}

		// Return info about any deaths for handling
		if instigatorResult.JustDied {
			result.NewlyDeadTamas = append(result.NewlyDeadTamas, instigator)
		}
		if targetResult.JustDied {
			result.NewlyDeadTamas = append(result.NewlyDeadTamas, target)
		}

		result.Summary += documentDirectionalInteractionResult(
			instigator, target, desiredInstigatorRelationshipChange, instigatorResult, indent)
		result.Summary += documentDirectionalInteractionResult(
			target, instigator, desiredTargetRelationshipChange, targetResult, indent)

		// Write any changes back to DB
		err = tamaTable.put(tx, models.BytesFromJacuzziId(instigatorId), instigator)
		if err != nil {
			return err
		}
		return tamaTable.put(tx, models.BytesFromJacuzziId(targetId), target)
	})

	if err != nil {
		return TamaInteractionResult{}, err
	}
	return result, nil
}

type TamaDeathReactionResult struct {
	// The final state of the Tama after it reacts to the death.
	Tama *models.Tama
	// The amount by which the Tama's mood changed.
	FinalMoodDelta models.Mood
	// Whether this was in love with the dead Tama.
	WasInLove bool
}

func TamaReactToDeath(
	serverId string,
	tamaId models.JacuzziId,
	deadTamaId models.JacuzziId,
) (TamaDeathReactionResult, error) {
	log.Printf("Tama #%d is reacting to Tama #%d's death.\n", tamaId, deadTamaId)

	result := TamaDeathReactionResult{}
	var err error
	result.Tama, err = tamaTable.modifyById(serverId, tamaId, func(tama *models.Tama) error {
		// Modify the Tama's mood based on its attitude towards the dead Tama.
		relationshipScore := tama.Relationships[deadTamaId]
		moodDelta := models.Mood(relationshipScore * -2)

		if tama.LoveTarget == deadTamaId {
			// Clear out its love target if it was this dead Tama
			tama.LoveTarget = models.NoId
			// It also takes even more mood damage
			moodDelta -= models.Mood(relationshipScore)
			result.WasInLove = true
		}

		// Don't allow outright death due to this, cap at one above death.
		moodDiffToDeath := -models.TamaMoodLimit - tama.Mood
		moodDelta = max(moodDelta, moodDiffToDeath+1)
		result.FinalMoodDelta = tama.ModifyMood(moodDelta).FinalDelta

		// Remove the dead Tama's entry in this Tama's relationships map
		delete(tama.Relationships, deadTamaId)
		return nil
	})
	return result, err
}

type TamaHungerReactionResult struct {
	// The final state of the Tama after it reacts to its hunger.
	Tama *models.Tama
	// The amount by which the Tama's mood changed.
	FinalMoodDelta models.Mood
	// Whether the Tama died as a result of this reaction.
	JustDied bool
	// A summary string to append to the final result message.
	Summary string
}

// We assume this is being called shortly after the calendar day threshold for the Tama's owner. That means the Tama's
// hunger score will be 1 more than we want to penalize it for, so we use whatever its hunger would have been right
// before midnight for calculations instead.
func TamaReactToHunger(
	serverId string,
	tamaId models.JacuzziId,
	ownerTimezone *time.Location,
) (TamaHungerReactionResult, error) {
	result := TamaHungerReactionResult{}
	var err error
	result.Tama, err = tamaTable.modifyById(serverId, tamaId, func(tama *models.Tama) error {
		hunger := tama.Hunger(ownerTimezone)
		// Skip Tamas that weren't hungry. Check before subtracting, since Hunger is unsigned and would wrap around.
		if hunger <= 1 {
			return nil
		}
		hunger--

		modifyMoodResult := tama.ModifyMood(-models.Mood(hunger))
		result.JustDied = modifyMoodResult.JustDied
		result.FinalMoodDelta = modifyMoodResult.FinalDelta
		result.Summary += fmt.Sprintf("\n- Tama %s was x%d hungry at owner's local midnight and ",
			tama.GetNameAndId(), hunger)
		if result.JustDied {
			result.Summary += "**died from hunger**! :skull:"
		} else {
			result.Summary += fmt.Sprintf("lost %d mood! (now at %s)", result.FinalMoodDelta, tama.GetMoodString())
		}
		return nil
	})
	if err != nil {
		return TamaHungerReactionResult{}, err
	}
	return result, nil
}
