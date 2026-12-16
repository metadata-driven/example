package main

import (
	"fmt"
	"log"

	"github.com/metadata-driven/example/models"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	app, err := models.NewApp()
	if err != nil {
		return err
	}
	defer app.Close()

	if err := app.Execute(nil, createOrders); err != nil {
		return err
	}
	return app.ExecuteReadOnly(nil, printOrders)
}

func createOrders(ctx *models.Context) {
	alice := ctx.Users().FindOrAddBy("login", "alice")
	if !alice.IsNew() {
		// Keep the same orders on later runs with persistent storage.
		return
	}
	alice.SetCountry(ctx.CountryFrance())

	ctx.Orders().Add().
		SetUser(alice).
		SetBook("Paris on Foot").
		SetCurrency(alice.Country().Currency()).
		SetAmount(18.50).
		SetStatus(models.Enums.Order.Status.Paid)

	// Leave the status at its YAML default, draft.
	ctx.Orders().Add().
		SetUser(alice).
		SetBook("London by Rail").
		SetCurrency(ctx.CurrencyGBP()).
		SetAmount(12.00)
}

func printOrders(ctx *models.Context) {
	for user := range ctx.Users().SetOrder("login").All() {
		fmt.Printf("%s · %s\n", user, user.Country())
		for order := range user.Orders().All() {
			fmt.Printf("  %-22s %6.2f %s   %s\n",
				order, order.Amount(), order.Currency(), order.Status().Title())
		}
	}
}
