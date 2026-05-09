package infrastructure

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestTrackingCache_Get_Miss(t *testing.T) {
	c := NewTrackingCache()
	got := c.Get("user:WATCHING:true")
	assert.Nil(t, got)
}

func TestTrackingCache_SetAndGet_Hit(t *testing.T) {
	c := NewTrackingCache()
	c.Set("user:WATCHING:true", []byte(`{"items":[]}`))
	got := c.Get("user:WATCHING:true")
	assert.Equal(t, []byte(`{"items":[]}`), got)
}

func TestTrackingCache_Get_Expired(t *testing.T) {
	c := &TrackingCache{
		data: map[string]cacheEntry{
			"user:WATCHING:true": {
				data:      []byte(`{"items":[]}`),
				expiresAt: time.Now().Add(-1 * time.Second),
			},
		},
	}
	got := c.Get("user:WATCHING:true")
	assert.Nil(t, got)
}

func TestTrackingCache_InvalidateByUser(t *testing.T) {
	c := NewTrackingCache()
	c.Set("user1:WATCHING:true", []byte(`{"items":[]}`))
	c.Set("user1:WANT_TO_WATCH:true", []byte(`{"items":[]}`))
	c.Set("user2:WATCHING:true", []byte(`{"items":[]}`))

	c.InvalidateByUser("user1")

	assert.Nil(t, c.Get("user1:WATCHING:true"))
	assert.Nil(t, c.Get("user1:WANT_TO_WATCH:true"))
	assert.NotNil(t, c.Get("user2:WATCHING:true"))
}

func TestTrackingCache_ConcurrentAccess(t *testing.T) {
	c := NewTrackingCache()
	done := make(chan bool)
	go func() {
		for i := 0; i < 100; i++ {
			c.Set("key", []byte(`data`))
			c.Get("key")
		}
		done <- true
	}()
	go func() {
		for i := 0; i < 100; i++ {
			c.InvalidateByUser("user")
			c.Get("key")
		}
		done <- true
	}()
	<-done
	<-done
}
