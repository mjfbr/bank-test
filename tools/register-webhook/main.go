package main

import (
	"fmt"
	"os"

	webhookSDK "github.com/starkbank/sdk-go/starkbank/webhook"

	"github.com/mjfbr/bank-test/internal/config"
	"github.com/mjfbr/bank-test/internal/starkbank"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("uso: register-webhook https://sua-url/webhook")
		os.Exit(1)
	}
	cfg, err := config.Load()
	if err != nil {
		panic(err)
	}
	user, err := starkbank.NewProjectUser(cfg.Environment, cfg.ProjectID, cfg.PrivateKeyPath)
	if err != nil {
		panic(err)
	}
	wh, sdkErr := webhookSDK.Create(webhookSDK.Webhook{
		Url:           os.Args[1],
		Subscriptions: []string{"invoice"},
	}, user)
	if sdkErr.Errors != nil {
		panic(fmt.Sprintf("%+v", sdkErr.Errors))
	}
	fmt.Printf("webhook criado: id=%s url=%s\n", wh.Id, wh.Url)
}
