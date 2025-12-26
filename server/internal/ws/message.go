package ws

// InboundMessage represents the data coming FROM the user's browser TO the server.
// Use this when a user types a message and hits 'send'.
type InboundMessage struct {
    // The `json:"..."` tags tell Go how to map JSON keys to struct fields.
    // Example JSON: {"sender_id": "user_123", "receiver_id": "user_456", "content": "Hello!"}
    
    SenderID   string `json:"sender_id"`   // Who is sending the message
    ReceiverID string `json:"receiver_id"` // Who should receive the message
    Content    string `json:"content"`     // The actual text of the message
}

// OutboundMessage represents the data going FROM the server TO the user's browser.
// Even though it looks the same as InboundMessage, having a separate struct 
// allows you to add extra fields later (like 'Timestamp' or 'Status') 
// that only the server should send to the client.
type OutboundMessage struct {
    SenderID   string `json:"sender_id"`   
    ReceiverID string `json:"receiver_id"` 
    Content    string `json:"content"`     
}