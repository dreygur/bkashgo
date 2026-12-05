package main

import (
	"fmt"
	"os"

	"github.com/dreygur/bkashgo/v2"
	"github.com/dreygur/bkashgo/v2/models"
)

var (
	username    = os.Getenv("BKASH_USERNAME")
	password    = os.Getenv("BKASH_PASSWORD")
	appKey      = os.Getenv("BKASH_APP_KEY")
	appSecret   = os.Getenv("BKASH_APP_SECRET")
	isLiveStore = false
)

func main() {
	bkash := bkashgo.GetBkash(username, password, appKey, appSecret, isLiveStore).Debug(true)
	token, err := bkash.GetToken()
	if err != nil {
		panic(err)
	}
	fmt.Println(token)

	refreshToken, err := bkash.RefreshToken(&models.TokenRequest{RefreshToken: token.RefreshToken})
	if err != nil {
		panic(err)
	}
	fmt.Println(refreshToken)
}
