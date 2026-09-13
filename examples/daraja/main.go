//go:build ignore

package main

import (
	"context"
	"log"
	"os"
	"time"

	"github.com/SirWaithaka/gorequest"
	"github.com/SirWaithaka/gorequest/corehooks"
	"github.com/SirWaithaka/payments/daraja"
	"github.com/rs/xid"
)

type ShortCodeConfig struct {
	ShortCode         string // business pay bill or buy goods account
	InitiatorName     string // daraja api initiator name
	InitiatorPassword string // daraja api initiator password
	Passphrase        string // (optional) passphrase for c2b transfers
	ConsumerKey       string // daraja app consumer key
	ConsumerSecret    string // daraja app consumer secret
}

// example of making a c2b request
func makeC2bRequest(sCfg ShortCodeConfig) {
	l := log.New(os.Stdout, "Daraja: ", log.LstdFlags|log.Llongfile)

	// create an instance of daraja client
	client := daraja.New(daraja.Config{Endpoint: daraja.SandboxUrl})

	//add request retries
	AddAutomaticRetries(&client)

	// configure authentication using request hooks
	client.Hooks.Build.PushBackHook(daraja.Authenticate(client.AuthenticationRequest(sCfg.ConsumerKey, sCfg.ConsumerSecret)))

	// encode the shortcode passphrase
	timeStamp := daraja.NewTimestamp()
	password := daraja.PasswordEncode(sCfg.ShortCode, sCfg.Passphrase, timeStamp.String())
	req := daraja.RequestC2BExpress{
		BusinessShortCode: sCfg.ShortCode,
		Password:          password, // encoded passphrase for c2b
		Timestamp:         timeStamp,
		TransactionType:   daraja.TypeCustomerPayBillOnline, //switch gorequest internal identifier to safaricom Transaction types,
		Amount:            "100",
		PartyA:            "254708374149",
		PartyB:            sCfg.ShortCode,
		PhoneNumber:       "254708374149",
		CallBackURL:       os.Getenv("CALLBACK_URLS"), //"https://localhost:8000/daraja/c2b/callback", // switch to https - Safaricom API gateway enforces https
		AccountReference:  "F0000020",
		TransactionDesc:   "Customer Deposit",
	}

	// make the stk push request through daraja
	res, err := client.C2BExpress(context.Background(), req)
	if err != nil {
		l.Println(err)
	}
	l.Println(res)
}

func makeB2cRequest(sCfg ShortCodeConfig) {
	l := log.New(os.Stdout, "Daraja: ", log.LstdFlags|log.Llongfile)

	// create an instance of daraja client
	client := daraja.New(daraja.Config{Endpoint: daraja.SandboxUrl})

	//add automatic request retries
	AddAutomaticRetries(&client)
	// configure authentication using request hooks
	client.Hooks.Build.PushBackHook(daraja.Authenticate(client.AuthenticationRequest(sCfg.ConsumerKey, sCfg.ConsumerSecret)))

	// build security credential
	credential, err := daraja.OpenSSLEncrypt(sCfg.InitiatorPassword, daraja.SandboxCertificate)
	if err != nil {
		l.Fatal(err)
	}

	req := daraja.RequestB2C{
		OriginatorConversationID: xid.New().String(), //unique converstionID per request
		InitiatorName:            "initiator_name",
		SecurityCredential:       credential,
		CommandID:                daraja.CommandBusinessPayment,
		Amount:                   "10",
		PartyA:                   sCfg.ShortCode,
		PartyB:                   "254712345678",
		Remarks:                  "test payment",
		QueueTimeOutURL:          os.Getenv("QUERYTIMEOUT_URLS"), //"https://localhost:8000/daraja/b2c/callback",
		ResultURL:                os.Getenv("RESULT_URLS"),       //"https://localhost:8000/daraja/b2c/callback",
		Occasion:                 "OK",
	}
	// make the b2c request through daraja
	res, err := client.B2C(context.Background(), req)
	if err != nil {
		l.Fatal(err)
	}
	l.Println(res)
}

// automatic retries for network failures and timeout
func AddAutomaticRetries(client *daraja.Client) {

	retryConfig := gorequest.RetryConfig{
		MaxRetries:   3,
		MaxDelay:     5 * time.Second,
		InitialDelay: 1 * time.Second,
		Multiplier:   2.0,
		Jitter:       0.2,
	}

	client.Hooks.Build.PushBackHook(gorequest.Hook{
		Name: "ConfiguredReties",
		Fn: func(r *gorequest.Request) {
			r.RetryConfig = retryConfig
		},
	})
	retryer := corehooks.NewRetryer()
	client.Hooks.Retry.PushBackHook(retryer.Retry())
	client.Hooks.Complete.PushBackHook(retryer.Close())
	//client.Hooks.Close.PushBackHook(retryer.Close())
	//client.Hooks.
}

func makeQRCodeRequest(sCfg ShortCodeConfig) {

	l := log.New(os.Stdout, "Daraja", log.LstdFlags)

	//create an instance of daraja client New
	client := daraja.New(daraja.Config{Endpoint: daraja.SandboxUrl})

	//add request retries (automatic) AddAutomaticRetries
	AddAutomaticRetries(&client)

	//configure authentication using request hooks PushbackHoo
	client.Hooks.Build.PushBackHook(daraja.Authenticate(client.AuthenticationRequest(sCfg.ConsumerKey, sCfg.ConsumerSecret)))

	//build security credential OpenSSL
	/*credentials, err := daraja.OpenSSLEncrypt(sCfg.InitiatorPassword, daraja.SandboxCertificate)
	if err != nil {
		l.Fatal(err)
	}*/

	req := daraja.RequestQRCode{
		MerchantName:    "Test Merchant",
		ReferenceNumber: "REF12345",
		Amount:          10,
		TransactionCode: "PB",
		CPI:             sCfg.ShortCode,
		Size:            "300",
	}

	res, err := client.QRCode(context.Background(), req)
	if err != nil {
		l.Fatal(err)
	}

	l.Println(res)
}

func main() {

	// daraja shortcode config
	sCfg := ShortCodeConfig{

		//update to load from environment variables
		ShortCode:         os.Getenv("DARAJA_SHORTCODE"),
		InitiatorName:     os.Getenv("DARAJA_INITIATOR_NAME"),
		InitiatorPassword: os.Getenv("DARAJA_INITIATOR_PASSWORD"),
		Passphrase:        os.Getenv("DARAJA_PASSPHRASE"),
		ConsumerKey:       os.Getenv("DARAJA_CONSUMER_KEY"),
		ConsumerSecret:    os.Getenv("DARAJA_CONSUMER_SECRET"),
	}

	makeC2bRequest(sCfg)
	time.Sleep(2 * time.Second)

	makeB2cRequest(sCfg)
	time.Sleep(2 * time.Second)

	makeQRCodeRequest(sCfg)
	time.Sleep(2 * time.Second)

}
