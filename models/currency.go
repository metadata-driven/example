package models

import (
	"github.com/metadata-driven/mdd"
)

type Currency struct{ mdd.Object } // mdd:generated

var _ = mdd.RegisterModel[Currency](Meta, "currency") // mdd:generated

func (ctx *Context) Currencies() *mdd.Set[Currency] { return mdd.NewSet[Currency](ctx) } // mdd:generated
func (ctx *Context) CurrencyEUR() *Currency         { return ctx.Currencies().Get(1) }   // mdd:generated
func (ctx *Context) CurrencyGBP() *Currency         { return ctx.Currencies().Get(2) }   // mdd:generated

func (c *Currency) Context() *Context { return mdd.Ctx[Context](c) }         // mdd:generated
func (c *Currency) ID() uint64        { return mdd.ID(c) }                   // mdd:generated
func (c *Currency) Code() string      { return mdd.Attr[string](c, "code") } // mdd:generated

func (c *Currency) SetCode(v string) *Currency { return mdd.SetAttr(c, "code", v) } // mdd:generated
