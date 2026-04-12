package pubsub

import "testing"

func TestHubPublishKeepsLatestMessageForSlowSubscriber(t *testing.T) {
	hub := New[int](1)
	id, ch := hub.Subscribe()
	defer hub.Unsubscribe(id)

	hub.Publish(1)
	hub.Publish(2)

	got := <-ch
	if got != 2 {
		t.Fatalf("latest message = %d, want 2", got)
	}
}
