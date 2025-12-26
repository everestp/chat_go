package main

import (
    "chat/internal/api"   // Your API routing logic
    "chat/internal/store" // Your database connection logic
    "chat/internal/ws"    // Your WebSocket logic (Hub, Client, etc.)
    "log"
    "os"

    "github.com/labstack/echo" // The web framework
)

func main() {
    // 1. Environment Configuration
    // We set these variables so the application knows how to talk to your Postgres DB.
    // In a real production app, you would set these in your terminal or a .env file.
    os.Setenv("DB_HOST", "localhost")
    os.Setenv("DB_USER", "postgres")
    os.Setenv("DB_PASSWORD", "1234")
    os.Setenv("DB_NAME", "testdb")
    os.Setenv("DB_PORT", "5432")

    // 2. Initialize the Database
    // Connect to Postgres using the credentials set above.
    store.ConnectDatabase()

    // 3. Auto-Migration
    // GORM will automatically create or update the table structure in Postgres
    // to match your Message struct.
    store.DB.AutoMigrate(&ws.OutboundMessage{})

    // 4. Initialize the Hub
    // Create the central "post office" that manages all chat connections.
    hub := ws.NewHub()

    // 5. Start the Hub Loop
    // Use 'go' keyword to run the Hub in the background (goroutine).
    // This allows it to listen for messages without stopping the rest of the program.
    go hub.Run()

    // 6. Initialize the Web Server
    e := echo.New()

    // 7. Register Routes
    // Connect the Hub and the Echo server to your API endpoints (like /ws).
    api.RegisterRoutes(e, hub)

    // 8. Start the Server
    log.Println("Server is running on 8080")
    // e.Start starts the server on port 8080. 
    // e.Logger.Fatal ensures that if the server crashes, it logs the error and stops.
    e.Logger.Fatal(e.Start(":8080"))
}