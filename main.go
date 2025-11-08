package main

import (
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

func ParseFlags(manager *PasswordManager) {
	flag.Parse()

	// required service name
	if *serviceNameFlag == "" {
		fmt.Println("Error: you must specify -service <name>.")
		flag.Usage()
		os.Exit(1)
	}

	// validate exactly one operation
	ops := []bool{
		*makeNewPasswordFlag,
		*getPasswordFlag,
		*deletePasswordFlag,
		*updatePasswordFlag,
	}

	count := 0
	for _, v := range ops {
		if v {
			count++
		}
	}

	if count != 1 {
		fmt.Println("Error: you must specify exactly ONE of -new, -get, -delete, -update.")
		flag.Usage()
		os.Exit(1)
	}

	switch {
	case *makeNewPasswordFlag:
		password := manager.MakeNewPassword(*serviceNameFlag)
		SetClipboardContent(password)
		fmt.Printf("New password for %s generated and copied to clipboard.\n", *serviceNameFlag)

	case *getPasswordFlag:
		password := manager.GetPassword(*serviceNameFlag)
		SetClipboardContent(password)
		fmt.Printf("Password for %s copied to clipboard!\n", *serviceNameFlag)

	case *deletePasswordFlag:
		manager.DeletePassword(*serviceNameFlag)
		fmt.Printf("Password entry for %s deleted.\n", *serviceNameFlag)

	case *updatePasswordFlag:
		password := manager.UpdatePassword(*serviceNameFlag, *newPasswordForUpdateFlag)
		SetClipboardContent(password)
		fmt.Printf("Password for %s updated and copied to clipboard.\n", *serviceNameFlag)
	}
}
func main() {
	_, error := os.Stat("./passwords.db")
	dbExists := !os.IsNotExist(error)

	db, err := CreateDatabase()
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	if !dbExists {
		fmt.Println("Database created successfully.")
	}

	manager := &PasswordManager{db: db}

	ParseFlags(manager)
}
