package trackingattempts

import "strings"

var keySeparators = strings.NewReplacer("_", "", "-", "", ".", "")

// OmitCredentials also removes copies of the actual transport or identity credential
// when the sender included one under an unrelated property name.
func (r *Request) OmitCredentials(values ...string) {
	var pairs []string
	for _, v := range values {
		if v != "" {
			pairs = append(pairs, v, "[redacted]")
		}
	}
	if len(pairs) > 0 {
		r.omit = strings.NewReplacer(pairs...)
	}
}

func (r *Request) clean(value string) string {
	if r.omit != nil {
		return r.omit.Replace(value)
	}
	return value
}

func (r *Request) redactTracking(value any) any {
	switch v := value.(type) {
	case map[string]any:
		for key, child := range v {
			name := strings.ToLower(keySeparators.Replace(key))
			switch {
			case r.clean(key) != key:
				delete(v, key)
			case strings.HasSuffix(name, "token"), strings.HasSuffix(name, "password"), strings.HasSuffix(name, "secret"),
				strings.HasSuffix(name, "authorization"), strings.HasSuffix(name, "credential"), strings.HasSuffix(name, "credentials"),
				strings.HasSuffix(name, "apikey"), strings.HasSuffix(name, "collectkey"), strings.HasSuffix(name, "cookie"),
				name == "privatekey", name == "passphrase":
				delete(v, key)
			default:
				v[key] = r.redactTracking(child)
			}
		}
	case []any:
		for i, child := range v {
			v[i] = r.redactTracking(child)
		}
	case string:
		return r.clean(v)
	}
	return value
}
