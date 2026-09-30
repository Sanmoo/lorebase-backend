package valueobject

import (
    "time"
    "github.com/lorebase/lorebase-backend/shared/pkg/errors"
)

type SeasonRating struct {
    SeasonNumber int
    Rating       int       // 1-10
    RatedAt      time.Time
}

func NewSeasonRating(seasonNumber, rating int) (*SeasonRating, error) {
    if seasonNumber < 1 {
        return nil, errors.NewValidation("seasonNumber", "must be at least 1")
    }
    if rating < 1 || rating > 10 {
        return nil, errors.NewValidation("rating", "must be between 1 and 10")
    }
    
    return &SeasonRating{
        SeasonNumber: seasonNumber,
        Rating:       rating,
        RatedAt:      time.Now().UTC(),
    }, nil
}
