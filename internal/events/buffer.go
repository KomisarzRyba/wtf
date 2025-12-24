package events

type EventBuffer struct {
	buf      []Event
	capacity int
	head     int
	tail     int
	size     int
}

// NewEventBuffer constructs a new EventBuffer with the given capacity.
// Panics if capacity is less than or equal to 0.
func NewEventBuffer(capacity int) *EventBuffer {
	if capacity <= 0 {
		panic("capacity must be greater than 0")
	}

	return &EventBuffer{
		buf:      make([]Event, capacity),
		capacity: capacity,
	}
}

// Push adds a new event to the buffer, overwriting the oldest event if the buffer is full.
func (eb *EventBuffer) Push(event Event) {
	eb.buf[eb.tail] = event
	eb.tail = (eb.tail + 1) % eb.capacity

	if eb.size >= eb.capacity {
		eb.head = (eb.head + 1) % eb.capacity
	} else {
		eb.size++
	}
}

// Get retrieves the event at the given logical index.
func (eb *EventBuffer) Get(index int) Event {
	if index < 0 || index >= eb.size {
		panic("index out of bounds")
	}

	i := (eb.head + index) % eb.capacity
	return eb.buf[i]
}

// Events returns a slice of all events in the buffer in appended order.
func (eb *EventBuffer) Events() []Event {
	if eb.size == 0 {
		return []Event{}
	}
	if eb.head < eb.tail {
		return eb.buf[eb.head:eb.tail]
	}

	events := make([]Event, eb.size)
	n := copy(events, eb.buf[eb.head:])
	copy(events[n:], eb.buf[:eb.tail])
	return events
}

// Clear removes all events from the buffer.
func (eb *EventBuffer) Clear() {
	eb.head = 0
	eb.tail = 0
	eb.size = 0
}

// Size returns the current number of events in the buffer.
func (eb *EventBuffer) Size() int {
	return eb.size
}

// Capacity returns the maximum number of events the buffer can hold.
func (eb *EventBuffer) Capacity() int {
	return eb.capacity
}

// IsFull returns true if the buffer is full.
func (eb *EventBuffer) IsFull() bool {
	return eb.size == eb.capacity
}

// IsEmpty returns true if the buffer is empty.
func (eb *EventBuffer) IsEmpty() bool {
	return eb.size == 0
}
