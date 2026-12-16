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
	Currency struct {
		meta.Model
		Code meta.Attribute
		ID   meta.Attribute
	}
	Country struct {
		meta.Model
		Name     meta.Attribute
		Currency meta.Attribute
		ID       meta.Attribute
	}
	User struct {
		meta.Model
		Login   meta.Attribute
		Country meta.Attribute
		Orders  meta.Attribute
		ID      meta.Attribute
	}
	Order struct {
		meta.Model
		User     meta.Attribute
		Book     meta.Attribute
		Currency meta.Attribute
		Amount   meta.Attribute
		Status   meta.Attribute
		ID       meta.Attribute
	}
} // mdd:generated

var Enums struct {
	Order struct {
		Status struct {
			meta.Enum
			Draft meta.EnumItem
			Paid  meta.EnumItem
		}
	}
} // mdd:generated

var Domains struct{} // mdd:generated

var Sources struct {
	Shop meta.Source
} // mdd:generated
