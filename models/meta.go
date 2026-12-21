// MDD (Metadata-Driven Development) bindings for meta.yaml.
// modelgen updates declarations marked with mdd:generated.
// https://github.com/metadata-driven/mdd

package models

import (
	_ "embed"

	"github.com/metadata-driven/mdd/meta"
)

//go:embed meta.yaml
var mddMetaYAML []byte // mdd:generated

var Meta = meta.MustParseYAML(mddMetaYAML).Bind(&Models, &Enums, &Domains, &Sources) // mdd:generated

var Models struct {
	User struct {
		meta.Model
		Created              meta.Attribute
		Active               meta.Attribute
		Login                meta.Attribute
		DisplayName          meta.Attribute
		Country              meta.Attribute
		Language             meta.Attribute
		Membership           meta.Attribute
		FavoriteDestinations meta.Attribute
		Interests            meta.Attribute
		Online               meta.Attribute
		LastSeen             meta.Attribute
		Orders               meta.Attribute
		ReadyToShip          meta.Attribute
		ID                   meta.Attribute
	}
	Country struct {
		meta.Model
		Code     meta.Attribute
		Title    meta.Attribute
		Icon     meta.Attribute
		Currency meta.Attribute
		ID       meta.Attribute
	}
	Currency struct {
		meta.Model
		Code      meta.Attribute
		Title     meta.Attribute
		Symbol    meta.Attribute
		Countries meta.Attribute
		ID        meta.Attribute
	}
	Order struct {
		meta.Model
		Created              meta.Attribute
		Updated              meta.Attribute
		User                 meta.Attribute
		MembershipAtPurchase meta.Attribute
		Book                 meta.Attribute
		Language             meta.Attribute
		Copies               meta.Attribute
		Status               meta.Attribute
		Currency             meta.Attribute
		Amount               meta.Attribute
		PaymentMethod        meta.Attribute
		Invoice              meta.Attribute
		InvoiceSha256        meta.Attribute
		Services             meta.Attribute
		Instructions         meta.Attribute
		Parcel               meta.Attribute
		ID                   meta.Attribute
	}
	PaymentMethod struct {
		meta.Model
		Title meta.Attribute
		ID    meta.Attribute
	}
} // mdd:generated

var Enums struct {
	Language struct {
		meta.Enum
		EN meta.EnumItem
		FR meta.EnumItem
		RU meta.EnumItem
	}
	User struct {
		Membership struct {
			meta.Enum
			Standard meta.EnumItem
			Club     meta.EnumItem
		}
	}
	Order struct {
		Status struct {
			meta.Enum
			Draft   meta.EnumItem
			Paid    meta.EnumItem
			Shipped meta.EnumItem
		}
		Services struct {
			meta.Enum
			Postage    meta.EnumItem
			GiftWrap   meta.EnumItem
			SignedCopy meta.EnumItem
		}
	}
} // mdd:generated

var Domains struct {
	Accounts meta.Domain
	Sales    meta.Domain
	Shipping meta.Domain
} // mdd:generated

var Sources struct {
	Shop      meta.Source
	Activity  meta.Source
	Documents meta.Source
} // mdd:generated
