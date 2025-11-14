package account

import (
	"encoding/json"
	"go-demo-password/encrypter"
	"strings"
	"time"

	"github.com/fatih/color"
)

type ByteReader interface {
	Read() ([]byte, error)
}

type ByteWrite interface {
	Write([]byte)
}

type Db interface {
	ByteReader
	ByteWrite
}

type Vault struct {
	Accounts []Account `json:"accounts"`
	UpdateAt time.Time `json:"updateAt"`
}

type VaultWithDb struct {
	Vault
	db  Db
	enc encrypter.Encrypter
}

func (vault *Vault) ToBytes() ([]byte, error) {
	file, err := json.Marshal(vault)
	if err != nil {
		return nil, err
	}
	return file, nil
}

func NewVault(db Db, enc encrypter.Encrypter) *VaultWithDb {
	file, err := db.Read()
	if err != nil {
		return &VaultWithDb{
			Vault: Vault{
				Accounts: []Account{},
				UpdateAt: time.Now(),
			},
			db:  db,
			enc: enc,
		}
	}

	data := enc.Decrypt(file)
	var vault Vault
	err = json.Unmarshal(data, &vault)
	color.Green("Find %d accound", len(vault.Accounts))
	if err != nil {
		color.Red(err.Error())
		return &VaultWithDb{
			Vault: Vault{
				Accounts: []Account{},
				UpdateAt: time.Now(),
			},
			db:  db,
			enc: enc,
		}
	}

	return &VaultWithDb{
		Vault: vault,
		db:    db,
		enc:   enc,
	}

}

func (vault *VaultWithDb) AddAccount(account Account) {

	vault.Accounts = append(vault.Accounts, account)
	vault.save()
}

func (valut *VaultWithDb) FindAccounts(str string, checker func(Account, string) bool) []Account {
	var accounts []Account
	for _, account := range valut.Accounts {
		isMatched := checker(account, str)
		if isMatched {
			accounts = append(accounts, account)
		}
	}

	return accounts
}

func (vault *VaultWithDb) DeleteAccount(url string) bool {

	var accounts []Account
	isDelete := false

	for _, account := range vault.Accounts {
		isMatched := strings.Contains(account.Url, url)
		if !isMatched {
			accounts = append(accounts, account)
			continue
		}
		isDelete = true
	}
	vault.Accounts = accounts
	vault.save()
	return isDelete

}

func (vault *VaultWithDb) save() {
	vault.UpdateAt = time.Now()
	data, err := vault.ToBytes()
	encData := vault.enc.Encrypt(data)
	if err != nil {
		color.Red(err.Error())
	}
	vault.db.Write(encData)
}
