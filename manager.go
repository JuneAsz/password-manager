package main

import (
	"log"
)

type PasswordManager struct {
	db *Db
}

func (manager *PasswordManager) MakeNewPassword(name string) string {
	newPassword := GeneratePassword()
	manager.db.InsertPassword(name, newPassword)
	return newPassword
}

func (manager *PasswordManager) GetPassword(name string) string {
	password, err := manager.db.GetPassword(name)
	if err != nil {
		log.Fatal("Error:", err)
	}
	return password
}

func (manager *PasswordManager) DeletePassword(name string) {
	if err := manager.db.DeletePassword(name); err != nil {
		log.Fatal("Error:", err)
	}
}

func (manager *PasswordManager) UpdatePassword(name, newPassword string) string {
	if newPassword == "" {
		newPassword = GeneratePassword()
	}
	manager.db.UpdatePassword(name, newPassword)
	return newPassword
}
