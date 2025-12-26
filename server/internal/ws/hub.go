package ws

// Hub maintains the set of active clients and broadcasts messages to them.
type Hub struct {
    // A map where keys are Client pointers. We use a map for fast lookups/deletions.
    // The boolean value isn't strictly necessary, but it's a common Go pattern for a 'Set'.
    Client map[*Client]bool

    // Inbound messages from the clients that need to be sent out to others.
    BroadCast chan OutboundMessage

    // Register requests from new clients wanting to join.
    Register chan *Client

    // Unregister requests from clients leaving (or disconnecting).
    Unregister chan *Client
}

// NewHub initializes and returns a new Hub instance.
// This is like a "constructor" in other languages.
func NewHub() *Hub {
    return &Hub{
        Client:     make(map[*Client]bool),
        BroadCast:  make(chan OutboundMessage),
        Register:   make(chan *Client),
        Unregister: make(chan *Client),
    }
}

// Run starts an infinite loop that listens for various events on the Hub's channels.
// This should be called in a goroutine (go hub.Run()).
func (h *Hub) Run() {
    for {
        // The 'select' statement lets the Hub listen to multiple channels at once.
        // It will "wake up" whenever any of these channels receive data.
        select {

        case client := <-h.Register:
            // A new client has connected; add them to our map of active users.
            h.Client[client] = true

        case client := <-h.Unregister:
            // A client has disconnected.
            // First, check if they actually exist in our map.
            if _, ok := h.Client[client]; ok {
                delete(h.Client, client) // Remove them from the map
                close(client.Send)       // Close their send channel to stop their WritePump
            }

        case msg := <-h.BroadCast:
            // A message was received in the broadcast channel.
            // We loop through EVERY connected client to see who should receive it.
            for client := range h.Client {
                // Logic: Only send the message if the client is the Sender or the Receiver.
                // This creates a private-style chat environment.
                if client.ID == msg.ReceiverID || client.ID == msg.SenderID {
                    // Send the message to the client's specific 'Send' channel.
                    // This triggers the client's WritePump.
                    client.Send <- msg
                }
            }
        }
    }
}