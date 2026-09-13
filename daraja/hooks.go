package daraja

import (
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	jsoniter "github.com/json-iterator/go"

	"github.com/SirWaithaka/gorequest"
)

// HTTPClient creates an instance of http.Client configured
// for daraja service.
func HTTPClient(client *http.Client) gorequest.Hook {
	return gorequest.Hook{
		Name: "daraja.HTTPClient",
		Fn: func(r *gorequest.Request) {
			if client == nil {
				client = &http.Client{Timeout: 30 * time.Second}
			}

			r.Config.HTTPClient = client
		}}
}

type errResponse ErrorResponse

func (r errResponse) Error() string {
	return fmt.Sprintf("<%s> %s", r.ErrorCode, r.ErrorMessage)
}

// ResponseDecoder parse the http.Response body into the property
// gorequest.gorequest.Data, if the status code is successful
// Otherwise for failed requests, it will parse the error response
// into the property gorequest.gorequest.Error
var ResponseDecoder = gorequest.Hook{
	Name: "daraja.ResponseDecoder",
	Fn: func(r *gorequest.Request) {

		//avoiding nil-pointer dereference error , gracefully execute during decoding of ResponseDecoder
		if r.Error != nil || r.Response == nil || r.Response.StatusCode == http.StatusNoContent {
			return
		}
		// response formats for non-200 status codes follow the same format
		if r.Response.StatusCode != http.StatusOK {
			if !strings.Contains(r.Response.Header.Get("Content-Type"), "application/json") {

				var bodyStr string

				if r.Response.Body != nil {
					bodyBytes, _ := io.ReadAll(r.Response.Body)
					bodyStr = string(bodyBytes)
				}
				r.Error = fmt.Errorf("daraja returned a HTML page (status %d): %s", r.Response.StatusCode, bodyStr)
				return
			}
			response := &errResponse{}
			if err := jsoniter.NewDecoder(r.Response.Body).Decode(response); err != nil {
				r.Error = err
				return
			}
			r.Error = response
			return
		}

		if err := jsoniter.NewDecoder(r.Response.Body).Decode(r.Data); err != nil {
			r.Error = err
			return
		}
	},
}

func Authenticate(reqFn AuthenticationRequestFunc) gorequest.Hook {

	cache := NewCache[string]()

	return gorequest.Hook{
		Name: "daraja.Authenticate",
		Fn: func(r *gorequest.Request) {
			// make request to authenticate if token cache is empty
			if cache.Get() == "" {
				req, out := reqFn()
				req.WithContext(r.Context())
				req.Config.Logger = r.Config.Logger
				// make request
				if err := req.Send(); err != nil {
					r.Error = err
					return
				}

				//set token ttl in cache to 3600 seconds,
				expiryTimeInt, err := strconv.Atoi(out.ExpiresIn)
				if err != nil {
					r.Error = fmt.Errorf("daraja parse expires in %q: %w", out.ExpiresIn, err)
					return
				}

				expiryTime := time.Duration(expiryTimeInt) * time.Second

				// if authentication request was successful, save token to cache
				cache.Set(out.AccessToken, time.Now().Add(expiryTime-time.Minute))
			}

			// add access token to request authorization header
			r.Request.Header.Add("Authorization", fmt.Sprintf("Bearer %s", cache.Get()))

		}}
}
