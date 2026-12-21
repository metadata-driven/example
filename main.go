package main

import (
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

	err = app.Execute(nil, func(c *models.Context) {
		c.CreateSampleOrders()
	})
	if err != nil {
		return err
	}
	return app.ExecuteReadOnly(nil, func(c *models.Context) {
		c.PrintReport()
	})
}
