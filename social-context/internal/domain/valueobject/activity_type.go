package valueobject

type ActivityType string

const (
	ActivityTypeStartedWatching ActivityType = "STARTED_WATCHING"
	ActivityTypeStartedPlaying  ActivityType = "STARTED_PLAYING"
	ActivityTypeRated           ActivityType = "RATED"
	ActivityTypeReviewed        ActivityType = "REVIEWED"
	ActivityTypeCompleted       ActivityType = "COMPLETED"
	ActivityTypeDropped         ActivityType = "DROPPED"
	ActivityTypeAddedToList     ActivityType = "ADDED_TO_LIST"
)

func (a ActivityType) IsValid() bool {
	switch a {
	case ActivityTypeStartedWatching, ActivityTypeStartedPlaying,
		ActivityTypeRated, ActivityTypeReviewed, ActivityTypeCompleted,
		ActivityTypeDropped, ActivityTypeAddedToList:
		return true
	}
	return false
}

func (a ActivityType) String() string {
	return string(a)
}
