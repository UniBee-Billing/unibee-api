package api

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/gogf/gf/contrib/drivers/mysql/v2"
	"github.com/gogf/gf/v2/container/gvar"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/stripe/stripe-go/v78"
	"unibee/internal/consts"
	"unibee/internal/logic/gateway/gateway_bean"
	entity "unibee/internal/model/entity/default"
)

// No application database or external HTTP endpoint is used by these tests.
type stripeOwnerDriver struct{ *mysql.Driver }
type stripeOwnerConnector struct{}
type stripeOwnerNoNetwork struct{}
type stripeOwnerFixtureKey struct{}
type stripeOwnerFixture struct {
	rows    gdb.Result
	err     error
	queries []string
	args    [][]interface{}
}

func (stripeOwnerConnector) Connect(context.Context) (driver.Conn, error) {
	return nil, errors.New("network disabled in ownership tests")
}
func (stripeOwnerConnector) Driver() driver.Driver { return stripeOwnerNoNetwork{} }
func (stripeOwnerNoNetwork) Open(string) (driver.Conn, error) {
	return nil, errors.New("network disabled in ownership tests")
}
func (*stripeOwnerDriver) New(core *gdb.Core, _ *gdb.ConfigNode) (gdb.DB, error) {
	return &stripeOwnerDriver{&mysql.Driver{Core: core}}, nil
}
func (*stripeOwnerDriver) Open(*gdb.ConfigNode) (*sql.DB, error) {
	return sql.OpenDB(stripeOwnerConnector{}), nil
}
func (*stripeOwnerDriver) TableFields(context.Context, string, ...string) (map[string]*gdb.TableField, error) {
	fields := map[string]*gdb.TableField{}
	for _, name := range []string{"id", "user_id", "gateway_id", "gateway_user_id", "is_deleted", "gateway_default_payment_method"} {
		fields[name] = &gdb.TableField{Name: name, Type: "varchar"}
	}
	return fields, nil
}
func (*stripeOwnerDriver) DoQuery(ctx context.Context, _ gdb.Link, query string, args ...interface{}) (gdb.Result, error) {
	f, _ := ctx.Value(stripeOwnerFixtureKey{}).(*stripeOwnerFixture)
	if f == nil || !strings.Contains(query, "`gateway_user`") {
		return nil, errors.New("unexpected database query")
	}
	f.queries = append(f.queries, query)
	f.args = append(f.args, append([]interface{}(nil), args...))
	return f.rows, f.err
}
func (*stripeOwnerDriver) DoCommit(context.Context, gdb.DoCommitInput) (gdb.DoCommitOutput, error) {
	panic("database writes disabled in ownership tests")
}

var stripeOwnerDriverOnce sync.Once
var stripeOwnerDriverErr error

func stripeOwnerTestDB(t *testing.T) {
	t.Helper()
	stripeOwnerDriverOnce.Do(func() { stripeOwnerDriverErr = gdb.Register("stripeowner", &stripeOwnerDriver{}) })
	if stripeOwnerDriverErr != nil {
		t.Fatal(stripeOwnerDriverErr)
	}
	previous := gdb.GetConfig("default")
	gdb.SetConfigGroup("default", gdb.ConfigGroup{{Type: "stripeowner", Name: "stripe_owner_offline"}})
	t.Cleanup(func() { gdb.SetConfigGroup("default", previous) })
	if g.DB().GetConfig().Type != "stripeowner" {
		t.Fatal("test database driver not installed")
	}
}
func stripeOwnerRows(customer string, userID, gatewayID uint64) gdb.Result {
	row := gdb.Record{}
	for k, v := range map[string]interface{}{"id": 1, "user_id": userID, "gateway_id": gatewayID, "gateway_user_id": customer, "is_deleted": 0} {
		row[k] = gvar.New(v)
	}
	return gdb.Result{row}
}
func stripeOwnerAssertQuery(t *testing.T, f *stripeOwnerFixture) {
	t.Helper()
	for i, q := range f.queries {
		for _, field := range []string{"`user_id`", "`gateway_id`", "`is_deleted`"} {
			if !strings.Contains(q, field) {
				t.Fatalf("mapping query lacks %s: %s", field, q)
			}
		}
		if len(f.args[i]) != 3 || fmt.Sprint(f.args[i][0]) != "101" || fmt.Sprint(f.args[i][1]) != "9" || fmt.Sprint(f.args[i][2]) != "0" {
			t.Fatalf("mapping scope query=%s args=%v", q, f.args[i])
		}
	}
}
func stripeOwnerLocalBackend(t *testing.T, handler http.HandlerFunc) {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	previous := stripe.GetBackend(stripe.APIBackend)
	previousKey := stripe.Key
	backend := stripe.GetBackendWithConfig(stripe.APIBackend, &stripe.BackendConfig{URL: stripe.String(server.URL), HTTPClient: server.Client(), MaxNetworkRetries: stripe.Int64(0)})
	stripe.SetBackend(stripe.APIBackend, backend)
	t.Cleanup(func() { stripe.SetBackend(stripe.APIBackend, previous); stripe.Key = previousKey })
}
func stripeOwnerGateway() *entity.MerchantGateway {
	return &entity.MerchantGateway{Id: 9, MerchantId: 1, GatewayName: "stripe", GatewaySecret: "local-test-credential"}
}
func TestStripePaymentMethodOwnershipRead(t *testing.T) {
	stripeOwnerTestDB(t)
	deletedMapping := stripeOwnerRows("cus_owned", 101, 9)
	deletedMapping[0]["is_deleted"] = gvar.New(1)
	for _, tc := range []struct {
		name        string
		customer    string
		userID      uint64
		mapping     gdb.Result
		databaseErr bool
		httpError   bool
		wantError   bool
		wantMethods int
		wantQueries int
	}{
		{name: "owned card", customer: "cus_owned", userID: 101, mapping: stripeOwnerRows("cus_owned", 101, 9), wantMethods: 1, wantQueries: 1},
		{name: "other customer", customer: "cus_foreign", userID: 101, mapping: stripeOwnerRows("cus_owned", 101, 9), wantError: true, wantQueries: 1},
		{name: "unattached card", userID: 101, wantError: true},
		{name: "missing mapping", customer: "cus_owned", userID: 101, wantError: true, wantQueries: 1},
		{name: "deleted mapping", customer: "cus_owned", userID: 101, mapping: deletedMapping, wantError: true, wantQueries: 1},
		{name: "empty mapping", customer: "cus_owned", userID: 101, mapping: stripeOwnerRows("", 101, 9), wantError: true, wantQueries: 1},
		{name: "wrong local user", customer: "cus_owned", userID: 101, mapping: stripeOwnerRows("cus_owned", 102, 9), wantError: true, wantQueries: 1},
		{name: "wrong local gateway", customer: "cus_owned", userID: 101, mapping: stripeOwnerRows("cus_owned", 101, 10), wantError: true, wantQueries: 1},
		{name: "database unavailable", customer: "cus_owned", userID: 101, databaseErr: true, wantError: true, wantQueries: 1},
		{name: "Stripe read fails", userID: 101, httpError: true, wantError: true},
		{name: "unscoped payment summary still reads unattached card", wantMethods: 1},
		{name: "unscoped payment summary keeps read failure behavior", httpError: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := &stripeOwnerFixture{rows: tc.mapping}
			if tc.databaseErr {
				f.err = errors.New("mapping unavailable")
			}
			ctx := context.WithValue(context.Background(), stripeOwnerFixtureKey{}, f)
			var hits atomic.Int64
			stripeOwnerLocalBackend(t, func(w http.ResponseWriter, r *http.Request) {
				hits.Add(1)
				if r.Method != "GET" || r.URL.Path != "/v1/payment_methods/pm_fixture" {
					t.Errorf("unexpected Stripe call: %s %s", r.Method, r.URL.Path)
				}
				if r.Header.Get("Authorization") != "Bearer local-test-credential" {
					t.Error("wrong gateway credential")
				}
				w.Header().Set("Content-Type", "application/json")
				if tc.httpError {
					w.WriteHeader(http.StatusNotFound)
					_, _ = w.Write([]byte(`{"error":{"type":"invalid_request_error","message":"not found"}}`))
					return
				}
				var customer interface{}
				if tc.customer != "" {
					customer = tc.customer
				}
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"id": "pm_fixture", "object": "payment_method", "type": "card", "customer": customer, "card": map[string]interface{}{"brand": "visa", "last4": "4242", "exp_month": 12, "exp_year": 2030}})
			})
			res, err := (Stripe{}).GatewayUserPaymentMethodListQuery(ctx, stripeOwnerGateway(), &gateway_bean.GatewayUserPaymentMethodReq{UserId: tc.userID, GatewayPaymentMethodId: "pm_fixture"})
			if (err != nil) != tc.wantError {
				t.Fatalf("error = %v, want error %v", err, tc.wantError)
			}
			if tc.wantError {
				if res != nil {
					t.Fatal("denied method was returned")
				}
			} else {
				if res == nil || len(res.PaymentMethods) != tc.wantMethods {
					t.Fatalf("unexpected result: %#v", res)
				}
				if tc.wantMethods == 1 && (res.PaymentMethods[0].Id != "pm_fixture" || res.PaymentMethods[0].Data.Get("last4").String() != "4242") {
					t.Fatal("normal card details changed")
				}
			}
			if hits.Load() != 1 || len(f.queries) != tc.wantQueries {
				t.Fatalf("Stripe reads=%d DB reads=%d", hits.Load(), len(f.queries))
			}
			stripeOwnerAssertQuery(t, f)
		})
	}
}
func TestStripePaymentMethodOwnershipDetach(t *testing.T) {
	stripeOwnerTestDB(t)
	for _, tc := range []struct {
		name, customer                    string
		mapping                           gdb.Result
		databaseErr, httpError, wantError bool
	}{
		{name: "owned card", customer: "cus_owned", mapping: stripeOwnerRows("cus_owned", 101, 9)},
		{name: "other customer", customer: "cus_foreign", mapping: stripeOwnerRows("cus_owned", 101, 9), wantError: true},
		{name: "unattached card", wantError: true},
		{name: "missing mapping", customer: "cus_owned", wantError: true},
		{name: "database unavailable", customer: "cus_owned", databaseErr: true, wantError: true},
		{name: "Stripe read fails", httpError: true, wantError: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := &stripeOwnerFixture{rows: tc.mapping}
			if tc.databaseErr {
				f.err = errors.New("mapping unavailable")
			}
			ctx := context.WithValue(context.Background(), stripeOwnerFixtureKey{}, f)
			callEvents := make(chan string, 4)
			stripeOwnerLocalBackend(t, func(w http.ResponseWriter, r *http.Request) {
				callEvents <- r.Method + " " + r.URL.Path
				if r.Header.Get("Authorization") != "Bearer local-test-credential" {
					t.Error("wrong gateway credential")
				}
				w.Header().Set("Content-Type", "application/json")
				if r.Method == "GET" {
					if tc.httpError {
						w.WriteHeader(http.StatusNotFound)
						_, _ = w.Write([]byte(`{"error":{"type":"invalid_request_error","message":"not found"}}`))
						return
					}
					var customer interface{}
					if tc.customer != "" {
						customer = tc.customer
					}
					_ = json.NewEncoder(w).Encode(map[string]interface{}{"id": "pm_fixture", "object": "payment_method", "customer": customer})
					return
				}
				if r.Method != "POST" || r.URL.Path != "/v1/payment_methods/pm_fixture/detach" {
					t.Errorf("unexpected write: %s %s", r.Method, r.URL.Path)
				}
				_, _ = w.Write([]byte(`{"id":"pm_fixture","object":"payment_method","customer":null}`))
			})
			_, err := (Stripe{}).GatewayUserDeAttachPaymentMethodQuery(ctx, stripeOwnerGateway(), 101, "pm_fixture")
			if (err != nil) != tc.wantError {
				t.Fatalf("error=%v, want error %v", err, tc.wantError)
			}
			calls := make([]string, 0, len(callEvents))
			for len(callEvents) > 0 {
				calls = append(calls, <-callEvents)
			}
			wantCalls := 1
			if !tc.wantError {
				wantCalls = 2
			}
			if len(calls) != wantCalls || calls[0] != "GET /v1/payment_methods/pm_fixture" || (!tc.wantError && calls[1] != "POST /v1/payment_methods/pm_fixture/detach") {
				t.Fatalf("unexpected request sequence: %v", calls)
			}
			stripeOwnerAssertQuery(t, f)
		})
	}
}
func TestStripePaymentMethodOwnershipCustomerListUnchanged(t *testing.T) {
	stripeOwnerTestDB(t)
	f := &stripeOwnerFixture{}
	ctx := context.WithValue(context.Background(), stripeOwnerFixtureKey{}, f)
	stripeOwnerLocalBackend(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" || r.URL.Path != "/v1/customers/cus_owned/payment_methods" {
			t.Errorf("unexpected recurring-payment method list: %s %s", r.Method, r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"object":"list","data":[{"id":"pm_fixture","object":"payment_method","type":"card","customer":"cus_owned","card":{"brand":"visa","last4":"4242"}}],"has_more":false}`))
	})
	res, err := (Stripe{}).GatewayUserPaymentMethodListQuery(ctx, stripeOwnerGateway(), &gateway_bean.GatewayUserPaymentMethodReq{UserId: 101, GatewayUserId: "cus_owned"})
	if err != nil || res == nil || len(res.PaymentMethods) != 1 {
		t.Fatalf("customer list changed: %#v %v", res, err)
	}
	if len(f.queries) != 0 {
		t.Fatal("new ownership check affected customer-scoped list")
	}
}

func TestStripePaymentMethodOwnershipPaymentStatusSummary(t *testing.T) {
	stripeOwnerTestDB(t)
	for _, tc := range []struct {
		name                 string
		status               stripe.PaymentIntentStatus
		wantStatus, wantAuth int
		readFails            bool
	}{
		{name: "successful payment", status: stripe.PaymentIntentStatusSucceeded, wantStatus: consts.PaymentSuccess, wantAuth: consts.Authorized},
		{name: "payment requires authentication", status: stripe.PaymentIntentStatusRequiresAction, wantStatus: consts.PaymentCreated, wantAuth: consts.WaitingAuthorized},
		{name: "optional card read fails after successful payment", status: stripe.PaymentIntentStatusSucceeded, wantStatus: consts.PaymentSuccess, wantAuth: consts.Authorized, readFails: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := &stripeOwnerFixture{err: errors.New("payment summary must not look up a customer")}
			ctx := context.WithValue(context.Background(), stripeOwnerFixtureKey{}, f)
			stripeOwnerLocalBackend(t, func(w http.ResponseWriter, r *http.Request) {
				if r.Method != "GET" || r.URL.Path != "/v1/payment_methods/pm_fixture" {
					t.Errorf("unexpected payment summary call: %s %s", r.Method, r.URL.Path)
				}
				w.Header().Set("Content-Type", "application/json")
				if tc.readFails {
					w.WriteHeader(http.StatusNotFound)
					_, _ = w.Write([]byte(`{"error":{"type":"invalid_request_error","message":"not found"}}`))
					return
				}
				_, _ = w.Write([]byte(`{"id":"pm_fixture","object":"payment_method","type":"card","customer":null,"card":{"brand":"visa","last4":"4242"}}`))
			})
			res := (Stripe{}).parseStripePayment(ctx, stripeOwnerGateway(), &stripe.PaymentIntent{ID: "pi_fixture", Status: tc.status, Amount: 1000, AmountReceived: 1000, Currency: stripe.CurrencyUSD, PaymentMethod: &stripe.PaymentMethod{ID: "pm_fixture"}})
			if res.Status != tc.wantStatus || res.AuthorizeStatus != tc.wantAuth || res.GatewayPaymentMethod != "pm_fixture" || res.TotalAmount != 1000 || res.Currency != "USD" {
				t.Fatalf("payment status or amounts changed: %#v", res)
			}
			if !tc.readFails && !strings.Contains(res.PaymentCode, "4242") {
				t.Fatal("payment card summary lost")
			}
			if len(f.queries) != 0 {
				t.Fatal("ownership check changed internal payment status parsing")
			}
		})
	}
}
func TestStripePaymentMethodOwnershipRecurringCustomerList(t *testing.T) {
	stripeOwnerTestDB(t)
	rows := stripeOwnerRows("cus_owned", 101, 9)
	rows[0]["gateway_default_payment_method"] = gvar.New("pm_fixture")
	f := &stripeOwnerFixture{rows: rows}
	ctx := context.WithValue(context.Background(), stripeOwnerFixtureKey{}, f)
	var hits atomic.Int64
	stripeOwnerLocalBackend(t, func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		if r.Method != "GET" || r.URL.Path != "/v1/customers/cus_owned/payment_methods" {
			t.Errorf("unexpected recurring payment call: %s %s", r.Method, r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"object":"list","data":[{"id":"pm_fixture","object":"payment_method","type":"card","customer":"cus_owned","card":{"brand":"visa","last4":"4242"}}],"has_more":false}`))
	})
	// This is the same user-scoped list request used to select a card for an immediate invoice payment.
	res, err := (Stripe{}).GatewayUserPaymentMethodListQuery(ctx, stripeOwnerGateway(), &gateway_bean.GatewayUserPaymentMethodReq{UserId: 101})
	if err != nil || res == nil || len(res.PaymentMethods) != 1 || res.PaymentMethods[0].Id != "pm_fixture" {
		t.Fatalf("recurring payment card list changed: %#v %v", res, err)
	}
	if len(f.queries) != 1 || hits.Load() != 1 {
		t.Fatalf("extra customer check or creation: database reads=%d Stripe calls=%d", len(f.queries), hits.Load())
	}
}
