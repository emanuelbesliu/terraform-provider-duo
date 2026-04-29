package resources

import (
	"net/url"

	"github.com/hashicorp/terraform-plugin-framework/types"
)

func setOptionalParam(params url.Values, key string, val types.String) {
	if !val.IsNull() && !val.IsUnknown() && val.ValueString() != "" {
		params.Set(key, val.ValueString())
	}
}
