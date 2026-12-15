package provider

import (
	"context"
	"regexp"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const maskedSecret = "****"

var (
	// user:password@host in the user information of a URL
	maskUserInfo = regexp.MustCompile(`(://[^/:@\s]*:)[^@/\s]*(@)`)
	// password=value as a URL parameter (?password=..., &password=...) or a JDBC style property (;password=...)
	maskPassword = regexp.MustCompile(`(?i)((?:(?:^|[?&;,\s])\s*(?:password|passwd|pwd|client_secret|access_token|refresh_token|auth_token|api_key|apikey|api-key|accountkey|sharedaccesskey)` +
		`|[?&;]\s*(?:token|secret|sig))\s*=\s*)("[^"]*"|'[^']*'|\{[^}]*}|[^&;\s]+)`)
)

// maskCredentials gives the form under which KCM returns a value that embeds credentials: the password of the user
// information of a URL and the value of a password parameter are replaced by ****.
func maskCredentials(value string) string {
	// the parameters first: an @ in a password is not the end of the user information
	return maskUserInfoOf(maskPassword.ReplaceAllString(value, "${1}"+maskedSecret))
}

// keepMaskedValues: a value of a map attribute (other_configs) that KCM returns with its credentials masked, as
// masked form of the value of the state, keeps the value of the state (otherwise the plan would show a difference at
// every run).
func keepMaskedValues(ctx context.Context, fields []field, state getter, spec map[string]interface{}) {
	for _, f := range fields {
		if f.kind != stringMapField || f.attr != "other_configs" {
			continue
		}
		read, ok := getPath(spec, f.path)
		items, isMap := read.(map[string]interface{})
		if !ok || !isMap {
			continue
		}
		var declared types.Map
		state.GetAttribute(ctx, path.Root(f.attr), &declared)
		if declared.IsNull() || declared.IsUnknown() {
			continue
		}
		for key, element := range declared.Elements() {
			s, isString := element.(types.String)
			if !isString || s.IsNull() || s.IsUnknown() {
				continue
			}
			got, present := items[key]
			if present && text(got) != s.ValueString() && text(got) == maskCredentials(s.ValueString()) {
				items[key] = s.ValueString()
			}
		}
	}
}

func maskUserInfoOf(value string) string {
	return maskUserInfo.ReplaceAllString(value, "${1}"+maskedSecret+"${2}")
}
