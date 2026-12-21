package models

import (
	"github.com/metadata-driven/mdd"
)

type PaymentMethod struct{ mdd.Object } // mdd:generated

var _ = mdd.RegisterModel[PaymentMethod](Meta, "payment_method") // mdd:generated

func (ctx *Context) PaymentMethods() *mdd.Set[PaymentMethod]   { return mdd.NewSet[PaymentMethod](ctx) } // mdd:generated
func (ctx *Context) PaymentMethodCard() *PaymentMethod         { return ctx.PaymentMethods().Get(1) }    // mdd:generated
func (ctx *Context) PaymentMethodCash() *PaymentMethod         { return ctx.PaymentMethods().Get(2) }    // mdd:generated
func (ctx *Context) PaymentMethodBankTransfer() *PaymentMethod { return ctx.PaymentMethods().Get(3) }    // mdd:generated

func (p *PaymentMethod) Context() *Context { return mdd.Ctx[Context](p) }          // mdd:generated
func (p *PaymentMethod) ID() int64         { return mdd.ID(p) }                    // mdd:generated
func (p *PaymentMethod) Title() string     { return mdd.Attr[string](p, "title") } // mdd:generated

func (p *PaymentMethod) SetTitle(v string) *PaymentMethod { return mdd.SetAttr(p, "title", v) } // mdd:generated
