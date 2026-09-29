package infrastructure

import (
	"fmt"

	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain/entity"
)

// RatingIndexKeys orders ratings descending, then media IDs ascending. Unrated
// tracking uses the final bucket. Both live writes and the backfill use this encoding.
func RatingIndexKeys(t *entity.TrackedMedia) (string, string) {
	bucket := 11
	if t.Rating != nil {
		bucket -= *t.Rating
	}
	return fmt.Sprintf("STATUS#%s", t.Status), fmt.Sprintf("MEDIA_TYPE#%s#USER#%s#RATING#%02d#MEDIA#%s", t.MediaType.String(), t.UserId.String(), bucket, t.MediaId.String())
}
