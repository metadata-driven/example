package models

import (
	"github.com/metadata-driven/mdd"
)

type Order struct{ mdd.Object } // mdd:generated

var _ = mdd.RegisterModel[Order](Meta, "order") // mdd:generated

func (ctx *Context) Orders() *mdd.Set[Order] { return mdd.NewSet[Order](ctx) } // mdd:generated

func (o *Order) Context() *Context    { return mdd.Ctx[Context](o) }                 // mdd:generated
func (o *Order) ID() uint64           { return mdd.ID(o) }                           // mdd:generated
func (o *Order) User() *User          { return mdd.Attr[*User](o, "user") }          // mdd:generated
func (o *Order) Book() string         { return mdd.Attr[string](o, "book") }         // mdd:generated
func (o *Order) Currency() *Currency  { return mdd.Attr[*Currency](o, "currency") }  // mdd:generated
func (o *Order) Amount() float64      { return mdd.Attr[float64](o, "amount") }      // mdd:generated
func (o *Order) Status() mdd.EnumItem { return mdd.Attr[mdd.EnumItem](o, "status") } // mdd:generated

func (o *Order) SetUser(v *User) *Order          { return mdd.SetAttr(o, "user", v) }     // mdd:generated
func (o *Order) SetBook(v string) *Order         { return mdd.SetAttr(o, "book", v) }     // mdd:generated
func (o *Order) SetCurrency(v *Currency) *Order  { return mdd.SetAttr(o, "currency", v) } // mdd:generated
func (o *Order) SetAmount(v float64) *Order      { return mdd.SetAttr(o, "amount", v) }   // mdd:generated
func (o *Order) SetStatus(v mdd.EnumItem) *Order { return mdd.SetAttr(o, "status", v) }   // mdd:generated

// OnCommit checks paid orders before the transaction commits.
func (o *Order) OnCommit() {
	if o.Status() == Enums.Order.Status.Paid && (o.Currency() == nil || o.Amount() <= 0) {
		panic("a paid order needs a currency and a positive amount")
	}
}
