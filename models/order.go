package models

import (
	"crypto/sha256"
	"fmt"
	"time"

	"github.com/metadata-driven/mdd"
)

type Order struct{ mdd.Object } // mdd:generated

var _ = mdd.RegisterModel[Order](Meta, "order") // mdd:generated

func (ctx *Context) Orders() *mdd.Set[Order] { return mdd.NewSet[Order](ctx) } // mdd:generated

func (o *Order) Context() *Context  { return mdd.Ctx[Context](o) }               // mdd:generated
func (o *Order) ID() int64          { return mdd.ID(o) }                         // mdd:generated
func (o *Order) Created() time.Time { return mdd.Attr[time.Time](o, "created") } // mdd:generated
func (o *Order) Updated() time.Time { return mdd.Attr[time.Time](o, "updated") } // mdd:generated
func (o *Order) User() *User        { return mdd.Attr[*User](o, "user") }        // mdd:generated
func (o *Order) MembershipAtPurchase() mdd.EnumItem {
	return mdd.Attr[mdd.EnumItem](o, "membership_at_purchase")
}                                              // mdd:generated
func (o *Order) Book() string                  { return mdd.Attr[string](o, "book") }                   // mdd:generated
func (o *Order) Language() mdd.EnumItem        { return mdd.Attr[mdd.EnumItem](o, "language") }         // mdd:generated
func (o *Order) Copies() int64                 { return mdd.Attr[int64](o, "copies") }                  // mdd:generated
func (o *Order) Status() mdd.EnumItem          { return mdd.Attr[mdd.EnumItem](o, "status") }           // mdd:generated
func (o *Order) Currency() *Currency           { return mdd.Attr[*Currency](o, "currency") }            // mdd:generated
func (o *Order) Amount() float64               { return mdd.Attr[float64](o, "amount") }                // mdd:generated
func (o *Order) PaymentMethod() *PaymentMethod { return mdd.Attr[*PaymentMethod](o, "payment_method") } // mdd:generated
func (o *Order) Invoice() mdd.File             { return mdd.Attr[mdd.File](o, "invoice") }              // mdd:generated
func (o *Order) InvoiceSha256() []byte         { return mdd.Attr[[]byte](o, "invoice_sha256") }         // mdd:generated
func (o *Order) Services() []mdd.EnumItem      { return mdd.Attr[[]mdd.EnumItem](o, "services") }       // mdd:generated
func (o *Order) Instructions() string          { return mdd.Attr[string](o, "instructions") }           // mdd:generated
func (o *Order) Parcel() any                   { return mdd.Attr[any](o, "parcel") }                    // mdd:generated

func (o *Order) SetCreated(v time.Time) *Order { return mdd.SetAttr(o, "created", v) } // mdd:generated
func (o *Order) SetUpdated(v time.Time) *Order { return mdd.SetAttr(o, "updated", v) } // mdd:generated
func (o *Order) SetUser(v *User) *Order        { return mdd.SetAttr(o, "user", v) }    // mdd:generated
func (o *Order) SetMembershipAtPurchase(v mdd.EnumItem) *Order {
	return mdd.SetAttr(o, "membership_at_purchase", v)
}                                                         // mdd:generated
func (o *Order) SetBook(v string) *Order                  { return mdd.SetAttr(o, "book", v) }           // mdd:generated
func (o *Order) SetLanguage(v mdd.EnumItem) *Order        { return mdd.SetAttr(o, "language", v) }       // mdd:generated
func (o *Order) SetCopies(v int64) *Order                 { return mdd.SetAttr(o, "copies", v) }         // mdd:generated
func (o *Order) SetStatus(v mdd.EnumItem) *Order          { return mdd.SetAttr(o, "status", v) }         // mdd:generated
func (o *Order) SetCurrency(v *Currency) *Order           { return mdd.SetAttr(o, "currency", v) }       // mdd:generated
func (o *Order) SetAmount(v float64) *Order               { return mdd.SetAttr(o, "amount", v) }         // mdd:generated
func (o *Order) SetPaymentMethod(v *PaymentMethod) *Order { return mdd.SetAttr(o, "payment_method", v) } // mdd:generated
func (o *Order) SetInvoice(v any) *Order                  { return mdd.SetAttr(o, "invoice", v) }        // mdd:generated
func (o *Order) SetInvoiceSha256(v []byte) *Order         { return mdd.SetAttr(o, "invoice_sha256", v) } // mdd:generated
func (o *Order) SetServices(v []mdd.EnumItem) *Order      { return mdd.SetAttr(o, "services", v) }       // mdd:generated
func (o *Order) SetInstructions(v string) *Order          { return mdd.SetAttr(o, "instructions", v) }   // mdd:generated
func (o *Order) SetParcel(v any) *Order                   { return mdd.SetAttr(o, "parcel", v) }         // mdd:generated

// OnCommit validates paid orders and issues an invoice when the status becomes paid.
func (o *Order) OnCommit() {
	if o.Status() != Enums.Order.Status.Paid {
		return
	}
	if o.PaymentMethod() == nil {
		panic("a paid order needs a payment method")
	}
	if o.Currency() == nil || o.Amount() <= 0 {
		panic("a paid order needs a currency and a positive amount")
	}
	if _, changed := o.Changed("status"); changed {
		o.SetMembershipAtPurchase(o.User().Membership())
		invoice := fmt.Sprintf("%s\n%s\nPaid %.2f %s\nPayment method: %s\n",
			Meta.Title(), o, o.Amount(), o.Currency().Code(), o.PaymentMethod())
		sum := sha256.Sum256([]byte(invoice))
		o.SetInvoice(invoice).SetInvoiceSha256(sum[:])
	}
}
