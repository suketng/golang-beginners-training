//3. Develop a wallet system. Each wallet is identified by phone number.
//The minimum balance in a wallet must be 100.
//credit and debit in multiples of 100s.
//Provide a function to list all the wallets based on supplied condition.
//Use Maps instead of Slice to store the wallets.

package main

import "fmt"

type wallet struct {
	phoneNumber int
	balance     int
	name        string
}

func addWallet(wallets map[int]wallet, wallet1 wallet) map[int]wallet {

	var newWallet = map[int]wallet{}
	for k, v := range wallets {
		newWallet[k] = v
	}
	newWallet[wallet1.phoneNumber] = wallet1

	return newWallet
}

func main() {

	wallets := make(map[int]wallet)
	wallets = addWallet(wallets, wallet{phoneNumber: 1234567890, balance: 100, name: "John"})
	//wallets = addWallet(wallets, wallet{phoneNumber: 5678912345, balance: 500, name: "Mary"})
	wallets = addWallet(wallets, wallet{phoneNumber: 1234567891, balance: 100, name: "Mary"})
	fmt.Println(wallets)
}
