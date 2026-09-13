package quikk_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/rs/xid"
	"github.com/stretchr/testify/assert"

	quikk2 "github.com/SirWaithaka/payments/quikk"
)

// TEST SUITES FOR REQUEST BUILDERS

func TestClient_ChargeRequest(t *testing.T) {
	endpoint := "http://foo.bar"

	requestID := xid.New().String()
	client := quikk2.New(quikk2.Config{Endpoint: endpoint})
	req, _ := client.ChargeRequest(quikk2.RequestCharge{}, requestID)

	// check endpoint
	assert.Equal(t, req.Request.URL.String(), endpoint+quikk2.EndpointCharge)
}

func TestClient_PayoutRequest(t *testing.T) {
	endpoint := "http://foo.bar"

	requestID := xid.New().String()
	client := quikk2.New(quikk2.Config{Endpoint: endpoint})
	req, _ := client.PayoutRequest(quikk2.RequestPayout{}, requestID)

	// check endpoint
	assert.Equal(t, req.Request.URL.String(), endpoint+quikk2.EndpointPayout)
}

func TestClient_TransferRequest(t *testing.T) {
	endpoint := "http://foo.bar"

	requestID := xid.New().String()
	client := quikk2.New(quikk2.Config{Endpoint: endpoint})
	req, _ := client.TransferRequest(quikk2.RequestTransfer{}, requestID)

	// check endpoint
	assert.Equal(t, req.Request.URL.String(), endpoint+quikk2.EndpointTransfer)
}

func TestClient_TransactionSearchRequest(t *testing.T) {
	endpoint := "http://foo.bar"

	requestID := xid.New().String()
	client := quikk2.New(quikk2.Config{Endpoint: endpoint})
	req, _ := client.TransactionSearchRequest(quikk2.RequestTransactionStatus{}, requestID)

	// check endpoint
	assert.Equal(t, req.Request.URL.String(), endpoint+quikk2.EndpointTransactionSearch)
}

func TestClient_BalanceRequest(t *testing.T) {
	endpoint := "http://foo.bar"

	requestID := xid.New().String()
	client := quikk2.New(quikk2.Config{Endpoint: endpoint})
	req, _ := client.BalanceRequest(quikk2.RequestAccountBalance{}, requestID)

	// check endpoint
	assert.Equal(t, req.Request.URL.String(), endpoint+quikk2.EndpointBalance)
}

func TestClient_RefundRequest(t *testing.T) {
	endpoint := "http://foo.bar"

	requestID := xid.New().String()
	client := quikk2.New(quikk2.Config{Endpoint: endpoint})
	req, _ := client.RefundRequest(quikk2.RequestRefund{}, requestID)

	// check endpoint
	assert.Equal(t, req.Request.URL.String(), endpoint+quikk2.EndpointRefund)
}

// TEST SUITES FOR REQUEST EXECUTORS

func TestClient_TransactionSearch(t *testing.T) {
	resourceID := xid.New().String()

	// create a mock test server
	mux := http.NewServeMux()
	mux.HandleFunc(quikk2.EndpointTransactionSearch, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(fmt.Sprintf(`{"data":{"id":"12345","type":"search","attributes":{"resource_id":"%s"}}}`, resourceID)))
	})
	server := httptest.NewServer(mux)
	defer server.Close()

	client := quikk2.New(quikk2.Config{Endpoint: server.URL})
	res, err := client.TransactionSearch(t.Context(), quikk2.RequestTransactionStatus{}, xid.New().String())

	assert.NoError(t, err)
	assert.Equal(t, res.Data.Attributes.ResourceID, resourceID)
}

func TestClient_Refund(t *testing.T) {
	originTxnID := xid.New().String()

	// create a mock test server
	mux := http.NewServeMux()
	mux.HandleFunc(quikk2.EndpointRefund, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(fmt.Sprintf(`{"data":{"id":"12345","type":"refund","attributes":{"txn_id":"NH90HBCXII","origin_txn_id":"%s","amount":450,"response_id":"AG_20190808_000051f18a81f3aee279"}}}`, originTxnID)))
	})
	server := httptest.NewServer(mux)
	defer server.Close()

	client := quikk2.New(quikk2.Config{Endpoint: server.URL})
	res, err := client.Refund(t.Context(), quikk2.RequestRefund{}, xid.New().String())

	assert.NoError(t, err)
	assert.Equal(t, res.Data.Attributes.OriginTxnID, originTxnID)
}

func TestClient_Charge(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc(quikk2.EndpointCharge, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":{"id":"12345","type":"charge"}}`))
	})
	server := httptest.NewServer(mux)
	defer server.Close()

	client := quikk2.New(quikk2.Config{Endpoint: server.URL})
	res, err := client.Charge(t.Context(), quikk2.RequestCharge{}, xid.New().String())

	assert.NoError(t, err)
	assert.Equal(t, res.Data.Type, "charge")
}
