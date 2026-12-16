package models

import (
	"github.com/metadata-driven/mdd"
)

type User struct{ mdd.Object } // mdd:generated

var _ = mdd.RegisterModel[User](Meta, "user") // mdd:generated

func (ctx *Context) Users() *mdd.Set[User] { return mdd.NewSet[User](ctx) } // mdd:generated

func (u *User) Context() *Context       { return mdd.Ctx[Context](u) }              // mdd:generated
func (u *User) ID() uint64              { return mdd.ID(u) }                        // mdd:generated
func (u *User) Login() string           { return mdd.Attr[string](u, "login") }     // mdd:generated
func (u *User) Country() *Country       { return mdd.Attr[*Country](u, "country") } // mdd:generated
func (u *User) Orders() *mdd.Set[Order] { return mdd.AttrSet[Order](u, "orders") }  // mdd:generated

func (u *User) SetLogin(v string) *User     { return mdd.SetAttr(u, "login", v) }   // mdd:generated
func (u *User) SetCountry(v *Country) *User { return mdd.SetAttr(u, "country", v) } // mdd:generated
