package pubsub

import "sync"

type Hub[T any] struct {
	mu          sync.Mutex
	subscribers map[int]chan T
	nextID      int
	bufferSize  int
}

func New[T any](bufferSize int) *Hub[T] {
	if bufferSize < 1 {
		bufferSize = 1
	}
	return &Hub[T]{
		subscribers: make(map[int]chan T),
		bufferSize:  bufferSize,
	}
}

func (hub *Hub[T]) Subscribe() (int, <-chan T) {
	hub.mu.Lock()
	defer hub.mu.Unlock()

	id := hub.nextID
	hub.nextID++

	ch := make(chan T, hub.bufferSize)
	hub.subscribers[id] = ch
	return id, ch
}

func (hub *Hub[T]) Unsubscribe(id int) {
	hub.mu.Lock()
	defer hub.mu.Unlock()

	ch, ok := hub.subscribers[id]
	if !ok {
		return
	}
	delete(hub.subscribers, id)
	close(ch)
}

func (hub *Hub[T]) Publish(message T) {
	hub.mu.Lock()
	defer hub.mu.Unlock()

	for _, ch := range hub.subscribers {
		select {
		case ch <- message:
		default:
			select {
			case <-ch:
			default:
			}
			select {
			case ch <- message:
			default:
			}
		}
	}
}

func (hub *Hub[T]) Count() int {
	hub.mu.Lock()
	defer hub.mu.Unlock()
	return len(hub.subscribers)
}
