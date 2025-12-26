package api

import (
    model "chat/internal/models"
    "chat/internal/store"
    "chat/internal/ws"
    "net/http"

    "github.com/gorilla/websocket"
    "github.com/labstack/echo"
)

// upgrader is used to take a normal HTTP connection and "upgrade" it to a WebSocket.
var upgrader = websocket.Upgrader{
    // CheckOrigin allows us to control which websites can connect to our chat.
    // Returning 'true' allows ANY site to connect (useful for development).
    CheckOrigin: func(r *http.Request) bool { return true },
}

// RegisterRoutes sets up the URL paths for your application.
func RegisterRoutes(e *echo.Echo, hub *ws.Hub) {
    
    // Serve the main HTML page for the chat interface.
    e.GET("/", func(ctx echo.Context) error {
        return ctx.File("web/index.html")
    })

    // The WebSocket endpoint. Users connect here via: ws://localhost:xxxx/ws?user_id=123
    e.GET("/ws", func(ctx echo.Context) error {
        // Get the user_id from the URL query parameters
        userID := ctx.QueryParam("user_id")

        // Upgrade the HTTP connection to a WebSocket connection
        conn, err := upgrader.Upgrade(ctx.Response(), ctx.Request(), nil)
        if err != nil {
            return err
        }

        // Initialize a new Client struct for this connection
        client := &ws.Client{
            ID:   userID,
            Conn: conn,
            Send: make(chan ws.OutboundMessage),
            Hub:  hub,
        }

        // Send this client to the Hub's Register channel (Run() will catch this)
        hub.Register <- client

        // Start the background processes for this specific client.
        // These run as "goroutines" so they don't block other users.
        go client.ReadPump()  // Starts listening for messages FROM this user
        go client.WritePump() // Starts waiting to send messages TO this user

        return nil
    })

    // REST API endpoint to fetch chat history for a specific user.
    e.GET("/message/:user_id", func(ctx echo.Context) error {
        // Get the user_id from the URL path: /message/123
        userID := ctx.Param("user_id")
        var msgs []model.Message

        // Query the database for any message where the user is either the sender or receiver.
        // We order by 'created_at' so the chat appears in chronological order.
        store.DB.Where("sender_id=? OR receiver_id=?", userID, userID).Order("created_at asc").Find(&msgs)

        // Return the list of messages as a JSON array
        return ctx.JSON(http.StatusOK, msgs)
    })
}