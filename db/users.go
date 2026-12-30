package db

import (
	"fmt"
	"log"

	bolt "go.etcd.io/bbolt"

	"github.com/janimationd/JacuzziBot/errs"
	"github.com/janimationd/JacuzziBot/models"
	"github.com/janimationd/JacuzziBot/utils"
)

var userTable = table[models.User]{bucketName: "Users", noun: "user"}

// Load the user (or create them if they aren't in the database yet), change them with fn, and save them, all in one
// transaction. If fn returns an error then nothing is saved.
func modifyUser(serverId string, userId string, fn func(user *models.User) error) (models.User, error) {
	var result models.User

	err := updateServer(serverId, func(tx *bolt.Tx) error {
		user, err := userTable.get(tx, []byte(userId))
		if err != nil {
			return err
		}
		if user == nil {
			user = &models.User{UserId: userId}
		}
		if err = fn(user); err != nil {
			return err
		}
		result = *user
		return userTable.put(tx, []byte(userId), user)
	})

	if err != nil {
		log.Printf("Couldn't modify user %s: %s\n", userId, err.Error())
	}
	return result, err
}

// Get the user, creating them if they aren't in the database yet.
func GetUser(serverId string, userId string) (models.User, error) {
	var user *models.User
	err := viewServer(serverId, func(tx *bolt.Tx) error {
		var err error
		user, err = userTable.get(tx, []byte(userId))
		return err
	})
	if err != nil {
		log.Printf("Couldn't fetch user %s: %s\n", userId, err.Error())
		return models.User{}, err
	}
	if user == nil {
		return modifyUser(serverId, userId, func(*models.User) error { return nil })
	}
	return *user, nil
}

// Don't allow debt
func ModifyUserPoints(serverId string, userId string, pointsDelta float64) (models.User, error) {
	return ModifyUserPointsWithDebt(serverId, userId, pointsDelta, false)
}

// Maybe allow debt
func ModifyUserPointsWithDebt(serverId string, userId string, pointsDelta float64, allowDebt bool) (models.User, error) {
	user, err := modifyUser(serverId, userId, func(user *models.User) error {
		newPoints := user.Points + pointsDelta
		// If their new point value would be more negative, and debt isn't allowed, reject the action.
		if pointsDelta < 0 && newPoints < 0 && !allowDebt {
			return &errs.InsufficientPointsError{
				CurrentPoints:  user.Points,
				RequiredPoints: -pointsDelta,
			}
		}
		user.Points = newPoints
		return nil
	})
	if err == nil {
		log.Printf("User %s's points were modified by %s, now at %s.\n",
			userId, utils.FormatUIFloat(pointsDelta), utils.FormatUIFloat(user.Points))
	}
	return user, err
}

func SetUserTimezone(serverId string, userId string, timezone string) (models.User, error) {
	user, err := modifyUser(serverId, userId, func(user *models.User) error {
		user.Timezone = timezone
		return nil
	})
	if err == nil {
		log.Printf("User %s's timezone was saved as %s.\n", userId, timezone)
	}
	return user, err
}

// Change the user's flair level, paying or refunding the difference in cost. Returns the change to their points.
func ModifyUserFlairLevel(
	serverId string,
	userId string,
	expectedCurrentFlair models.FlairLevel,
	targetFlair models.FlairLevel,
) (models.User, float64, error) {
	var pointsDiff float64

	if targetFlair >= models.FlairMax || targetFlair < models.FlairNone {
		return models.User{}, pointsDiff, fmt.Errorf("Target flair %d is invalid.", targetFlair)
	}

	user, err := modifyUser(serverId, userId, func(user *models.User) error {
		if expectedCurrentFlair != user.Flair {
			return fmt.Errorf("Your flair level is different than it was when you initiated the request. " +
				"Please cancel the request and start another.")
		}
		if user.Flair == targetFlair {
			return fmt.Errorf("Your flair is already at the requested level.")
		}

		pointsDiff = models.FlairProps[user.Flair].TotalPointCost - models.FlairProps[targetFlair].TotalPointCost

		// They will be paying points to upgrade, so make sure they have enough
		if pointsDiff < 0 && user.Points+pointsDiff < 0 {
			return fmt.Errorf("You need %s point%s to upgrade your flair, but you only have %s!",
				utils.FormatUIFloat(-pointsDiff), utils.Plural(-pointsDiff), utils.FormatUIFloat(user.Points))
		}

		user.Points += pointsDiff
		user.Flair = targetFlair
		return nil
	})
	return user, pointsDiff, err
}
