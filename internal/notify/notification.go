package notify

// Notification is a desktop notification: a title and a body.
type Notification struct {
	// Title is the bold first line.
	Title string
	// Body is the detail text under the title.
	Body string
}
