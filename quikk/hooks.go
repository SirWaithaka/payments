package quikk

import (
	"errors"
	"fmt"
	"net/http"
	"time"

	jsoniter "github.com/json-iterator/go"

	"github.com/SirWaithaka/gorequest"
)

// Sign is a build hook that generates a signature for the request
func Sign(key, secret string) gorequest.Hook {
	return gorequest.Hook{Name: "quikk.SignRequest", Fn: func(r *gorequest.Request) {
		// get the current time and sign it
		now := time.Now().UTC().Format(time.RFC1123)
		signature := signer([]byte(now), []byte(secret))

		// build the authorization header
		authorization := fmt.Sprintf(`keyId=%q,algorithm="hmac-sha256",headers="date",signature=%q`, key, signature)

		r.Request.Header.Set("Date", now)
		r.Request.Header.Set("Authorization", authorization)

	}}
}

type errorResponse ErrorResponse

func (r errorResponse) Error() string {
	return fmt.Sprintf("<%s> %s", r.Errors[0].Status, r.Errors[0].Title)
}

// ResponseDecoder decodes the response body into the Data field of gorequest.Request if the status code
// is 200. Otherwise, it decodes into the ErrorResponse model
var ResponseDecoder = gorequest.Hook{
	Name: "quikk.ResponseDecoder",
	Fn: func(r *gorequest.Request) {

		if r.Error != nil || r.Response == nil || r.Response.StatusCode == http.StatusNoContent {
			return
		}
		// response formats for non-200 status codes follow the same format
		if r.Response.StatusCode != http.StatusOK {
			statusError := fmt.Errorf("status code: %d", r.Response.StatusCode)

			response := &errorResponse{}
			if err := jsoniter.NewDecoder(r.Response.Body).Decode(response); err != nil {
				r.Error = errors.Join(statusError, errors.New("failed to decode response"), err)
				return
			}
			r.Error = errors.Join(statusError, response)
			return
		}

		// decode into Data field of r if status is 200
		if err := jsoniter.NewDecoder(r.Response.Body).Decode(r.Data); err != nil {
			r.Error = err
		}
	},
}
