package infrastructure

import (
	"sort"
	"testing"

	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain/entity"
	"github.com/lorebase/lorebase-backend/user-tracking/internal/domain/valueobject"
	"github.com/stretchr/testify/require"
)

func TestRatingIndexKeys(t *testing.T) {
	item := &entity.TrackedMedia{UserId: valueobject.NewUserId("u"), MediaId: valueobject.NewMediaId("a"), MediaType: valueobject.MediaTypeSeries, Status: domain.TrackingStatusCompleted}
	var keys []string
	ratings := map[string]int{}
	for rating := 0; rating <= 10; rating++ {
		item.Rating = nil
		if rating > 0 {
			value := rating
			item.Rating = &value
		}
		pk, sk := RatingIndexKeys(item)
		require.Equal(t, "STATUS#COMPLETED", pk)
		keys = append(keys, sk)
		ratings[sk] = rating
	}
	sort.Strings(keys)
	require.Equal(t, "MEDIA_TYPE#SERIES#USER#u#RATING#01#MEDIA#a", keys[0])
	require.Equal(t, "MEDIA_TYPE#SERIES#USER#u#RATING#10#MEDIA#a", keys[9])
	require.Equal(t, "MEDIA_TYPE#SERIES#USER#u#RATING#11#MEDIA#a", keys[10])
	var ordered []int
	for _, key := range keys {
		ordered = append(ordered, ratings[key])
	}
	require.Equal(t, []int{10, 9, 8, 7, 6, 5, 4, 3, 2, 1, 0}, ordered)
	record := (&TrackingDynamoRepository{}).toRecord(item)
	require.Equal(t, "STATUS#COMPLETED", record.GSI4PK)
	require.Equal(t, keys[0], record.GSI4SK)
	item.MediaId = valueobject.NewMediaId("b")
	_, tiedKey := RatingIndexKeys(item)
	require.Less(t, keys[0], tiedKey)
}
