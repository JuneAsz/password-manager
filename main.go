package main

import (
	"database/sql"
	"flag"
	"fmt"
	"log"
	"os"
)

var serviceNameFlag = flag.String("service", "", "Service name (required)")
var makeNewPasswordFlag = flag.Bool("new", false, "Create new password for the service")
var getPasswordFlag = flag.Bool("get", false, "Get existing password for the service")
var deletePasswordFlag = flag.Bool("delete", false, "Delete password for the service")
var updatePasswordFlag = flag.Bool("update", false, "Update password for the service")
var newPasswordForUpdateFlag = flag.String("newpass", "", "Specify new password manually; if empty, one is generated")

func ParseFlags(db *sql.DB) {
	flag.Parse()

	// --- validation ---
	if *serviceNameFlag == "" {
		fmt.Println("Error: you must specify -service <name>.")
		flag.Usage()
		os.Exit(1)
	}

	// Count how many operation flags were set
	opCount := 0
	if *makeNewPasswordFlag {
		opCount++
	}
	if *getPasswordFlag {
		opCount++
	}
	if *deletePasswordFlag {
		opCount++
	}
	if *updatePasswordFlag {
		opCount++
	}

	if opCount == 0 {
		fmt.Println("Error: you must choose one operation flag (-new, -get, -delete, -update).")
		flag.Usage()
		os.Exit(1)
	}
	if opCount > 1 {
		fmt.Println("Error: only one operation flag can be used at a time.")
		flag.Usage()
		os.Exit(1)
	}

	// --- main logic ---
	switch {
	case *makeNewPasswordFlag:
		newPassword := GeneratePassword()
		SetClipboardContent(newPassword)
		InsertPassword(*serviceNameFlag, newPassword, db)
		fmt.Printf("New password for %s generated and copied to clipboard.\n", *serviceNameFlag)

	case *getPasswordFlag:
		password, err := GetPassword(*serviceNameFlag, db)
		if err != nil {
			log.Fatal("Error:", err)
		}

		if password == "" {
			return
		}
		SetClipboardContent(password)
		fmt.Printf("Password for %s copied to clipboard!\n", *serviceNameFlag)

	case *deletePasswordFlag:
		if err := DeletePassword(db, *serviceNameFlag); err != nil {
			log.Fatal("Error:", err)
		}
		fmt.Printf("Password entry for %s deleted.\n", *serviceNameFlag)

	case *updatePasswordFlag:
		var newPass string
		if *newPasswordForUpdateFlag == "" {
			newPass = GeneratePassword()
		} else {
			newPass = *newPasswordForUpdateFlag
		}
		UpdatePassword(db, *serviceNameFlag, newPass)
		SetClipboardContent(newPass)
		fmt.Printf("Password for %s updated and copied to clipboard.\n", *serviceNameFlag)
	}
}

func main() {
	_, err := os.Stat("./passwords.db")
	dbExists := !os.IsNotExist(err)

	db, err := CreateDatabase()
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	if !dbExists {
		fmt.Println("Database created successfully.")
	}

	ParseFlags(db)
}
