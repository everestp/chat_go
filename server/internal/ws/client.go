package ws

import (
    model "chat/internal/models" // Importing database models (e.g., Message schema)
    "chat/internal/store"        // Importing the database connection/store logic

    "github.com/gorilla/websocket" // The library used to handle WebSocket connections
)

// Client represents a single connected user/connection in the chat.
type Client struct {
    ID   string          // Unique identifier for the user
    Conn *websocket.Conn // The actual TCP connection to the user's browser/app
    Send chan OutboundMessage // A channel used to queue messages that need to be sent to this client
    Hub  *Hub            // A reference to the central Hub that manages all clients
}

// ReadPump moves messages from the WebSocket connection to the Hub.
// This runs in its own goroutine (background loop).
func (c *Client) ReadPump() {
    // defer runs when the function exits (e.g., if the loop breaks or connection fails)
    defer func() {
        c.Hub.Unregister <- c // Tell the Hub to remove this client
        c.Conn.Close()        // Close the network connection
    }()

    for {
        var msg InboundMessage
        // ReadJSON blocks until a message is received from the user
        err := c.Conn.ReadJSON(&msg)
        if err != nil {
            // If there's an error (like the user closing their browser), break the loop
            break
        }

        // 1. Persist the message: Save it to the database via GORM
        store.DB.Create(&model.Message{
            SenderID:   msg.SenderID,
            ReceiverID: msg.ReceiverID,
            Content:    msg.Content,
        })

        // 2. Broadcast the message: Send it to the Hub so it can be delivered to others
        c.Hub.BroadCast <- OutboundMessage{
            SenderID:   msg.SenderID,
            ReceiverID: msg.ReceiverID,
            Content:    msg.Content,
        }
    }
}

// WritePump moves messages from the Hub (via the Send channel) to the WebSocket connection.
// This ensures that writing to the connection happens sequentially.
func (c *Client) WritePump() {
    // Ensure the connection closes if the channel is closed or the loop ends
    defer c.Conn.Close()

    // This loop waits for new messages appearing in the 'Send' channel
    for msg := range c.Send {
        // Send the message as JSON over the WebSocket to the user's screen
        err := c.Conn.WriteJSON(msg)
        if err != nil {
            // If sending fails, stop the pump
            break
        }
    }
}