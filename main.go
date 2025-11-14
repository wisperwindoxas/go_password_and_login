package main

import (
	"fmt"
	"go-demo-password/account"
	"go-demo-password/account/outuput"
	"go-demo-password/encrypter"
	"go-demo-password/files"
	"strings"

	"github.com/joho/godotenv"
)

var menu = map[string]func(*account.VaultWithDb){
	"1": createAccount,
	"2": findAccountByUrl,
	"3": findAccountByLogin,
	"4": deleteAccount,
}

func main() {
	err := godotenv.Load()
	if err != nil {
		fmt.Printf("don't find env file")
	}

	vault := account.NewVault(files.NewJsonDb("file.vault"), *encrypter.NewEncrypter())

Menu:
	for {
		selectNumber := prompData(
			"1. Create Account",
			"2. Find Account by url",
			"3. Find Account by Login",
			"3. Delete Account",
			"4. Exit",
			"Select Menu",
		)
		menuFunc := menu[selectNumber]
		if menuFunc == nil {
			break Menu
		}
		menuFunc(vault)
		// 	switch selectNumber {
		// 	case "1":
		// 		createAccount(vault)
		// 	case "2":
		// 		findAccount(vault)
		// 	case "3":
		// 		deleteAccount(vault)
		// 	case "4":
		// 		break Menu
		// 	default:
		// 		fmt.Println("Invalid menu")
		// 	}
		// }
	}

}

func createAccount(vault *account.VaultWithDb) {

	login := prompData([]string{"Login"})
	password := prompData([]string{"Password"})
	url := prompData([]string{"Url"})

	Myaccount, err := account.NewAccount(login, password, url)
	if err != nil {
		return
	}

	vault.AddAccount(*Myaccount)

}

func findAccountByUrl(vault *account.VaultWithDb) {

	url := prompData([]string{"Find user url & name "})
	accounts := vault.FindAccounts(url, func(acc account.Account, str string) bool {
		return strings.Contains(acc.Url, str)
	})

	for _, account := range accounts {
		account.Output()
	}

}
func findAccountByLogin(vault *account.VaultWithDb) {

	login := prompData([]string{"Find user url & name "})
	accounts := vault.FindAccounts(login, func(acc account.Account, str string) bool {
		return strings.Contains(acc.Login, str)
	})

	for _, account := range accounts {
		account.Output()
	}

}

func deleteAccount(vault *account.VaultWithDb) {
	url := prompData([]string{"Delete by url"})
	isDelete := vault.DeleteAccount(url)

	if isDelete {
		outuput.PrintError("Deleted")
	} else {
		outuput.PrintError("Don't find url!")
	}
}

func prompData(prompt ...any) string {
	for i, line := range prompt {
		if i == len(prompt)-1 {
			fmt.Printf("%v: ", line)
		} else {
			fmt.Println(line)
		}
	}

	var res string
	fmt.Scanln(&res)
	return res
}
