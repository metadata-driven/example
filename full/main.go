package main

import (
	_ "embed"
	"fmt"
	"log"

	"github.com/metadata-driven/mdd"
	"github.com/metadata-driven/mdd/meta"
)

//go:embed meta.yaml
var config []byte

type App struct{ mdd.Application[mdd.Context] }

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	cfg, err := meta.ParseYAML(config)
	if err != nil {
		return err
	}
	app, err := mdd.NewApp[App](cfg)
	if err != nil {
		return err
	}
	defer app.Close()

	return app.ExecuteReadOnly(nil, printShippingList)
}

func printShippingList(ctx *mdd.Context) {
	fmt.Printf("%s · %s\n", ctx.Meta().Title(), ctx.Meta().Vars()["report_title"])

	users := ctx.NewSet("users").Query("where(active=true) order(country.name, login)")
	for user := range users.All() {
		for order := range user.NewAttrSet("ready_to_ship").All() {
			fmt.Printf("\n%s %s · %s\n", user.Icon(), user, user.Description())
			amount := mdd.Attr[float64](order, "amount")
			fmt.Printf("  %s  × %d  ·  %.2f %s\n", order, order.Get("copies"), amount, order.Attr("amount").Unit())
			for _, service := range mdd.Attr[[]mdd.EnumItem](order, "services") {
				fmt.Printf("  • %s\n", service.Title())
			}
			if note := mdd.Attr[string](order, "instructions"); note != "" {
				fmt.Printf("  %s\n", note)
			}
		}
	}
}
