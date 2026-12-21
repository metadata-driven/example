package models

import (
	"github.com/metadata-driven/mdd"
)

type Country struct{ mdd.Object } // mdd:generated

var _ = mdd.RegisterModel[Country](Meta, "country") // mdd:generated

func (ctx *Context) Countries() *mdd.Set[Country] { return mdd.NewSet[Country](ctx) } // mdd:generated
func (ctx *Context) CountryUSA() *Country         { return ctx.Countries().Get(1) }   // mdd:generated
func (ctx *Context) CountryUK() *Country          { return ctx.Countries().Get(2) }   // mdd:generated
func (ctx *Context) CountryFrance() *Country      { return ctx.Countries().Get(3) }   // mdd:generated

func (c *Country) Context() *Context   { return mdd.Ctx[Context](c) }                // mdd:generated
func (c *Country) ID() int64           { return mdd.ID(c) }                          // mdd:generated
func (c *Country) Code() string        { return mdd.Attr[string](c, "code") }        // mdd:generated
func (c *Country) Title() string       { return mdd.Attr[string](c, "title") }       // mdd:generated
func (c *Country) Icon() string        { return mdd.Attr[string](c, "icon") }        // mdd:generated
func (c *Country) Currency() *Currency { return mdd.Attr[*Currency](c, "currency") } // mdd:generated

func (c *Country) SetCode(v string) *Country        { return mdd.SetAttr(c, "code", v) }     // mdd:generated
func (c *Country) SetTitle(v string) *Country       { return mdd.SetAttr(c, "title", v) }    // mdd:generated
func (c *Country) SetIcon(v string) *Country        { return mdd.SetAttr(c, "icon", v) }     // mdd:generated
func (c *Country) SetCurrency(v *Currency) *Country { return mdd.SetAttr(c, "currency", v) } // mdd:generated
