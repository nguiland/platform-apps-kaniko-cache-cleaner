package urlutils

import (
	"net/url"
	"strconv"
	"strings"

	"github.com/nguiland/go-libs-commons/stringutils"
)

func Escape(value string) string {
	return url.PathEscape(value)
}

func IsValidBaseURL(baseURL *url.URL) bool {
	if baseURL == nil {
		return false
	}

	if strings.HasSuffix(baseURL.Host, ":") {
		return false
	}

	if port := baseURL.Port(); port != "" {
		portNumber, err := strconv.ParseUint(port, 10, 16)
		if err != nil || portNumber == 0 {
			return false
		}
	}

	return stringutils.IsNotEmpty(baseURL.Hostname()) &&
		(baseURL.Scheme == "http" || baseURL.Scheme == "https") &&
		baseURL.User == nil &&
		(stringutils.IsEmpty(baseURL.Path) || baseURL.Path == "/") &&
		stringutils.IsEmpty(baseURL.RawQuery) &&
		!baseURL.ForceQuery &&
		stringutils.IsEmpty(baseURL.Fragment)
}
