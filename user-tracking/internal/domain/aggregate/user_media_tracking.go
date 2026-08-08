package aggregate

import (
	"github.com/google/uuid"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain/entity"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain/event"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain/valueobject"
)

// UserMediaTracking is the aggregate root for user tracking domain.
// It encapsulates all media tracked by a specific user.
type UserMediaTracking struct {
	UserId       valueobject.UserId
	Tracking     []entity.TrackedMedia
	domainEvents []event.DomainEvent
}

// NewUserMediaTracking creates a new aggregate root for a user
func NewUserMediaTracking(userId valueobject.UserId) *UserMediaTracking {
	return &UserMediaTracking{
		UserId:   userId,
		Tracking: []entity.TrackedMedia{},
	}
}

// DomainEvents returns the domain events produced by this aggregate
func (a *UserMediaTracking) DomainEvents() []event.DomainEvent {
	return a.domainEvents
}

// mapTrackingStatusToActivityType converts a tracking status to the corresponding activity type
func mapTrackingStatusToActivityType(status domain.TrackingStatus) event.ActivityType {
	switch status {
	case domain.TrackingStatusWantToWatch:
		return event.ActivityTypeAddedToList
	case domain.TrackingStatusWatching:
		return event.ActivityTypeStartedWatching
	case domain.TrackingStatusPlaying:
		return event.ActivityTypeStartedPlaying
	case domain.TrackingStatusWantToPlay:
		return event.ActivityTypeAddedToList
	case domain.TrackingStatusReading:
		return event.ActivityTypeStartedReading
	case domain.TrackingStatusCompleted:
		return event.ActivityTypeCompleted
	case domain.TrackingStatusDropped:
		return event.ActivityTypeDropped
	}
	return event.ActivityTypeAddedToList
}

func metadataForTrackingStatus(status domain.TrackingStatus) map[string]interface{} {
	metadata := map[string]interface{}{"status": string(status)}
	if status == domain.TrackingStatusWantToWatch {
		metadata["listName"] = "Quero assistir"
	}
	if status == domain.TrackingStatusWantToPlay {
		metadata["listName"] = "Quero jogar"
	}
	if status == domain.TrackingStatusWantToRead {
		metadata["listName"] = "Quero ler"
	}
	return metadata
}

// AddTracking adds a tracked media to this user's tracking list
func (u *UserMediaTracking) AddTracking(media entity.TrackedMedia) {
	u.Tracking = append(u.Tracking, media)
}

// StartTracking creates a new tracked media and adds it to the aggregate.
// It produces a TrackingActionCompleted domain event.
func (a *UserMediaTracking) StartTracking(mediaId valueobject.MediaId, mediaType valueobject.MediaType, status domain.TrackingStatus, mediaTitle string) *entity.TrackedMedia {
	tm := entity.NewTrackedMedia(
		valueobject.NewTrackingId(uuid.New().String()),
		a.UserId,
		mediaId,
		mediaType,
		status,
	)

	a.Tracking = append(a.Tracking, *tm)
	a.domainEvents = append(a.domainEvents, event.NewTrackingActionCompleted(
		a.UserId, mapTrackingStatusToActivityType(status), mediaId, mediaType, mediaTitle,
		metadataForTrackingStatus(status),
	))
	return tm
}

// UpdateStatus updates the status of an existing tracked media.
// It produces a TrackingActionCompleted domain event.
func (a *UserMediaTracking) UpdateStatus(mediaId valueobject.MediaId, status domain.TrackingStatus, mediaTitle string) error {
	if !status.IsValid() {
		return domain.ErrInvalidStatus
	}

	tm := a.GetTrackingByMediaId(mediaId)
	if tm == nil {
		return domain.ErrTrackingNotFound
	}

	tm.UpdateStatus(status)

	a.domainEvents = append(a.domainEvents, event.NewTrackingActionCompleted(
		a.UserId, mapTrackingStatusToActivityType(status), mediaId, tm.MediaType, mediaTitle,
		metadataForTrackingStatus(status),
	))
	return nil
}

// RateMedia updates the rating of an existing tracked media.
// It produces a TrackingActionCompleted domain event with ActivityTypeRated.
func (a *UserMediaTracking) RateMedia(mediaId valueobject.MediaId, rating int, mediaTitle string) error {
	tm := a.GetTrackingByMediaId(mediaId)
	if tm == nil {
		return domain.ErrTrackingNotFound
	}

	if err := tm.UpdateRating(rating); err != nil {
		return err
	}

	a.domainEvents = append(a.domainEvents, event.NewTrackingActionCompleted(
		a.UserId, event.ActivityTypeRated, mediaId, tm.MediaType, mediaTitle,
		map[string]interface{}{"rating": rating},
	))
	return nil
}

// ReviewMedia updates the review of an existing tracked media.
// The caller must ensure the media exists in the aggregate before calling this method.
// If the media is not found, this method is a no-op to avoid nil dereference.
// It produces a TrackingActionCompleted domain event with ActivityTypeReviewed.
func (a *UserMediaTracking) ReviewMedia(mediaId valueobject.MediaId, review string, mediaTitle string) {
	tm := a.GetTrackingByMediaId(mediaId)
	if tm == nil {
		return // no-op: caller should have pre-validated existence
	}

	tm.UpdateReview(review)

	a.domainEvents = append(a.domainEvents, event.NewTrackingActionCompleted(
		a.UserId, event.ActivityTypeReviewed, mediaId, tm.MediaType, mediaTitle,
		map[string]interface{}{"review": review},
	))
}

// AddSeasonRating adds or updates a season rating for an existing tracked media.
// The caller must ensure the media exists in the aggregate before calling this method.
// If the media is not found, this method is a no-op to avoid nil dereference.
// It produces a TrackingActionCompleted domain event with ActivityTypeRated.
func (a *UserMediaTracking) AddSeasonRating(mediaId valueobject.MediaId, sr valueobject.SeasonRating, mediaTitle string) {
	tm := a.GetTrackingByMediaId(mediaId)
	if tm == nil {
		return // no-op: caller should have pre-validated existence
	}

	tm.AddSeasonRating(sr)

	a.domainEvents = append(a.domainEvents, event.NewTrackingActionCompleted(
		a.UserId, event.ActivityTypeRated, mediaId, tm.MediaType, mediaTitle,
		map[string]interface{}{"seasonNumber": sr.SeasonNumber, "rating": sr.Rating},
	))
}

func (a *UserMediaTracking) UpdateGameFields(mediaId valueobject.MediaId, selectedPlatform *string, hoursPlayed *float64, mediaTitle string) error {
	tm := a.GetTrackingByMediaId(mediaId)
	if tm == nil {
		return domain.ErrTrackingNotFound
	}
	if tm.MediaType != valueobject.MediaTypeGame {
		return domain.ErrInvalidMediaType
	}

	metadata := map[string]interface{}{}
	if selectedPlatform != nil {
		tm.UpdateSelectedPlatform(*selectedPlatform)
		metadata["selectedPlatform"] = *selectedPlatform
	}
	if hoursPlayed != nil {
		if err := tm.UpdateHoursPlayed(*hoursPlayed); err != nil {
			return err
		}
		metadata["hoursPlayed"] = *hoursPlayed
	}

	a.domainEvents = append(a.domainEvents, event.NewTrackingActionCompleted(
		a.UserId, event.ActivityTypeReviewed, mediaId, tm.MediaType, mediaTitle, metadata,
	))
	return nil
}

// GetTrackingByMediaId finds a tracked media by media ID
func (u *UserMediaTracking) GetTrackingByMediaId(mediaId valueobject.MediaId) *entity.TrackedMedia {
	for i := range u.Tracking {
		if u.Tracking[i].MediaId.String() == mediaId.String() {
			return &u.Tracking[i]
		}
	}
	return nil
}

// GetTrackingById finds a tracked media by tracking ID
func (u *UserMediaTracking) GetTrackingById(trackingId valueobject.TrackingId) *entity.TrackedMedia {
	for i := range u.Tracking {
		if u.Tracking[i].TrackingId.String() == trackingId.String() {
			return &u.Tracking[i]
		}
	}
	return nil
}

// GetAllTracking returns all tracked media for this user
func (u *UserMediaTracking) GetAllTracking() []entity.TrackedMedia {
	result := make([]entity.TrackedMedia, len(u.Tracking))
	copy(result, u.Tracking)
	return result
}

// GetTrackingCount returns the number of tracked media
func (u *UserMediaTracking) GetTrackingCount() int {
	return len(u.Tracking)
}
