package forgejo

import "net/url"

func escape(value string) string {
	return url.PathEscape(value)
}
