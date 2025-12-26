package store

import (
    "log"

    "gorm.io/driver/postgres" // The specific driver for PostgreSQL
    "gorm.io/gorm"            // The core GORM library for database operations
)

// DB is a global variable that holds the database connection pool.
// Making it uppercase (DB) allows other packages to use it (e.g., store.DB.Create).
var DB *gorm.DB

// ConnectDatabase sets up the connection to your database.
func ConnectDatabase() {

    // dsn stands for "Data Source Name". It contains all the info needed to login:
    // user: postgres
    // password: 1234
    // host: localhost
    // port: 5433
    // dbname: testdb
    // sslmode=disable: Tells it not to use SSL (common for local development)
    dsn := "postgresql://postgres:1234@localhost:5433/testdb?sslmode=disable"

    // gorm.Open attempts to establish the connection using the driver and the DSN
    db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
    
    // If there is an error (e.g., wrong password or DB is down), log.Fatalf will 
    // print the error and stop the entire program immediately.
    if err != nil {
        log.Fatalf(" Failed to connect to database: %v", err)
    }

    // If successful, we assign the local 'db' connection to our global 'DB' variable.
    DB = db
    log.Println("Connected to PostgreSQL")
}