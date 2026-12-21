package models

import (
	"fmt"

	"github.com/metadata-driven/mdd"
)

type Context struct{ mdd.Context } // mdd:generated

func (ctx *Context) App() *App { return mdd.App[App](ctx) } // mdd:generated

// PrintReport reads the committed orders through two queries defined in meta.yaml.
func (ctx *Context) PrintReport() {
	fmt.Println(Meta.Title())
	for user := range ctx.Users().SetOrder("login").All() {
		fmt.Printf("\n%s %s · %s\n", user.Icon(), user, user.Description())
		for order := range user.Orders().All() {
			status := order.Status().Title()
			if method := order.PaymentMethod(); method != nil {
				status += " · " + method.Title()
			}
			fmt.Printf("  %-22s %6.2f %s   %s\n",
				order, order.Amount(), order.Currency().Code(), status)
		}
	}

	fmt.Printf("\n%s\n", Meta.Vars()["report_title"])
	users := ctx.Users().Query("where(active=true) order(country.title, login)")
	for user := range users.All() {
		for order := range user.ReadyToShip().All() {
			fmt.Printf("  %s  × %d  ·  %s, %s\n", order, order.Copies(), user.DisplayName(), user.Country())
			for _, service := range order.Services() {
				fmt.Printf("    • %s\n", service.Title())
			}
			if note := order.Instructions(); note != "" {
				fmt.Printf("    %s\n", note)
			}
		}
	}
}

// CreateSampleOrders adds two orders for each new reader.
func (ctx *Context) CreateSampleOrders() {
	services := Enums.Order.Services

	alice := ctx.Users().FindOrAddBy("login", "alice")
	if alice.IsNew() {
		alice.SetDisplayName("Alice Martin").
			SetCountry(ctx.CountryFrance()).
			SetLanguage(Enums.Language.French).
			SetMembership(Enums.User.Membership.Club).
			SetFavoriteDestinations([]*Country{ctx.CountryUSA(), ctx.CountryUK()}).
			SetInterests([]string{"rail", "walking"})

		alice.NewOrder("Paris on Foot", 18.50).
			SetServices([]mdd.EnumItem{services.Postage, services.GiftWrap}).
			SetInstructions("Include a birthday card.").
			SetParcel(mdd.JSONObject{"weight_g": 320, "size_cm": []int{21, 15, 3}}).
			SetPaymentMethod(ctx.PaymentMethodCard()).
			SetStatus(Enums.Order.Status.Paid)

		// Leave the second order in its default draft state.
		alice.NewOrder("London by Rail", 12.00).
			SetLanguage(Enums.Language.English).
			SetCurrency(ctx.CurrencyGBP())
	}

	sam := ctx.Users().FindOrAddBy("login", "sam")
	if sam.IsNew() {
		sam.SetDisplayName("Sam Doyle").SetCountry(ctx.CountryUSA())

		// Sam will collect the signed copy at the shop.
		sam.NewOrder("Dublin After Dark", 14.00).
			SetServices([]mdd.EnumItem{services.SignedCopy}).
			SetPaymentMethod(ctx.PaymentMethodCash()).
			SetStatus(Enums.Order.Status.Paid)

		sam.NewOrder("Edinburgh Walks", 25.00).
			SetCopies(2).
			SetCurrency(ctx.CurrencyGBP()).
			SetPaymentMethod(ctx.PaymentMethodBankTransfer()).
			SetStatus(Enums.Order.Status.Paid)
	}
}
