package main

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/mattn/go-sqlite3"
)

type Db struct {
	conn *sql.DB
}

func CreateDatabase() (*Db, error) {
	database, err := sql.Open("sqlite3", "./passwords.db")
	if err != nil {
		log.Fatal(err)
	}

	statement, err := database.Prepare("CREATE TABLE IF NOT EXISTS passwords (id INTEGER PRIMARY KEY, service_name TEXT NOT NULL UNIQUE, password TEXT NOT NULL)")
	if err != nil {
		log.Fatal(err)
	}

	_, err = statement.Exec()
	if err != nil {
		return nil, err
	}

	return &Db{conn: database}, nil

}

func (db *Db) InsertPassword(service_name string, password string) error {
	_, err := db.conn.Exec("INSERT INTO passwords(service_name, password) VALUES(?, ?)", service_name, password)
	if err != nil {
		log.Fatal("Err: ", err)
	}

	return nil

}

func (db *Db) GetPassword(service_name string) (string, error) {
	var password string
	err := db.conn.QueryRow("SELECT password FROM passwords WHERE service_name = ?", service_name).Scan(&password)
	if err != nil {
		if err == sql.ErrNoRows {
			fmt.Println("No password found for service:", service_name)
			return "", nil
		}
		return "", err
	}
	return password, nil
}

func (db *Db) DeletePassword(service_name string) error {
	_, err := db.conn.Exec("DELETE FROM passwords WHERE service_name = ?", service_name)
	if err != nil {
		fmt.Println("Error deleting an object, is the service_name correct? ", err)
	}

	fmt.Println("Deleted object with service_name: ", service_name)
	return nil
}

func (db *Db) UpdatePassword(service_name string, new_password string) error {
	_, err := db.conn.Exec("UPDATE passwords SET password = ? WHERE service_name = ?", new_password, service_name)
	if err != nil {
		fmt.Println("Failed to update password for service:", service_name, "Error:", err)
		return err
	}

	fmt.Println("Password updated successfully for service:", service_name)
	return nil
}

func (db *Db) Close() {
	db.conn.Close()
}
