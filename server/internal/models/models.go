package model

import "time"

// Message defines the structure of the 'messages' table in your database.
type Message struct {
    // ID is the unique identifier for each message.
    // gorm:"primaryKey" tells the database to make this the unique index.
    // json:"id" ensures the frontend sees it as "id" instead of "ID".
    ID         uint      `gorm:"primaryKey" json:"id"`

    // SenderID and ReceiverID store the unique strings identifying the users.
    SenderID   string    `json:"sender_id"`
    ReceiverID string    `json:"receiver_id"`

    // Content stores the actual text of the chat message.
    Content    string    `json:"content"`

    // CreatedAt is automatically managed by GORM. 
    // It stores the exact date and time the message was saved.
    CreatedAt  time.Time `json:"created_at"`
}