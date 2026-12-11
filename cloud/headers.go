package cloud

import "net/http"

const (
	acceptLegacy = "application/json"
	accept       = "application/vnd.evotor.v2+json;charset=UTF-8"

	contentTypeBulk = "application/vnd.evotor.v2+bulk+json"
)

// Cloud requests carry a Bearer token in Authorization.
func cloudHeaders(token, acceptHeader string) http.Header {
	headers := http.Header{}
	headers.Set("Authorization", "Bearer "+token)
	headers.Set("Accept", acceptHeader)

	return headers
}
