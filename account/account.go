package account

import (
	"errors"
	"math/rand"
	"net/url"
	"time"

	"github.com/fatih/color"
)

type Account struct {
	Login    string    `json:"login"`
	Password string    `json:"password"`
	Url      string    `json:"url"`
	CreateAt time.Time `json:"createAt"`
	UpdateAt time.Time `json:"updateAt"`
}

var letterRunes = []rune("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ1234567890_!?$")

func NewAccount(login, password, urlString string) (*Account, error) {
	if login == "" {
		return nil, errors.New("INVALID LOGIN")

	}

	_, err := url.ParseRequestURI(urlString)
	if err != nil {
		return nil, errors.New("INVALID URL")

	}

	newacc := &Account{
		Login:    login,
		Password: password,
		Url:      urlString,
		CreateAt: time.Now(),
		UpdateAt: time.Now(),
	}
	if password == "" {
		newacc.generatePassword(32)
	}

	return newacc, nil
}

func (acc *Account) Output() {

	color.Cyan("Login: %s ", acc.Login)
	color.Red("Password: %s", acc.Password)
	color.Green("Url: %s", acc.Url)
}

func (acc *Account) generatePassword(n int) {
	res := make([]rune, n)

	for i := range res {
		res[i] = letterRunes[rand.Intn(len(letterRunes))]
	}
	acc.Password = string(res)

}
