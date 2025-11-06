package main

import (
	"crypto/rand"
	"fmt"
	"math/big"
	"os"
)

var uppercaseLetters = []rune{
	'A', 'B', 'C', 'D', 'E', 'F', 'G', 'H',
	'I', 'J', 'K', 'L', 'M', 'N', 'O', 'P',
	'Q', 'R', 'S', 'T', 'U', 'V', 'W', 'X', 'Y', 'Z',
}

var lowercaseLetters = []rune{
	'a', 'b', 'c', 'd', 'e', 'f', 'g', 'h',
	'i', 'j', 'k', 'l', 'm', 'n', 'o', 'p',
	'q', 'r', 's', 't', 'u', 'v', 'w', 'x', 'y', 'z',
}

var digits = []rune{
	'0', '1', '2', '3', '4', '5', '6', '7', '8', '9',
}

var symbols = []rune{
	'!', '@', '#', '$', '%', '^', '&', '*', '(', ')',
	'-', '_', '=', '+', '[', ']', '{', '}', ';', ':',
	'\'', '"', ',', '.', '<', '>', '/', '?', '\\', '|', '`', '~',
}

var passwordLength int = 16
var letterLength = len(uppercaseLetters)
var digitLength = len(digits)
var symbolLength = len(symbols)
var listLengths = 4

func GetRandomUppercaseLetter() rune {
	maxBound := big.NewInt(int64(letterLength))
	var randomIndex, err = rand.Int(rand.Reader, maxBound)
	if err != nil {
		fmt.Println("Error! ", err)
		os.Exit(1)
	}

	var randomUppercaseLetter = uppercaseLetters[randomIndex.Int64()]
	return randomUppercaseLetter

}

func GetRandomLowercaseLetter() rune {
	maxBound := big.NewInt(int64(letterLength))
	var randomIndex, err = rand.Int(rand.Reader, maxBound)
	if err != nil {
		fmt.Println("Error! ", err)
		os.Exit(1)
	}

	var randomLowercaseLetter = lowercaseLetters[randomIndex.Int64()]
	return randomLowercaseLetter

}

func GetRandomDigit() rune {
	maxBound := big.NewInt(int64(digitLength))
	var randomIndex, err = rand.Int(rand.Reader, maxBound)
	if err != nil {
		fmt.Println("Error! ", err)
		os.Exit(1)
	}

	var randomDigit = digits[randomIndex.Int64()]
	return randomDigit

}

func GetRandomSymbol() rune {
	maxBound := big.NewInt(int64(symbolLength))
	var randomIndex, err = rand.Int(rand.Reader, maxBound)
	if err != nil {
		fmt.Println("Error! ", err)
		os.Exit(1)
	}

	var randomSymbol = symbols[randomIndex.Int64()]
	return randomSymbol

}

func GeneratePassword() string {
	var passwordRunes []rune

	var randomRune rune
	maxListBound := big.NewInt(int64(listLengths))
	for i := 0; i < passwordLength; i++ {
		var randomOperation, err = rand.Int(rand.Reader, maxListBound)
		if err != nil {
			fmt.Println("Error! ", err)
			os.Exit(1)
		}

		operation := int(randomOperation.Int64() + 1)
		switch operation {
		case 1:
			randomRune = GetRandomUppercaseLetter()
		case 2:
			randomRune = GetRandomLowercaseLetter()
		case 3:
			randomRune = GetRandomDigit()
		case 4:
			randomRune = GetRandomSymbol()
		}

		passwordRunes = append(passwordRunes, randomRune)
	}

	return string(passwordRunes)

}
