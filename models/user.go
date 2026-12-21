package models

import (
	"time"

	"github.com/metadata-driven/mdd"
)

type User struct{ mdd.Object } // mdd:generated

var _ = mdd.RegisterModel[User](Meta, "user") // mdd:generated

func (ctx *Context) Users() *mdd.Set[User] { return mdd.NewSet[User](ctx) } // mdd:generated

func (u *User) Context() *Context        { return mdd.Ctx[Context](u) }                     // mdd:generated
func (u *User) ID() int64                { return mdd.ID(u) }                               // mdd:generated
func (u *User) Created() time.Time       { return mdd.Attr[time.Time](u, "created") }       // mdd:generated
func (u *User) Active() bool             { return mdd.Attr[bool](u, "active") }             // mdd:generated
func (u *User) Login() string            { return mdd.Attr[string](u, "login") }            // mdd:generated
func (u *User) DisplayName() string      { return mdd.Attr[string](u, "display_name") }     // mdd:generated
func (u *User) Country() *Country        { return mdd.Attr[*Country](u, "country") }        // mdd:generated
func (u *User) Language() mdd.EnumItem   { return mdd.Attr[mdd.EnumItem](u, "language") }   // mdd:generated
func (u *User) Membership() mdd.EnumItem { return mdd.Attr[mdd.EnumItem](u, "membership") } // mdd:generated
func (u *User) FavoriteDestinations() []*Country {
	return mdd.Attr[[]*Country](u, "favorite_destinations")
}                                            // mdd:generated
func (u *User) Interests() []string          { return mdd.Attr[[]string](u, "interests") }     // mdd:generated
func (u *User) Online() bool                 { return mdd.Attr[bool](u, "online") }            // mdd:generated
func (u *User) LastSeen() time.Time          { return mdd.Attr[time.Time](u, "last_seen") }    // mdd:generated
func (u *User) Orders() *mdd.Set[Order]      { return mdd.AttrSet[Order](u, "orders") }        // mdd:generated
func (u *User) ReadyToShip() *mdd.Set[Order] { return mdd.AttrSet[Order](u, "ready_to_ship") } // mdd:generated

func (u *User) SetCreated(v time.Time) *User       { return mdd.SetAttr(u, "created", v) }      // mdd:generated
func (u *User) SetActive(v bool) *User             { return mdd.SetAttr(u, "active", v) }       // mdd:generated
func (u *User) SetLogin(v string) *User            { return mdd.SetAttr(u, "login", v) }        // mdd:generated
func (u *User) SetDisplayName(v string) *User      { return mdd.SetAttr(u, "display_name", v) } // mdd:generated
func (u *User) SetCountry(v *Country) *User        { return mdd.SetAttr(u, "country", v) }      // mdd:generated
func (u *User) SetLanguage(v mdd.EnumItem) *User   { return mdd.SetAttr(u, "language", v) }     // mdd:generated
func (u *User) SetMembership(v mdd.EnumItem) *User { return mdd.SetAttr(u, "membership", v) }   // mdd:generated
func (u *User) SetFavoriteDestinations(v []*Country) *User {
	return mdd.SetAttr(u, "favorite_destinations", v)
}                                             // mdd:generated
func (u *User) SetInterests(v []string) *User { return mdd.SetAttr(u, "interests", v) } // mdd:generated
func (u *User) SetOnline(v bool) *User        { return mdd.SetAttr(u, "online", v) }    // mdd:generated
func (u *User) SetLastSeen(v time.Time) *User { return mdd.SetAttr(u, "last_seen", v) } // mdd:generated

// NewOrder starts with the reader's preferred language and local currency.
func (u *User) NewOrder(book string, total float64) *Order {
	return u.Context().Orders().Add().
		SetUser(u).
		SetBook(book).
		SetLanguage(u.Language()).
		SetCurrency(u.Country().Currency()).
		SetAmount(total)
}
