package models

import (
	"github.com/metadata-driven/mdd"
)

type Currency struct{ mdd.Object } // mdd:generated

var _ = mdd.RegisterModel[Currency](Meta, "currency") // mdd:generated

func (ctx *Context) Currencies() *mdd.Set[Currency] { return mdd.NewSet[Currency](ctx) } // mdd:generated
func (ctx *Context) CurrencyUSD() *Currency         { return ctx.Currencies().Get(1) }   // mdd:generated
func (ctx *Context) CurrencyEUR() *Currency         { return ctx.Currencies().Get(2) }   // mdd:generated
func (ctx *Context) CurrencyGBP() *Currency         { return ctx.Currencies().Get(3) }   // mdd:generated

func (c *Currency) Context() *Context            { return mdd.Ctx[Context](c) }                  // mdd:generated
func (c *Currency) ID() int64                    { return mdd.ID(c) }                            // mdd:generated
func (c *Currency) Code() string                 { return mdd.Attr[string](c, "code") }          // mdd:generated
func (c *Currency) Title() string                { return mdd.Attr[string](c, "title") }         // mdd:generated
func (c *Currency) Symbol() string               { return mdd.Attr[string](c, "symbol") }        // mdd:generated
func (c *Currency) Countries() *mdd.Set[Country] { return mdd.AttrSet[Country](c, "countries") } // mdd:generated

func (c *Currency) SetCode(v string) *Currency   { return mdd.SetAttr(c, "code", v) }   // mdd:generated
func (c *Currency) SetTitle(v string) *Currency  { return mdd.SetAttr(c, "title", v) }  // mdd:generated
func (c *Currency) SetSymbol(v string) *Currency { return mdd.SetAttr(c, "symbol", v) } // mdd:generated
