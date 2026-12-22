// Package deskline is the Deskline Go SDK. Zero dependencies.
// Not yet published to a Go module proxy. Install from source until
// the module repository is public. Real-file behaviour is verified
// only where the Deskline site states it; this SDK is sample and
// mock tested, not real-file verified.
package deskline

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const Version = "0.1.0"

type RecordType string

const (
	RecordCustomers              RecordType = "customers"
	RecordItems                  RecordType = "items"
	RecordInvoices               RecordType = "invoices"
	RecordPayments               RecordType = "payments"
	RecordVendors                RecordType = "vendors"
	RecordBills                  RecordType = "bills"
	RecordBillPayments           RecordType = "bill-payments"
	RecordAccounts               RecordType = "accounts"
	RecordClasses                RecordType = "classes"
	RecordTerms                  RecordType = "terms"
	RecordEstimates              RecordType = "estimates"
	RecordSalesOrders            RecordType = "sales-orders"
	RecordSalesReceipts          RecordType = "sales-receipts"
	RecordCreditMemos            RecordType = "credit-memos"
	RecordPurchaseOrders         RecordType = "purchase-orders"
	RecordEmployees              RecordType = "employees"
	RecordCustomerTypes          RecordType = "customer-types"
	RecordVendorTypes            RecordType = "vendor-types"
	RecordJobTypes               RecordType = "job-types"
	RecordSalesReps              RecordType = "sales-reps"
	RecordSalesTaxCodes          RecordType = "sales-tax-codes"
	RecordPaymentMethods         RecordType = "payment-methods"
	RecordShipMethods            RecordType = "ship-methods"
	RecordCurrencies             RecordType = "currencies"
	RecordPriceLevels            RecordType = "price-levels"
	RecordChecks                 RecordType = "checks"
	RecordDeposits               RecordType = "deposits"
	RecordJournalEntries         RecordType = "journal-entries"
	RecordTransfers              RecordType = "transfers"
	RecordVendorCredits          RecordType = "vendor-credits"
	RecordItemReceipts           RecordType = "item-receipts"
	RecordOtherNames             RecordType = "other-names"
	RecordCustomerMessages       RecordType = "customer-messages"
	RecordVehicles               RecordType = "vehicles"
	RecordDateDrivenTerms        RecordType = "date-driven-terms"
	RecordCreditCardCharges      RecordType = "credit-card-charges"
	RecordCreditCardCredits      RecordType = "credit-card-credits"
	RecordCharges                RecordType = "charges"
	RecordTimeTrackings          RecordType = "time-trackings"
	RecordSalesTaxPaymentChecks  RecordType = "sales-tax-payment-checks"
	RecordBillPaymentCreditCards RecordType = "bill-payment-credit-cards"
	RecordArRefundCreditCards    RecordType = "ar-refund-credit-cards"
	RecordVehicleMileages        RecordType = "vehicle-mileages"
	RecordInventoryAdjustments   RecordType = "inventory-adjustments"
	RecordBuildAssemblies        RecordType = "build-assemblies"
	RecordInventoryTransfers     RecordType = "inventory-transfers"
	RecordLiabilityAdjustments   RecordType = "liability-adjustments"
	RecordYtdAdjustments         RecordType = "ytd-adjustments"
	RecordBillingRates           RecordType = "billing-rates"
	RecordPayrollWageItems       RecordType = "payroll-wage-items"
	RecordPayrollNonWageItems    RecordType = "payroll-non-wage-items"
	RecordInventorySites         RecordType = "inventory-sites"
	RecordInventorySiteLocations RecordType = "inventory-site-locations"
	RecordUnitOfMeasureSets      RecordType = "unit-of-measure-sets"
	RecordWorkersCompCodes       RecordType = "workers-comp-codes"
	RecordToDos                  RecordType = "to-dos"
	RecordCompany                RecordType = "company"
	RecordHost                   RecordType = "host"
	RecordPreferences            RecordType = "preferences"
	RecordSpecialAccounts        RecordType = "special-accounts"
	RecordItemSites              RecordType = "item-sites"
	RecordDeletedLists           RecordType = "deleted-lists"
	RecordDeletedTransactions    RecordType = "deleted-transactions"
)

var RecordTypes = []RecordType{RecordCustomers, RecordItems, RecordInvoices, RecordPayments, RecordVendors, RecordBills, RecordBillPayments, RecordAccounts, RecordClasses, RecordTerms, RecordEstimates, RecordSalesOrders, RecordSalesReceipts, RecordCreditMemos, RecordPurchaseOrders, RecordEmployees, RecordCustomerTypes, RecordVendorTypes, RecordJobTypes, RecordSalesReps, RecordSalesTaxCodes, RecordPaymentMethods, RecordShipMethods, RecordCurrencies, RecordPriceLevels, RecordChecks, RecordDeposits, RecordJournalEntries, RecordTransfers, RecordVendorCredits, RecordItemReceipts, RecordOtherNames, RecordCustomerMessages, RecordVehicles, RecordDateDrivenTerms, RecordCreditCardCharges, RecordCreditCardCredits, RecordCharges, RecordTimeTrackings, RecordSalesTaxPaymentChecks, RecordBillPaymentCreditCards, RecordArRefundCreditCards, RecordVehicleMileages, RecordInventoryAdjustments, RecordBuildAssemblies, RecordInventoryTransfers, RecordLiabilityAdjustments, RecordYtdAdjustments, RecordBillingRates, RecordPayrollWageItems, RecordPayrollNonWageItems, RecordInventorySites, RecordInventorySiteLocations, RecordUnitOfMeasureSets, RecordWorkersCompCodes, RecordToDos, RecordCompany, RecordHost, RecordPreferences, RecordSpecialAccounts, RecordItemSites, RecordDeletedLists, RecordDeletedTransactions}

type ReportType string

const (
	ReportProfitAndLoss              ReportType = "profit-and-loss"
	ReportBalanceSheet               ReportType = "balance-sheet"
	ReportTrialBalance               ReportType = "trial-balance"
	ReportGeneralLedger              ReportType = "general-ledger"
	ReportArAging                    ReportType = "ar-aging"
	ReportApAging                    ReportType = "ap-aging"
	ReportSalesByCustomer            ReportType = "sales-by-customer"
	ReportSalesByItem                ReportType = "sales-by-item"
	ReportPurchasesByVendor          ReportType = "purchases-by-vendor"
	ReportPurchasesByAccount         ReportType = "purchases-by-account"
	ReportInventoryValuation         ReportType = "inventory-valuation"
	ReportInventoryStockStatus       ReportType = "inventory-stock-status"
	ReportJobProfitability           ReportType = "job-profitability"
	ReportBudgetVsActual             ReportType = "budget-vs-actual"
	ReportOpenSalesOrders            ReportType = "open-sales-orders"
	ReportOpenPurchaseOrders         ReportType = "open-purchase-orders"
	ReportProfitAndLossByClass       ReportType = "profit-and-loss-by-class"
	ReportProfitAndLossByMonth       ReportType = "profit-and-loss-by-month"
	ReportProfitAndLossByQuarter     ReportType = "profit-and-loss-by-quarter"
	ReportProfitAndLossByYear        ReportType = "profit-and-loss-by-year"
	ReportCashFlowSummary            ReportType = "cash-flow-summary"
	ReportCashFlowByMonth            ReportType = "cash-flow-by-month"
	ReportCashFlowByAccount          ReportType = "cash-flow-by-account"
	ReportGeneralLedgerByAccount     ReportType = "general-ledger-by-account"
	ReportIncomeByAccount            ReportType = "income-by-account"
	ReportExpensesByAccount          ReportType = "expenses-by-account"
	ReportExpensesByVendor           ReportType = "expenses-by-vendor"
	ReportExpensesByClass            ReportType = "expenses-by-class"
	ReportSalesSummary               ReportType = "sales-summary"
	ReportSalesByClass               ReportType = "sales-by-class"
	ReportSalesBySalesRep            ReportType = "sales-by-sales-rep"
	ReportSalesByCustomerType        ReportType = "sales-by-customer-type"
	ReportSalesByPaymentMethod       ReportType = "sales-by-payment-method"
	ReportSalesByTerms               ReportType = "sales-by-terms"
	ReportSalesByMonth               ReportType = "sales-by-month"
	ReportSalesByItemType            ReportType = "sales-by-item-type"
	ReportCustomerSalesDetail        ReportType = "customer-sales-detail"
	ReportOpenInvoices               ReportType = "open-invoices"
	ReportOverdueInvoices            ReportType = "overdue-invoices"
	ReportARAgingDetail              ReportType = "ar-aging-detail"
	ReportCustomerBalanceSummary     ReportType = "customer-balance-summary"
	ReportCustomerLedger             ReportType = "customer-ledger"
	ReportPaymentsReceivedByCustomer ReportType = "payments-received-by-customer"
	ReportPaymentsReceivedByMethod   ReportType = "payments-received-by-method"
	ReportUnappliedPayments          ReportType = "unapplied-payments"
	ReportOpenCreditMemos            ReportType = "open-credit-memos"
	ReportPurchasesSummary           ReportType = "purchases-summary"
	ReportPurchasesByItem            ReportType = "purchases-by-item"
	ReportPurchasesByClass           ReportType = "purchases-by-class"
	ReportPurchasesByTerms           ReportType = "purchases-by-terms"
	ReportPurchasesByMonth           ReportType = "purchases-by-month"
	ReportPurchasesByVendorType      ReportType = "purchases-by-vendor-type"
	ReportOpenBills                  ReportType = "open-bills"
	ReportOverdueBills               ReportType = "overdue-bills"
	ReportAPAgingDetail              ReportType = "ap-aging-detail"
	ReportVendorBalanceSummary       ReportType = "vendor-balance-summary"
	ReportVendorLedger               ReportType = "vendor-ledger"
	ReportBillPaymentsByMethod       ReportType = "bill-payments-by-method"
	ReportUnappliedBillPayments      ReportType = "unapplied-bill-payments"
	ReportOpenVendorCredits          ReportType = "open-vendor-credits"
	ReportPurchaseOrdersByItem       ReportType = "purchase-orders-by-item"
	ReportItemReceiptsByVendor       ReportType = "item-receipts-by-vendor"
	ReportInventoryByItemType        ReportType = "inventory-by-item-type"
	ReportInventoryByAccount         ReportType = "inventory-by-account"
	ReportInventoryNegativeStock     ReportType = "inventory-negative-stock"
	ReportInventoryMissingCost       ReportType = "inventory-missing-cost"
	ReportInventorySalesVelocity     ReportType = "inventory-sales-velocity"
	ReportItemMarginSummary          ReportType = "item-margin-summary"
	ReportJobProfitabilityByJobType  ReportType = "job-profitability-by-job-type"
	ReportJobEstimatesVsActuals      ReportType = "job-estimates-vs-actuals"
	ReportJobCostSummary             ReportType = "job-cost-summary"
	ReportBudgetVsActualByMonth      ReportType = "budget-vs-actual-by-month"
	ReportBudgetVsActualByAccount    ReportType = "budget-vs-actual-by-account"
	ReportBudgetVsActualByClass      ReportType = "budget-vs-actual-by-class"
	ReportSalesTaxSummary            ReportType = "sales-tax-summary"
	ReportSalesTaxByCode             ReportType = "sales-tax-by-code"
	ReportSalesTaxByCustomer         ReportType = "sales-tax-by-customer"
	ReportPayrollSummaryDerived      ReportType = "payroll-summary-derived"
	ReportTransactionList            ReportType = "transaction-list"
	ReportTransactionListByType      ReportType = "transaction-list-by-type"
	ReportTransactionListByStatus    ReportType = "transaction-list-by-status"
	ReportTransactionListByMonth     ReportType = "transaction-list-by-month"
	ReportVoidedTransactions         ReportType = "voided-transactions"
	ReportDepositsByAccount          ReportType = "deposits-by-account"
	ReportJournalEntriesByAccount    ReportType = "journal-entries-by-account"
	ReportTransfersByAccount         ReportType = "transfers-by-account"
	ReportEstimatesByCustomer        ReportType = "estimates-by-customer"
	ReportSalesOrdersByCustomer      ReportType = "sales-orders-by-customer"
	ReportAccountListing             ReportType = "account-listing"
	ReportItemListing                ReportType = "item-listing"
)

// Input is a record write body using API field names. Unknown fields
// round-trip untouched. customFields and editSequence are plain keys.
type Input map[string]any
type ListOptions struct {
	Limit                      int
	Cursor, Sort, UpdatedAfter string
}
type WriteOptions struct {
	IdempotencyKey     string
	DisableIdempotency bool
}
type Error struct {
	Status                                  int
	Code, Message, Fix, GuideURL, RequestID string
	Details                                 map[string]any
}

func (e *Error) Error() string { return fmt.Sprintf("deskline %d %s: %s", e.Status, e.Code, e.Message) }

type TransportError struct{ Err error }

func (e *TransportError) Error() string { return "deskline transport: " + e.Err.Error() }
func (e *TransportError) Unwrap() error { return e.Err }

type Client struct {
	BaseURL, APIKey string
	HTTPClient      *http.Client
	MaxRetries      int
	RetryBase       time.Duration
}

func New(baseURL, apiKey string) *Client {
	return &Client{BaseURL: strings.TrimRight(baseURL, "/"), APIKey: apiKey, HTTPClient: &http.Client{Timeout: 120 * time.Second}, MaxRetries: 2, RetryBase: 250 * time.Millisecond}
}
func uuid() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	b[6] = b[6]&0x0f | 0x40
	b[8] = b[8]&0x3f | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:])
}
func queryString(params map[string]any) string {
	if len(params) == 0 {
		return ""
	}
	q := url.Values{}
	for k, v := range params {
		if v != nil {
			q.Set(k, fmt.Sprint(v))
		}
	}
	if len(q) == 0 {
		return ""
	}
	return "?" + q.Encode()
}
func (c *Client) do(ctx context.Context, method, path string, query map[string]any, body any, wo *WriteOptions) (int, http.Header, []byte, error) {
	idem := ""
	if method != "GET" {
		if wo != nil && wo.IdempotencyKey != "" {
			idem = wo.IdempotencyKey
		} else if wo == nil || !wo.DisableIdempotency {
			idem = uuid()
		}
	}
	safe := method == "GET" || idem != ""
	var payload []byte
	if body != nil {
		payload, _ = json.Marshal(body)
	}
	for attempt := 0; ; attempt++ {
		req, err := http.NewRequestWithContext(ctx, method, c.BaseURL+path+queryString(query), bytes.NewReader(payload))
		if err != nil {
			return 0, nil, nil, &TransportError{err}
		}
		req.Header.Set("Authorization", "Bearer "+c.APIKey)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept", "application/json")
		req.Header.Set("User-Agent", "deskline-go/"+Version)
		if idem != "" {
			req.Header.Set("Idempotency-Key", idem)
		}
		hc := c.HTTPClient
		if hc == nil {
			hc = http.DefaultClient
		}
		resp, err := hc.Do(req)
		if err != nil {
			if safe && attempt < c.MaxRetries {
				time.Sleep(c.RetryBase << attempt)
				continue
			}
			return 0, nil, nil, &TransportError{err}
		}
		raw, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if safe && attempt < c.MaxRetries && (resp.StatusCode == 429 || resp.StatusCode == 502 || resp.StatusCode == 503 || resp.StatusCode == 504) {
			wait := c.RetryBase << attempt
			if s, e := strconv.Atoi(resp.Header.Get("Retry-After")); e == nil {
				wait = time.Duration(s) * time.Second
			}
			time.Sleep(wait)
			continue
		}
		return resp.StatusCode, resp.Header, raw, nil
	}
}
func parseError(status int, h http.Header, raw []byte) error {
	var body struct {
		Error struct {
			Code, Message, Fix, GuideURL string
			Details                      map[string]any
		} `json:"error"`
	}
	_ = json.Unmarshal(raw, &body)
	e := &Error{Status: status, Code: body.Error.Code, Message: body.Error.Message, Fix: body.Error.Fix, GuideURL: body.Error.GuideURL, Details: body.Error.Details}
	if e.Code == "" {
		e.Code = "UNKNOWN_ERROR"
	}
	if e.Message == "" {
		e.Message = fmt.Sprintf("Deskline request failed with status %d.", status)
	}
	if e.Details != nil {
		if id, ok := e.Details["requestId"].(string); ok {
			e.RequestID = id
		}
	}
	if e.RequestID == "" {
		e.RequestID = h.Get("X-Request-Id")
	}
	return e
}
func (c *Client) request(ctx context.Context, method, path string, query map[string]any, body any, wo *WriteOptions) (map[string]any, error) {
	status, h, raw, err := c.do(ctx, method, path, query, body, wo)
	if err != nil {
		return nil, err
	}
	if status >= 400 {
		return nil, parseError(status, h, raw)
	}
	var out map[string]any
	if len(raw) > 0 {
		if e := json.Unmarshal(raw, &out); e != nil {
			return nil, &TransportError{e}
		}
	}
	return out, nil
}
func (c *Client) requestText(ctx context.Context, method, path string, query map[string]any, body any, wo *WriteOptions) (string, error) {
	status, h, raw, err := c.do(ctx, method, path, query, body, wo)
	if err != nil {
		return "", err
	}
	if status >= 400 {
		return "", parseError(status, h, raw)
	}
	return string(raw), nil
}

// Request is the escape hatch for endpoints without a named method.
func (c *Client) Request(ctx context.Context, method, path string, query map[string]any, body any) (map[string]any, error) {
	return c.request(ctx, method, path, query, body, nil)
}
func listParams(o ListOptions) map[string]any {
	p := map[string]any{}
	if o.Limit != 0 {
		p["limit"] = o.Limit
	}
	if o.Cursor != "" {
		p["cursor"] = o.Cursor
	}
	if o.Sort != "" {
		p["sort"] = o.Sort
	}
	if o.UpdatedAfter != "" {
		p["updatedAfter"] = o.UpdatedAfter
	}
	return p
}
func (c *Client) ListRecords(ctx context.Context, conn string, t RecordType, o ListOptions) (map[string]any, error) {
	return c.request(ctx, "GET", "/v1/connections/"+url.PathEscape(conn)+"/"+string(t), listParams(o), nil, nil)
}
func (c *Client) GetRecord(ctx context.Context, conn string, t RecordType, id string) (map[string]any, error) {
	return c.request(ctx, "GET", "/v1/connections/"+url.PathEscape(conn)+"/"+string(t)+"/"+url.PathEscape(id), nil, nil, nil)
}
func (c *Client) CreateRecord(ctx context.Context, conn string, t RecordType, in Input, o ...WriteOptions) (map[string]any, error) {
	var wo *WriteOptions
	if len(o) > 0 {
		wo = &o[0]
	}
	return c.request(ctx, "POST", "/v1/connections/"+url.PathEscape(conn)+"/"+string(t), nil, in, wo)
}
func (c *Client) UpdateRecord(ctx context.Context, conn string, t RecordType, id string, in Input) (map[string]any, error) {
	return c.request(ctx, "PATCH", "/v1/connections/"+url.PathEscape(conn)+"/"+string(t)+"/"+url.PathEscape(id), nil, in, nil)
}
func (c *Client) VoidRecord(ctx context.Context, conn string, t RecordType, id, edit string) (map[string]any, error) {
	return c.request(ctx, "POST", "/v1/connections/"+url.PathEscape(conn)+"/"+string(t)+"/"+url.PathEscape(id)+"/void", nil, map[string]any{"editSequence": edit, "confirm": true}, nil)
}
func (c *Client) DeleteRecord(ctx context.Context, conn string, t RecordType, id, edit string) (map[string]any, error) {
	return c.request(ctx, "DELETE", "/v1/connections/"+url.PathEscape(conn)+"/"+string(t)+"/"+url.PathEscape(id), nil, map[string]any{"editSequence": edit, "confirm": true}, nil)
}

// IterateRecords walks stable 24-hour cursors, calling fn per record.
func (c *Client) IterateRecords(ctx context.Context, conn string, t RecordType, o ListOptions, fn func(map[string]any) error) error {
	seen := map[string]bool{}
	for {
		page, err := c.ListRecords(ctx, conn, t, o)
		if err != nil {
			return err
		}
		data, _ := page["data"].([]any)
		for _, item := range data {
			if m, ok := item.(map[string]any); ok {
				if e := fn(m); e != nil {
					return e
				}
			}
		}
		next, _ := page["nextCursor"].(string)
		if next == "" || len(data) == 0 || seen[next] {
			return nil
		}
		seen[next] = true
		o.Cursor = next
	}
}
func (c *Client) ListAllRecords(ctx context.Context, conn string, t RecordType, o ListOptions) ([]map[string]any, error) {
	var out []map[string]any
	err := c.IterateRecords(ctx, conn, t, o, func(m map[string]any) error { out = append(out, m); return nil })
	return out, err
}
func (c *Client) SetCustomFields(ctx context.Context, conn string, t RecordType, id string, fields map[string]string) (map[string]any, error) {
	cur, err := c.GetRecord(ctx, conn, t, id)
	if err != nil {
		return nil, err
	}
	data, _ := cur["data"].(map[string]any)
	merged := map[string]any{}
	if cf, ok := data["customFields"].(map[string]any); ok {
		for k, v := range cf {
			merged[k] = v
		}
	}
	for k, v := range fields {
		merged[k] = v
	}
	return c.UpdateRecord(ctx, conn, t, id, Input{"customFields": merged, "editSequence": data["editSequence"]})
}
func (c *Client) RawQbxml(ctx context.Context, conn string, body map[string]any) (map[string]any, error) {
	return c.request(ctx, "POST", "/v1/connections/"+url.PathEscape(conn)+"/raw-qbxml", nil, body, &WriteOptions{DisableIdempotency: true})
}
func (c *Client) Batch(ctx context.Context, conn string, operations []map[string]any, preview bool) (map[string]any, error) {
	body := map[string]any{"operations": operations}
	if preview {
		body["preview"] = true
	}
	return c.request(ctx, "POST", "/v1/connections/"+url.PathEscape(conn)+"/batch", nil, body, nil)
}
func (c *Client) PreviewBatch(ctx context.Context, conn string, operations []map[string]any) (map[string]any, error) {
	return c.Batch(ctx, conn, operations, true)
}
func (c *Client) IterateChanges(ctx context.Context, conn string, params map[string]any, fn func(map[string]any) error) error {
	if params == nil {
		params = map[string]any{}
	}
	params["order"] = "asc"
	seen := map[string]bool{}
	for {
		page, err := c.ListChanges(ctx, conn, params)
		if err != nil {
			return err
		}
		data, _ := page["data"].([]any)
		for _, item := range data {
			if m, ok := item.(map[string]any); ok {
				if e := fn(m); e != nil {
					return e
				}
			}
		}
		next, _ := page["nextCursor"].(string)
		has, _ := page["hasMore"].(bool)
		if !has || next == "" || len(data) == 0 || seen[next] {
			return nil
		}
		seen[next] = true
		params["cursor"] = next
	}
}
func (c *Client) ListAllChanges(ctx context.Context, conn string, params map[string]any) ([]map[string]any, error) {
	var out []map[string]any
	err := c.IterateChanges(ctx, conn, params, func(m map[string]any) error { out = append(out, m); return nil })
	return out, err
}

// Unified platform surface. Sandbox labelled: only QuickBooks
// Desktop core is live, other connectors are sample, repository,
// or planned rows and dispatch sends nothing to a destination.
// Public reads are connectors, coverage, scopes, dispatch preview,
// and mapping preview. The rest need an account session token as
// the bearer value; a connection API key is refused there.
type PlatformMappingRule struct {
	SourceField  string `json:"sourceField"`
	TargetField  string `json:"targetField"`
	Transform    string `json:"transform,omitempty"`
	DefaultValue any    `json:"defaultValue,omitempty"`
}
type PlatformDispatchInput struct {
	ConsumerID  string                `json:"consumerId,omitempty"`
	Category    string                `json:"category,omitempty"`
	ServiceID   string                `json:"serviceId"`
	CompanyID   string                `json:"companyId,omitempty"`
	Resource    string                `json:"resource,omitempty"`
	Operation   string                `json:"operation,omitempty"`
	Scopes      []string              `json:"scopes,omitempty"`
	Mappings    []PlatformMappingRule `json:"mappings,omitempty"`
	Record      map[string]any        `json:"record,omitempty"`
	Limit       int                   `json:"limit,omitempty"`
	Cursor      string                `json:"cursor,omitempty"`
	Raw         *bool                 `json:"raw,omitempty"`
	PassThrough any                   `json:"passThrough,omitempty"`
	LongRun     bool                  `json:"longRun,omitempty"`
}
type PlatformVaultSessionInput struct {
	ConsumerID     string   `json:"consumerId"`
	ServiceID      string   `json:"serviceId"`
	Category       string   `json:"category,omitempty"`
	CompanyID      string   `json:"companyId,omitempty"`
	Resource       string   `json:"resource,omitempty"`
	Mode           string   `json:"mode,omitempty"`
	EmbedOrigin    string   `json:"embedOrigin,omitempty"`
	Scopes         []string `json:"scopes,omitempty"`
	TTLSeconds     int      `json:"ttlSeconds,omitempty"`
	ByoOAuth       bool     `json:"byoOAuth,omitempty"`
	OAuthClientID  string   `json:"oauthClientId,omitempty"`
	OAuthConfigRef string   `json:"oauthConfigRef,omitempty"`
}
type PlatformVaultEmbedInput struct {
	Mode            string   `json:"mode,omitempty"`
	AllowedOrigins  []string `json:"allowedOrigins,omitempty"`
	ShowAttribution *bool    `json:"showAttribution,omitempty"`
	Theme           string   `json:"theme,omitempty"`
	RedirectURLs    []string `json:"redirectUrls,omitempty"`
}
type PlatformEnvelope struct {
	Sandbox      bool            `json:"sandbox"`
	LiveVerified bool            `json:"liveVerified"`
	Note         string          `json:"note,omitempty"`
	Pricing      string          `json:"pricing,omitempty"`
	Data         json.RawMessage `json:"data"`
}
type PlatformDispatchResult struct {
	Sandbox      bool             `json:"sandbox"`
	LiveVerified bool             `json:"liveVerified"`
	Note         string           `json:"note,omitempty"`
	Pricing      string           `json:"pricing,omitempty"`
	Data         []map[string]any `json:"data"`
	Pagination   struct {
		Limit       int     `json:"limit"`
		Cursor      string  `json:"cursor"`
		NextCursor  *string `json:"nextCursor"`
		HasMore     bool    `json:"hasMore"`
		TotalSample int     `json:"totalSample"`
	} `json:"pagination"`
	Dispatch map[string]any `json:"dispatch"`
}

func (c *Client) requestInto(ctx context.Context, method, path string, query map[string]any, body any, out any) error {
	status, h, raw, err := c.do(ctx, method, path, query, body, nil)
	if err != nil {
		return err
	}
	if status >= 400 {
		return parseError(status, h, raw)
	}
	if len(raw) == 0 {
		return nil
	}
	if e := json.Unmarshal(raw, out); e != nil {
		return &TransportError{e}
	}
	return nil
}
func (c *Client) platformEnvelope(ctx context.Context, method, path string, query map[string]any, body any) (PlatformEnvelope, error) {
	var out PlatformEnvelope
	err := c.requestInto(ctx, method, path, query, body, &out)
	return out, err
}
func optQuery(pairs map[string]any) map[string]any {
	out := map[string]any{}
	for k, v := range pairs {
		switch value := v.(type) {
		case nil:
		case string:
			if value != "" {
				out[k] = value
			}
		case int:
			if value != 0 {
				out[k] = value
			}
		default:
			out[k] = v
		}
	}
	return out
}
func (c *Client) ListPlatformConnectors(ctx context.Context, category string) (PlatformEnvelope, error) {
	return c.platformEnvelope(ctx, "GET", "/v1/platform/connectors", optQuery(map[string]any{"category": category}), nil)
}
func (c *Client) GetPlatformCoverage(ctx context.Context, category, status string) (PlatformEnvelope, error) {
	return c.platformEnvelope(ctx, "GET", "/v1/platform/coverage", optQuery(map[string]any{"category": category, "status": status}), nil)
}
func (c *Client) PreviewPlatformDispatch(ctx context.Context, in PlatformDispatchInput) (map[string]any, error) {
	return c.request(ctx, "POST", "/v1/platform/dispatch/preview", nil, in, nil)
}
func (c *Client) ListHostedConnectors(ctx context.Context) (PlatformEnvelope, error) {
	return c.platformEnvelope(ctx, "GET", "/v1/platform/hosted-connectors", nil, nil)
}
func (c *Client) GetHostedConnector(ctx context.Context, id string) (PlatformEnvelope, error) {
	return c.platformEnvelope(ctx, "GET", "/v1/platform/hosted-connectors/"+url.PathEscape(id), nil, nil)
}
func (c *Client) HostedConnectorAction(ctx context.Context, id, action string, in map[string]any) (map[string]any, error) {
	return c.request(ctx, "POST", "/v1/platform/hosted-connectors/"+url.PathEscape(id)+"/actions/"+url.PathEscape(action), nil, in, nil)
}
func (c *Client) UnifiedDispatch(ctx context.Context, in PlatformDispatchInput) (PlatformDispatchResult, error) {
	var out PlatformDispatchResult
	err := c.requestInto(ctx, "POST", "/v1/platform/dispatch", nil, in, &out)
	return out, err
}

// IterateUnifiedDispatch walks unified dispatch list pages,
// calling fn per record. It stops on hasMore false, a missing
// cursor, or an empty page.
func (c *Client) IterateUnifiedDispatch(ctx context.Context, in PlatformDispatchInput, fn func(map[string]any) error) error {
	in.Operation = "list"
	seen := map[string]bool{}
	for {
		page, err := c.UnifiedDispatch(ctx, in)
		if err != nil {
			return err
		}
		for _, record := range page.Data {
			if e := fn(record); e != nil {
				return e
			}
		}
		if !page.Pagination.HasMore || len(page.Data) == 0 || page.Pagination.NextCursor == nil || seen[*page.Pagination.NextCursor] {
			return nil
		}
		seen[*page.Pagination.NextCursor] = true
		in.Cursor = *page.Pagination.NextCursor
	}
}
func (c *Client) ListAllUnifiedDispatch(ctx context.Context, in PlatformDispatchInput) ([]map[string]any, error) {
	var out []map[string]any
	err := c.IterateUnifiedDispatch(ctx, in, func(m map[string]any) error { out = append(out, m); return nil })
	return out, err
}
func (c *Client) GetPlatformSettings(ctx context.Context) (PlatformEnvelope, error) {
	return c.platformEnvelope(ctx, "GET", "/v1/platform/settings", nil, nil)
}
func (c *Client) PreviewPlatformMapping(ctx context.Context, record map[string]any, mappings []PlatformMappingRule) (map[string]any, error) {
	return c.request(ctx, "POST", "/v1/platform/mappings/preview", nil, map[string]any{"record": record, "mappings": mappings}, nil)
}
func (c *Client) SavePlatformMappings(ctx context.Context, mappings []PlatformMappingRule) (PlatformEnvelope, error) {
	return c.platformEnvelope(ctx, "PUT", "/v1/platform/mappings", nil, map[string]any{"mappings": mappings})
}
func (c *Client) ListPlatformScopes(ctx context.Context) (PlatformEnvelope, error) {
	return c.platformEnvelope(ctx, "GET", "/v1/platform/scopes", nil, nil)
}
func (c *Client) SavePlatformScopes(ctx context.Context, scopes []string) (PlatformEnvelope, error) {
	return c.platformEnvelope(ctx, "PUT", "/v1/platform/scopes", nil, map[string]any{"scopes": scopes})
}
func (c *Client) CreateVaultSession(ctx context.Context, in PlatformVaultSessionInput) (PlatformEnvelope, error) {
	return c.platformEnvelope(ctx, "POST", "/v1/platform/vault/sessions", nil, in)
}
func (c *Client) GetVaultSession(ctx context.Context, sessionID string) (PlatformEnvelope, error) {
	return c.platformEnvelope(ctx, "GET", "/v1/platform/vault/sessions/"+url.PathEscape(sessionID), nil, nil)
}
func (c *Client) RevokeVaultSession(ctx context.Context, sessionID string) (PlatformEnvelope, error) {
	return c.platformEnvelope(ctx, "POST", "/v1/platform/vault/sessions/"+url.PathEscape(sessionID)+"/revoke", nil, map[string]any{})
}
func (c *Client) SavePlatformVaultEmbed(ctx context.Context, in PlatformVaultEmbedInput) (PlatformEnvelope, error) {
	return c.platformEnvelope(ctx, "PUT", "/v1/platform/vault-embed", nil, in)
}
func (c *Client) CheckPlatformVaultOrigin(ctx context.Context, origin string) (PlatformEnvelope, error) {
	return c.platformEnvelope(ctx, "POST", "/v1/platform/vault-embed/check-origin", nil, map[string]any{"origin": origin})
}
func (c *Client) ListPlatformLogs(ctx context.Context, channel, status, errorCode, path string, limit int) (PlatformEnvelope, error) {
	return c.platformEnvelope(ctx, "GET", "/v1/platform/logs", optQuery(map[string]any{"channel": channel, "status": status, "errorCode": errorCode, "path": path, "limit": limit}), nil)
}
func (c *Client) ExportPlatformLogs(ctx context.Context, limit int) (PlatformEnvelope, error) {
	return c.platformEnvelope(ctx, "GET", "/v1/platform/logs/export", optQuery(map[string]any{"limit": limit}), nil)
}
func (c *Client) ExportPlatformLogsCsv(ctx context.Context, limit int) (string, error) {
	q := optQuery(map[string]any{"limit": limit})
	q["format"] = "csv"
	return c.requestText(ctx, "GET", "/v1/platform/logs/export", q, nil, nil)
}

func (c *Client) GetPlatformHardening(ctx context.Context) (PlatformEnvelope, error) {
	return c.platformEnvelope(ctx, "GET", "/v1/platform/hardening", nil, nil)
}
func (c *Client) GetNormalizationCoverage(ctx context.Context, connectorID, resource string) (PlatformEnvelope, error) {
	return c.platformEnvelope(ctx, "GET", "/v1/platform/normalization-coverage", optQuery(map[string]any{"connectorId": connectorID, "resource": resource}), nil)
}
func (c *Client) MeasureNormalization(ctx context.Context, in map[string]any) (map[string]any, error) {
	return c.request(ctx, "POST", "/v1/platform/normalization-coverage/measure", nil, in, nil)
}
func (c *Client) GetPlatformRetention(ctx context.Context) (PlatformEnvelope, error) {
	return c.platformEnvelope(ctx, "GET", "/v1/platform/retention", nil, nil)
}
func (c *Client) GetVaultOneLine(ctx context.Context, serviceID string) (PlatformEnvelope, error) {
	return c.platformEnvelope(ctx, "GET", "/v1/platform/vault/one-line", optQuery(map[string]any{"serviceId": serviceID}), nil)
}
func (c *Client) PreviewAiGuardrails(ctx context.Context, in map[string]any) (map[string]any, error) {
	return c.request(ctx, "POST", "/v1/platform/ai/guardrails/preview", nil, in, nil)
}
func (c *Client) PlatformProxy(ctx context.Context, in map[string]any) (map[string]any, error) {
	return c.request(ctx, "POST", "/v1/platform/proxy", nil, in, nil)
}

type BoundClient struct {
	Client                  *Client
	ConnectionID, EndUserID string
}

func (c *Client) ForConnection(conn string) *BoundClient       { return &BoundClient{c, conn, ""} }
func (c *Client) ForEndUser(endUser, conn string) *BoundClient { return &BoundClient{c, conn, endUser} }
func (b *BoundClient) ListRecords(ctx context.Context, t RecordType, o ListOptions) (map[string]any, error) {
	return b.Client.ListRecords(ctx, b.ConnectionID, t, o)
}
func (b *BoundClient) GetRecord(ctx context.Context, t RecordType, id string) (map[string]any, error) {
	return b.Client.GetRecord(ctx, b.ConnectionID, t, id)
}
func (b *BoundClient) CreateRecord(ctx context.Context, t RecordType, in Input, o ...WriteOptions) (map[string]any, error) {
	return b.Client.CreateRecord(ctx, b.ConnectionID, t, in, o...)
}
func (b *BoundClient) UpdateRecord(ctx context.Context, t RecordType, id string, in Input) (map[string]any, error) {
	return b.Client.UpdateRecord(ctx, b.ConnectionID, t, id, in)
}
func (b *BoundClient) DeleteRecord(ctx context.Context, t RecordType, id, edit string) (map[string]any, error) {
	return b.Client.DeleteRecord(ctx, b.ConnectionID, t, id, edit)
}
func (b *BoundClient) ListAllRecords(ctx context.Context, t RecordType, o ListOptions) ([]map[string]any, error) {
	return b.Client.ListAllRecords(ctx, b.ConnectionID, t, o)
}
func (b *BoundClient) IterateRecords(ctx context.Context, t RecordType, o ListOptions, fn func(map[string]any) error) error {
	return b.Client.IterateRecords(ctx, b.ConnectionID, t, o, fn)
}
func (b *BoundClient) IterateChanges(ctx context.Context, params map[string]any, fn func(map[string]any) error) error {
	return b.Client.IterateChanges(ctx, b.ConnectionID, params, fn)
}
func (b *BoundClient) ListAllChanges(ctx context.Context, params map[string]any) ([]map[string]any, error) {
	return b.Client.ListAllChanges(ctx, b.ConnectionID, params)
}

// VerifyWebhookSignature checks a Deskline-Signature header value
// (t=<unix>,v1=<hex>) against the raw body exactly as received.
func VerifyWebhookSignature(secret string, rawBody []byte, header string, tolerance time.Duration) bool {
	if secret == "" || header == "" {
		return false
	}
	if tolerance == 0 {
		tolerance = 5 * time.Minute
	}
	parts := map[string]string{}
	for _, piece := range strings.Split(header, ",") {
		kv := strings.SplitN(piece, "=", 2)
		if len(kv) == 2 {
			parts[strings.TrimSpace(kv[0])] = strings.TrimSpace(kv[1])
		}
	}
	ts, err := strconv.ParseInt(parts["t"], 10, 64)
	if err != nil {
		return false
	}
	sig := parts["v1"]
	if len(sig) != 64 {
		return false
	}
	if _, err := hex.DecodeString(sig); err != nil {
		return false
	}
	if d := time.Since(time.Unix(ts, 0)); d > tolerance || d < -tolerance {
		return false
	}
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(strconv.FormatInt(ts, 10) + "."))
	mac.Write(rawBody)
	return hmac.Equal([]byte(hex.EncodeToString(mac.Sum(nil))), []byte(sig))
}

func (c *Client) ListCustomers(ctx context.Context, conn string, o ListOptions) (map[string]any, error) {
	return c.ListRecords(ctx, conn, RecordCustomers, o)
}
func (c *Client) GetCustomer(ctx context.Context, conn, id string) (map[string]any, error) {
	return c.GetRecord(ctx, conn, RecordCustomers, id)
}
func (c *Client) CreateCustomer(ctx context.Context, conn string, in Input, o ...WriteOptions) (map[string]any, error) {
	return c.CreateRecord(ctx, conn, RecordCustomers, in, o...)
}
func (c *Client) UpdateCustomer(ctx context.Context, conn, id string, in Input) (map[string]any, error) {
	return c.UpdateRecord(ctx, conn, RecordCustomers, id, in)
}

func (c *Client) ListItems(ctx context.Context, conn string, o ListOptions) (map[string]any, error) {
	return c.ListRecords(ctx, conn, RecordItems, o)
}
func (c *Client) GetItem(ctx context.Context, conn, id string) (map[string]any, error) {
	return c.GetRecord(ctx, conn, RecordItems, id)
}
func (c *Client) CreateItem(ctx context.Context, conn string, in Input, o ...WriteOptions) (map[string]any, error) {
	return c.CreateRecord(ctx, conn, RecordItems, in, o...)
}
func (c *Client) UpdateItem(ctx context.Context, conn, id string, in Input) (map[string]any, error) {
	return c.UpdateRecord(ctx, conn, RecordItems, id, in)
}

func (c *Client) ListInvoices(ctx context.Context, conn string, o ListOptions) (map[string]any, error) {
	return c.ListRecords(ctx, conn, RecordInvoices, o)
}
func (c *Client) GetInvoice(ctx context.Context, conn, id string) (map[string]any, error) {
	return c.GetRecord(ctx, conn, RecordInvoices, id)
}
func (c *Client) CreateInvoice(ctx context.Context, conn string, in Input, o ...WriteOptions) (map[string]any, error) {
	return c.CreateRecord(ctx, conn, RecordInvoices, in, o...)
}
func (c *Client) UpdateInvoice(ctx context.Context, conn, id string, in Input) (map[string]any, error) {
	return c.UpdateRecord(ctx, conn, RecordInvoices, id, in)
}
func (c *Client) VoidInvoice(ctx context.Context, conn, id, edit string) (map[string]any, error) {
	return c.VoidRecord(ctx, conn, RecordInvoices, id, edit)
}

func (c *Client) ListPayments(ctx context.Context, conn string, o ListOptions) (map[string]any, error) {
	return c.ListRecords(ctx, conn, RecordPayments, o)
}
func (c *Client) GetPayment(ctx context.Context, conn, id string) (map[string]any, error) {
	return c.GetRecord(ctx, conn, RecordPayments, id)
}
func (c *Client) CreatePayment(ctx context.Context, conn string, in Input, o ...WriteOptions) (map[string]any, error) {
	return c.CreateRecord(ctx, conn, RecordPayments, in, o...)
}
func (c *Client) UpdatePayment(ctx context.Context, conn, id string, in Input) (map[string]any, error) {
	return c.UpdateRecord(ctx, conn, RecordPayments, id, in)
}
func (c *Client) VoidPayment(ctx context.Context, conn, id, edit string) (map[string]any, error) {
	return c.VoidRecord(ctx, conn, RecordPayments, id, edit)
}

func (c *Client) ListVendors(ctx context.Context, conn string, o ListOptions) (map[string]any, error) {
	return c.ListRecords(ctx, conn, RecordVendors, o)
}
func (c *Client) GetVendor(ctx context.Context, conn, id string) (map[string]any, error) {
	return c.GetRecord(ctx, conn, RecordVendors, id)
}
func (c *Client) CreateVendor(ctx context.Context, conn string, in Input, o ...WriteOptions) (map[string]any, error) {
	return c.CreateRecord(ctx, conn, RecordVendors, in, o...)
}
func (c *Client) UpdateVendor(ctx context.Context, conn, id string, in Input) (map[string]any, error) {
	return c.UpdateRecord(ctx, conn, RecordVendors, id, in)
}

func (c *Client) ListBills(ctx context.Context, conn string, o ListOptions) (map[string]any, error) {
	return c.ListRecords(ctx, conn, RecordBills, o)
}
func (c *Client) GetBill(ctx context.Context, conn, id string) (map[string]any, error) {
	return c.GetRecord(ctx, conn, RecordBills, id)
}
func (c *Client) CreateBill(ctx context.Context, conn string, in Input, o ...WriteOptions) (map[string]any, error) {
	return c.CreateRecord(ctx, conn, RecordBills, in, o...)
}
func (c *Client) UpdateBill(ctx context.Context, conn, id string, in Input) (map[string]any, error) {
	return c.UpdateRecord(ctx, conn, RecordBills, id, in)
}
func (c *Client) VoidBill(ctx context.Context, conn, id, edit string) (map[string]any, error) {
	return c.VoidRecord(ctx, conn, RecordBills, id, edit)
}

func (c *Client) ListBillPayments(ctx context.Context, conn string, o ListOptions) (map[string]any, error) {
	return c.ListRecords(ctx, conn, RecordBillPayments, o)
}
func (c *Client) GetBillPayment(ctx context.Context, conn, id string) (map[string]any, error) {
	return c.GetRecord(ctx, conn, RecordBillPayments, id)
}
func (c *Client) CreateBillPayment(ctx context.Context, conn string, in Input, o ...WriteOptions) (map[string]any, error) {
	return c.CreateRecord(ctx, conn, RecordBillPayments, in, o...)
}
func (c *Client) UpdateBillPayment(ctx context.Context, conn, id string, in Input) (map[string]any, error) {
	return c.UpdateRecord(ctx, conn, RecordBillPayments, id, in)
}
func (c *Client) VoidBillPayment(ctx context.Context, conn, id, edit string) (map[string]any, error) {
	return c.VoidRecord(ctx, conn, RecordBillPayments, id, edit)
}

func (c *Client) ListAccounts(ctx context.Context, conn string, o ListOptions) (map[string]any, error) {
	return c.ListRecords(ctx, conn, RecordAccounts, o)
}
func (c *Client) GetAccount(ctx context.Context, conn, id string) (map[string]any, error) {
	return c.GetRecord(ctx, conn, RecordAccounts, id)
}
func (c *Client) CreateAccount(ctx context.Context, conn string, in Input, o ...WriteOptions) (map[string]any, error) {
	return c.CreateRecord(ctx, conn, RecordAccounts, in, o...)
}
func (c *Client) UpdateAccount(ctx context.Context, conn, id string, in Input) (map[string]any, error) {
	return c.UpdateRecord(ctx, conn, RecordAccounts, id, in)
}

func (c *Client) ListClasses(ctx context.Context, conn string, o ListOptions) (map[string]any, error) {
	return c.ListRecords(ctx, conn, RecordClasses, o)
}
func (c *Client) GetClass(ctx context.Context, conn, id string) (map[string]any, error) {
	return c.GetRecord(ctx, conn, RecordClasses, id)
}
func (c *Client) CreateClass(ctx context.Context, conn string, in Input, o ...WriteOptions) (map[string]any, error) {
	return c.CreateRecord(ctx, conn, RecordClasses, in, o...)
}
func (c *Client) UpdateClass(ctx context.Context, conn, id string, in Input) (map[string]any, error) {
	return c.UpdateRecord(ctx, conn, RecordClasses, id, in)
}

func (c *Client) ListTerms(ctx context.Context, conn string, o ListOptions) (map[string]any, error) {
	return c.ListRecords(ctx, conn, RecordTerms, o)
}
func (c *Client) GetTerms(ctx context.Context, conn, id string) (map[string]any, error) {
	return c.GetRecord(ctx, conn, RecordTerms, id)
}
func (c *Client) CreateTerms(ctx context.Context, conn string, in Input, o ...WriteOptions) (map[string]any, error) {
	return c.CreateRecord(ctx, conn, RecordTerms, in, o...)
}
func (c *Client) UpdateTerms(ctx context.Context, conn, id string, in Input) (map[string]any, error) {
	return c.UpdateRecord(ctx, conn, RecordTerms, id, in)
}

func (c *Client) ListEstimates(ctx context.Context, conn string, o ListOptions) (map[string]any, error) {
	return c.ListRecords(ctx, conn, RecordEstimates, o)
}
func (c *Client) GetEstimate(ctx context.Context, conn, id string) (map[string]any, error) {
	return c.GetRecord(ctx, conn, RecordEstimates, id)
}
func (c *Client) CreateEstimate(ctx context.Context, conn string, in Input, o ...WriteOptions) (map[string]any, error) {
	return c.CreateRecord(ctx, conn, RecordEstimates, in, o...)
}
func (c *Client) UpdateEstimate(ctx context.Context, conn, id string, in Input) (map[string]any, error) {
	return c.UpdateRecord(ctx, conn, RecordEstimates, id, in)
}

func (c *Client) ListSalesOrders(ctx context.Context, conn string, o ListOptions) (map[string]any, error) {
	return c.ListRecords(ctx, conn, RecordSalesOrders, o)
}
func (c *Client) GetSalesOrder(ctx context.Context, conn, id string) (map[string]any, error) {
	return c.GetRecord(ctx, conn, RecordSalesOrders, id)
}
func (c *Client) CreateSalesOrder(ctx context.Context, conn string, in Input, o ...WriteOptions) (map[string]any, error) {
	return c.CreateRecord(ctx, conn, RecordSalesOrders, in, o...)
}
func (c *Client) UpdateSalesOrder(ctx context.Context, conn, id string, in Input) (map[string]any, error) {
	return c.UpdateRecord(ctx, conn, RecordSalesOrders, id, in)
}

func (c *Client) ListSalesReceipts(ctx context.Context, conn string, o ListOptions) (map[string]any, error) {
	return c.ListRecords(ctx, conn, RecordSalesReceipts, o)
}
func (c *Client) GetSalesReceipt(ctx context.Context, conn, id string) (map[string]any, error) {
	return c.GetRecord(ctx, conn, RecordSalesReceipts, id)
}
func (c *Client) CreateSalesReceipt(ctx context.Context, conn string, in Input, o ...WriteOptions) (map[string]any, error) {
	return c.CreateRecord(ctx, conn, RecordSalesReceipts, in, o...)
}
func (c *Client) UpdateSalesReceipt(ctx context.Context, conn, id string, in Input) (map[string]any, error) {
	return c.UpdateRecord(ctx, conn, RecordSalesReceipts, id, in)
}
func (c *Client) VoidSalesReceipt(ctx context.Context, conn, id, edit string) (map[string]any, error) {
	return c.VoidRecord(ctx, conn, RecordSalesReceipts, id, edit)
}

func (c *Client) ListCreditMemos(ctx context.Context, conn string, o ListOptions) (map[string]any, error) {
	return c.ListRecords(ctx, conn, RecordCreditMemos, o)
}
func (c *Client) GetCreditMemo(ctx context.Context, conn, id string) (map[string]any, error) {
	return c.GetRecord(ctx, conn, RecordCreditMemos, id)
}
func (c *Client) CreateCreditMemo(ctx context.Context, conn string, in Input, o ...WriteOptions) (map[string]any, error) {
	return c.CreateRecord(ctx, conn, RecordCreditMemos, in, o...)
}
func (c *Client) UpdateCreditMemo(ctx context.Context, conn, id string, in Input) (map[string]any, error) {
	return c.UpdateRecord(ctx, conn, RecordCreditMemos, id, in)
}
func (c *Client) VoidCreditMemo(ctx context.Context, conn, id, edit string) (map[string]any, error) {
	return c.VoidRecord(ctx, conn, RecordCreditMemos, id, edit)
}

func (c *Client) ListPurchaseOrders(ctx context.Context, conn string, o ListOptions) (map[string]any, error) {
	return c.ListRecords(ctx, conn, RecordPurchaseOrders, o)
}
func (c *Client) GetPurchaseOrder(ctx context.Context, conn, id string) (map[string]any, error) {
	return c.GetRecord(ctx, conn, RecordPurchaseOrders, id)
}
func (c *Client) CreatePurchaseOrder(ctx context.Context, conn string, in Input, o ...WriteOptions) (map[string]any, error) {
	return c.CreateRecord(ctx, conn, RecordPurchaseOrders, in, o...)
}
func (c *Client) UpdatePurchaseOrder(ctx context.Context, conn, id string, in Input) (map[string]any, error) {
	return c.UpdateRecord(ctx, conn, RecordPurchaseOrders, id, in)
}

func (c *Client) ListEmployees(ctx context.Context, conn string, o ListOptions) (map[string]any, error) {
	return c.ListRecords(ctx, conn, RecordEmployees, o)
}
func (c *Client) GetEmployee(ctx context.Context, conn, id string) (map[string]any, error) {
	return c.GetRecord(ctx, conn, RecordEmployees, id)
}
func (c *Client) CreateEmployee(ctx context.Context, conn string, in Input, o ...WriteOptions) (map[string]any, error) {
	return c.CreateRecord(ctx, conn, RecordEmployees, in, o...)
}
func (c *Client) UpdateEmployee(ctx context.Context, conn, id string, in Input) (map[string]any, error) {
	return c.UpdateRecord(ctx, conn, RecordEmployees, id, in)
}

func (c *Client) ListCustomerTypes(ctx context.Context, conn string, o ListOptions) (map[string]any, error) {
	return c.ListRecords(ctx, conn, RecordCustomerTypes, o)
}
func (c *Client) GetCustomerType(ctx context.Context, conn, id string) (map[string]any, error) {
	return c.GetRecord(ctx, conn, RecordCustomerTypes, id)
}
func (c *Client) CreateCustomerType(ctx context.Context, conn string, in Input, o ...WriteOptions) (map[string]any, error) {
	return c.CreateRecord(ctx, conn, RecordCustomerTypes, in, o...)
}
func (c *Client) UpdateCustomerType(ctx context.Context, conn, id string, in Input) (map[string]any, error) {
	return c.UpdateRecord(ctx, conn, RecordCustomerTypes, id, in)
}

func (c *Client) ListVendorTypes(ctx context.Context, conn string, o ListOptions) (map[string]any, error) {
	return c.ListRecords(ctx, conn, RecordVendorTypes, o)
}
func (c *Client) GetVendorType(ctx context.Context, conn, id string) (map[string]any, error) {
	return c.GetRecord(ctx, conn, RecordVendorTypes, id)
}
func (c *Client) CreateVendorType(ctx context.Context, conn string, in Input, o ...WriteOptions) (map[string]any, error) {
	return c.CreateRecord(ctx, conn, RecordVendorTypes, in, o...)
}
func (c *Client) UpdateVendorType(ctx context.Context, conn, id string, in Input) (map[string]any, error) {
	return c.UpdateRecord(ctx, conn, RecordVendorTypes, id, in)
}

func (c *Client) ListJobTypes(ctx context.Context, conn string, o ListOptions) (map[string]any, error) {
	return c.ListRecords(ctx, conn, RecordJobTypes, o)
}
func (c *Client) GetJobType(ctx context.Context, conn, id string) (map[string]any, error) {
	return c.GetRecord(ctx, conn, RecordJobTypes, id)
}
func (c *Client) CreateJobType(ctx context.Context, conn string, in Input, o ...WriteOptions) (map[string]any, error) {
	return c.CreateRecord(ctx, conn, RecordJobTypes, in, o...)
}
func (c *Client) UpdateJobType(ctx context.Context, conn, id string, in Input) (map[string]any, error) {
	return c.UpdateRecord(ctx, conn, RecordJobTypes, id, in)
}

func (c *Client) ListSalesReps(ctx context.Context, conn string, o ListOptions) (map[string]any, error) {
	return c.ListRecords(ctx, conn, RecordSalesReps, o)
}
func (c *Client) GetSalesRep(ctx context.Context, conn, id string) (map[string]any, error) {
	return c.GetRecord(ctx, conn, RecordSalesReps, id)
}
func (c *Client) CreateSalesRep(ctx context.Context, conn string, in Input, o ...WriteOptions) (map[string]any, error) {
	return c.CreateRecord(ctx, conn, RecordSalesReps, in, o...)
}
func (c *Client) UpdateSalesRep(ctx context.Context, conn, id string, in Input) (map[string]any, error) {
	return c.UpdateRecord(ctx, conn, RecordSalesReps, id, in)
}

func (c *Client) ListSalesTaxCodes(ctx context.Context, conn string, o ListOptions) (map[string]any, error) {
	return c.ListRecords(ctx, conn, RecordSalesTaxCodes, o)
}
func (c *Client) GetSalesTaxCode(ctx context.Context, conn, id string) (map[string]any, error) {
	return c.GetRecord(ctx, conn, RecordSalesTaxCodes, id)
}
func (c *Client) CreateSalesTaxCode(ctx context.Context, conn string, in Input, o ...WriteOptions) (map[string]any, error) {
	return c.CreateRecord(ctx, conn, RecordSalesTaxCodes, in, o...)
}
func (c *Client) UpdateSalesTaxCode(ctx context.Context, conn, id string, in Input) (map[string]any, error) {
	return c.UpdateRecord(ctx, conn, RecordSalesTaxCodes, id, in)
}

func (c *Client) ListPaymentMethods(ctx context.Context, conn string, o ListOptions) (map[string]any, error) {
	return c.ListRecords(ctx, conn, RecordPaymentMethods, o)
}
func (c *Client) GetPaymentMethod(ctx context.Context, conn, id string) (map[string]any, error) {
	return c.GetRecord(ctx, conn, RecordPaymentMethods, id)
}
func (c *Client) CreatePaymentMethod(ctx context.Context, conn string, in Input, o ...WriteOptions) (map[string]any, error) {
	return c.CreateRecord(ctx, conn, RecordPaymentMethods, in, o...)
}
func (c *Client) UpdatePaymentMethod(ctx context.Context, conn, id string, in Input) (map[string]any, error) {
	return c.UpdateRecord(ctx, conn, RecordPaymentMethods, id, in)
}

func (c *Client) ListShipMethods(ctx context.Context, conn string, o ListOptions) (map[string]any, error) {
	return c.ListRecords(ctx, conn, RecordShipMethods, o)
}
func (c *Client) GetShipMethod(ctx context.Context, conn, id string) (map[string]any, error) {
	return c.GetRecord(ctx, conn, RecordShipMethods, id)
}
func (c *Client) CreateShipMethod(ctx context.Context, conn string, in Input, o ...WriteOptions) (map[string]any, error) {
	return c.CreateRecord(ctx, conn, RecordShipMethods, in, o...)
}
func (c *Client) UpdateShipMethod(ctx context.Context, conn, id string, in Input) (map[string]any, error) {
	return c.UpdateRecord(ctx, conn, RecordShipMethods, id, in)
}

func (c *Client) ListCurrencies(ctx context.Context, conn string, o ListOptions) (map[string]any, error) {
	return c.ListRecords(ctx, conn, RecordCurrencies, o)
}
func (c *Client) GetCurrency(ctx context.Context, conn, id string) (map[string]any, error) {
	return c.GetRecord(ctx, conn, RecordCurrencies, id)
}
func (c *Client) CreateCurrency(ctx context.Context, conn string, in Input, o ...WriteOptions) (map[string]any, error) {
	return c.CreateRecord(ctx, conn, RecordCurrencies, in, o...)
}
func (c *Client) UpdateCurrency(ctx context.Context, conn, id string, in Input) (map[string]any, error) {
	return c.UpdateRecord(ctx, conn, RecordCurrencies, id, in)
}

func (c *Client) ListPriceLevels(ctx context.Context, conn string, o ListOptions) (map[string]any, error) {
	return c.ListRecords(ctx, conn, RecordPriceLevels, o)
}
func (c *Client) GetPriceLevel(ctx context.Context, conn, id string) (map[string]any, error) {
	return c.GetRecord(ctx, conn, RecordPriceLevels, id)
}
func (c *Client) CreatePriceLevel(ctx context.Context, conn string, in Input, o ...WriteOptions) (map[string]any, error) {
	return c.CreateRecord(ctx, conn, RecordPriceLevels, in, o...)
}
func (c *Client) UpdatePriceLevel(ctx context.Context, conn, id string, in Input) (map[string]any, error) {
	return c.UpdateRecord(ctx, conn, RecordPriceLevels, id, in)
}

func (c *Client) ListChecks(ctx context.Context, conn string, o ListOptions) (map[string]any, error) {
	return c.ListRecords(ctx, conn, RecordChecks, o)
}
func (c *Client) GetCheck(ctx context.Context, conn, id string) (map[string]any, error) {
	return c.GetRecord(ctx, conn, RecordChecks, id)
}
func (c *Client) CreateCheck(ctx context.Context, conn string, in Input, o ...WriteOptions) (map[string]any, error) {
	return c.CreateRecord(ctx, conn, RecordChecks, in, o...)
}
func (c *Client) UpdateCheck(ctx context.Context, conn, id string, in Input) (map[string]any, error) {
	return c.UpdateRecord(ctx, conn, RecordChecks, id, in)
}
func (c *Client) VoidCheck(ctx context.Context, conn, id, edit string) (map[string]any, error) {
	return c.VoidRecord(ctx, conn, RecordChecks, id, edit)
}

func (c *Client) ListDeposits(ctx context.Context, conn string, o ListOptions) (map[string]any, error) {
	return c.ListRecords(ctx, conn, RecordDeposits, o)
}
func (c *Client) GetDeposit(ctx context.Context, conn, id string) (map[string]any, error) {
	return c.GetRecord(ctx, conn, RecordDeposits, id)
}
func (c *Client) CreateDeposit(ctx context.Context, conn string, in Input, o ...WriteOptions) (map[string]any, error) {
	return c.CreateRecord(ctx, conn, RecordDeposits, in, o...)
}
func (c *Client) UpdateDeposit(ctx context.Context, conn, id string, in Input) (map[string]any, error) {
	return c.UpdateRecord(ctx, conn, RecordDeposits, id, in)
}
func (c *Client) VoidDeposit(ctx context.Context, conn, id, edit string) (map[string]any, error) {
	return c.VoidRecord(ctx, conn, RecordDeposits, id, edit)
}

func (c *Client) ListJournalEntries(ctx context.Context, conn string, o ListOptions) (map[string]any, error) {
	return c.ListRecords(ctx, conn, RecordJournalEntries, o)
}
func (c *Client) GetJournalEntry(ctx context.Context, conn, id string) (map[string]any, error) {
	return c.GetRecord(ctx, conn, RecordJournalEntries, id)
}
func (c *Client) CreateJournalEntry(ctx context.Context, conn string, in Input, o ...WriteOptions) (map[string]any, error) {
	return c.CreateRecord(ctx, conn, RecordJournalEntries, in, o...)
}
func (c *Client) UpdateJournalEntry(ctx context.Context, conn, id string, in Input) (map[string]any, error) {
	return c.UpdateRecord(ctx, conn, RecordJournalEntries, id, in)
}
func (c *Client) VoidJournalEntry(ctx context.Context, conn, id, edit string) (map[string]any, error) {
	return c.VoidRecord(ctx, conn, RecordJournalEntries, id, edit)
}

func (c *Client) ListTransfers(ctx context.Context, conn string, o ListOptions) (map[string]any, error) {
	return c.ListRecords(ctx, conn, RecordTransfers, o)
}
func (c *Client) GetTransfer(ctx context.Context, conn, id string) (map[string]any, error) {
	return c.GetRecord(ctx, conn, RecordTransfers, id)
}
func (c *Client) CreateTransfer(ctx context.Context, conn string, in Input, o ...WriteOptions) (map[string]any, error) {
	return c.CreateRecord(ctx, conn, RecordTransfers, in, o...)
}
func (c *Client) UpdateTransfer(ctx context.Context, conn, id string, in Input) (map[string]any, error) {
	return c.UpdateRecord(ctx, conn, RecordTransfers, id, in)
}
func (c *Client) VoidTransfer(ctx context.Context, conn, id, edit string) (map[string]any, error) {
	return c.VoidRecord(ctx, conn, RecordTransfers, id, edit)
}

func (c *Client) ListVendorCredits(ctx context.Context, conn string, o ListOptions) (map[string]any, error) {
	return c.ListRecords(ctx, conn, RecordVendorCredits, o)
}
func (c *Client) GetVendorCredit(ctx context.Context, conn, id string) (map[string]any, error) {
	return c.GetRecord(ctx, conn, RecordVendorCredits, id)
}
func (c *Client) CreateVendorCredit(ctx context.Context, conn string, in Input, o ...WriteOptions) (map[string]any, error) {
	return c.CreateRecord(ctx, conn, RecordVendorCredits, in, o...)
}
func (c *Client) UpdateVendorCredit(ctx context.Context, conn, id string, in Input) (map[string]any, error) {
	return c.UpdateRecord(ctx, conn, RecordVendorCredits, id, in)
}
func (c *Client) VoidVendorCredit(ctx context.Context, conn, id, edit string) (map[string]any, error) {
	return c.VoidRecord(ctx, conn, RecordVendorCredits, id, edit)
}

func (c *Client) ListItemReceipts(ctx context.Context, conn string, o ListOptions) (map[string]any, error) {
	return c.ListRecords(ctx, conn, RecordItemReceipts, o)
}
func (c *Client) GetItemReceipt(ctx context.Context, conn, id string) (map[string]any, error) {
	return c.GetRecord(ctx, conn, RecordItemReceipts, id)
}
func (c *Client) CreateItemReceipt(ctx context.Context, conn string, in Input, o ...WriteOptions) (map[string]any, error) {
	return c.CreateRecord(ctx, conn, RecordItemReceipts, in, o...)
}
func (c *Client) UpdateItemReceipt(ctx context.Context, conn, id string, in Input) (map[string]any, error) {
	return c.UpdateRecord(ctx, conn, RecordItemReceipts, id, in)
}
func (c *Client) VoidItemReceipt(ctx context.Context, conn, id, edit string) (map[string]any, error) {
	return c.VoidRecord(ctx, conn, RecordItemReceipts, id, edit)
}

func (c *Client) ListOtherNames(ctx context.Context, conn string, o ListOptions) (map[string]any, error) {
	return c.ListRecords(ctx, conn, RecordOtherNames, o)
}
func (c *Client) GetOtherName(ctx context.Context, conn, id string) (map[string]any, error) {
	return c.GetRecord(ctx, conn, RecordOtherNames, id)
}
func (c *Client) CreateOtherName(ctx context.Context, conn string, in Input, o ...WriteOptions) (map[string]any, error) {
	return c.CreateRecord(ctx, conn, RecordOtherNames, in, o...)
}
func (c *Client) UpdateOtherName(ctx context.Context, conn, id string, in Input) (map[string]any, error) {
	return c.UpdateRecord(ctx, conn, RecordOtherNames, id, in)
}

func (c *Client) ListCustomerMessages(ctx context.Context, conn string, o ListOptions) (map[string]any, error) {
	return c.ListRecords(ctx, conn, RecordCustomerMessages, o)
}
func (c *Client) GetCustomerMessage(ctx context.Context, conn, id string) (map[string]any, error) {
	return c.GetRecord(ctx, conn, RecordCustomerMessages, id)
}
func (c *Client) CreateCustomerMessage(ctx context.Context, conn string, in Input, o ...WriteOptions) (map[string]any, error) {
	return c.CreateRecord(ctx, conn, RecordCustomerMessages, in, o...)
}
func (c *Client) UpdateCustomerMessage(ctx context.Context, conn, id string, in Input) (map[string]any, error) {
	return c.UpdateRecord(ctx, conn, RecordCustomerMessages, id, in)
}

func (c *Client) ListVehicles(ctx context.Context, conn string, o ListOptions) (map[string]any, error) {
	return c.ListRecords(ctx, conn, RecordVehicles, o)
}
func (c *Client) GetVehicle(ctx context.Context, conn, id string) (map[string]any, error) {
	return c.GetRecord(ctx, conn, RecordVehicles, id)
}
func (c *Client) CreateVehicle(ctx context.Context, conn string, in Input, o ...WriteOptions) (map[string]any, error) {
	return c.CreateRecord(ctx, conn, RecordVehicles, in, o...)
}
func (c *Client) UpdateVehicle(ctx context.Context, conn, id string, in Input) (map[string]any, error) {
	return c.UpdateRecord(ctx, conn, RecordVehicles, id, in)
}

func (c *Client) ListDateDrivenTerms(ctx context.Context, conn string, o ListOptions) (map[string]any, error) {
	return c.ListRecords(ctx, conn, RecordDateDrivenTerms, o)
}
func (c *Client) GetDateDrivenTerms(ctx context.Context, conn, id string) (map[string]any, error) {
	return c.GetRecord(ctx, conn, RecordDateDrivenTerms, id)
}
func (c *Client) CreateDateDrivenTerms(ctx context.Context, conn string, in Input, o ...WriteOptions) (map[string]any, error) {
	return c.CreateRecord(ctx, conn, RecordDateDrivenTerms, in, o...)
}
func (c *Client) UpdateDateDrivenTerms(ctx context.Context, conn, id string, in Input) (map[string]any, error) {
	return c.UpdateRecord(ctx, conn, RecordDateDrivenTerms, id, in)
}

func (c *Client) GetConnectionStatus(ctx context.Context, connectionId string) (map[string]any, error) {
	return c.request(ctx, "GET", "/v1/connections/"+url.PathEscape(connectionId)+"/status", nil, nil, nil)
}
func (c *Client) GetSyncSchedule(ctx context.Context, connectionId string) (map[string]any, error) {
	return c.request(ctx, "GET", "/v1/connections/"+url.PathEscape(connectionId)+"/sync-schedule", nil, nil, nil)
}
func (c *Client) SetSyncSchedule(ctx context.Context, connectionId string, params map[string]any) (map[string]any, error) {
	return c.request(ctx, "PATCH", "/v1/connections/"+url.PathEscape(connectionId)+"/sync-schedule", nil, params, nil)
}
func (c *Client) PreviewWrite(ctx context.Context, connectionId string, params map[string]any) (map[string]any, error) {
	return c.request(ctx, "POST", "/v1/connections/"+url.PathEscape(connectionId)+"/preview", nil, params, nil)
}
func (c *Client) GetClosingDate(ctx context.Context, connectionId string) (map[string]any, error) {
	return c.request(ctx, "GET", "/v1/connections/"+url.PathEscape(connectionId)+"/closing-date", nil, nil, nil)
}
func (c *Client) SetClosingDate(ctx context.Context, connectionId string, params map[string]any) (map[string]any, error) {
	return c.request(ctx, "PATCH", "/v1/connections/"+url.PathEscape(connectionId)+"/closing-date", nil, params, nil)
}
func (c *Client) GetSchema(ctx context.Context, connectionId string) (map[string]any, error) {
	return c.request(ctx, "GET", "/v1/connections/"+url.PathEscape(connectionId)+"/schema", nil, nil, nil)
}
func (c *Client) ListCustomFieldDefinitions(ctx context.Context, connectionId string, params map[string]any) (map[string]any, error) {
	return c.request(ctx, "GET", "/v1/connections/"+url.PathEscape(connectionId)+"/custom-field-definitions", params, nil, nil)
}
func (c *Client) GetCustomFieldDefinition(ctx context.Context, connectionId string, definitionId string) (map[string]any, error) {
	return c.request(ctx, "GET", "/v1/connections/"+url.PathEscape(connectionId)+"/custom-field-definitions/"+url.PathEscape(definitionId)+"", nil, nil, nil)
}
func (c *Client) CreateCustomFieldDefinition(ctx context.Context, connectionId string, params map[string]any) (map[string]any, error) {
	return c.request(ctx, "POST", "/v1/connections/"+url.PathEscape(connectionId)+"/custom-field-definitions", nil, params, nil)
}
func (c *Client) UpdateCustomFieldDefinition(ctx context.Context, connectionId string, definitionId string, params map[string]any) (map[string]any, error) {
	return c.request(ctx, "PATCH", "/v1/connections/"+url.PathEscape(connectionId)+"/custom-field-definitions/"+url.PathEscape(definitionId)+"", nil, params, nil)
}
func (c *Client) DeleteCustomFieldDefinition(ctx context.Context, connectionId string, definitionId string) (map[string]any, error) {
	return c.request(ctx, "DELETE", "/v1/connections/"+url.PathEscape(connectionId)+"/custom-field-definitions/"+url.PathEscape(definitionId)+"", nil, map[string]any{"confirm": true}, nil)
}
func (c *Client) TestConnection(ctx context.Context, connectionId string) (map[string]any, error) {
	return c.request(ctx, "POST", "/v1/connections/"+url.PathEscape(connectionId)+"/test", nil, map[string]any{}, nil)
}
func (c *Client) ResetMovedFile(ctx context.Context, connectionId string) (map[string]any, error) {
	return c.request(ctx, "POST", "/v1/connections/"+url.PathEscape(connectionId)+"/reset-file", nil, map[string]any{}, nil)
}
func (c *Client) GetChangeFeedSettings(ctx context.Context, connectionId string) (map[string]any, error) {
	return c.request(ctx, "GET", "/v1/connections/"+url.PathEscape(connectionId)+"/change-feed/settings", nil, nil, nil)
}
func (c *Client) SetChangeFeedEnabled(ctx context.Context, connectionId string, params map[string]any) (map[string]any, error) {
	return c.request(ctx, "PATCH", "/v1/connections/"+url.PathEscape(connectionId)+"/change-feed/settings", nil, params, nil)
}
func (c *Client) ListChanges(ctx context.Context, connectionId string, params map[string]any) (map[string]any, error) {
	return c.request(ctx, "GET", "/v1/connections/"+url.PathEscape(connectionId)+"/changes", params, nil, nil)
}
func (c *Client) GetEnterpriseConfig(ctx context.Context, organizationId string) (map[string]any, error) {
	return c.request(ctx, "GET", "/v1/organizations/"+url.PathEscape(organizationId)+"/enterprise", nil, nil, nil)
}
func (c *Client) UpdateEnterpriseConfig(ctx context.Context, organizationId string, params map[string]any) (map[string]any, error) {
	return c.request(ctx, "PATCH", "/v1/organizations/"+url.PathEscape(organizationId)+"/enterprise", nil, params, nil)
}
func (c *Client) GetEnterprisePacket(ctx context.Context, organizationId string) (map[string]any, error) {
	return c.request(ctx, "GET", "/v1/organizations/"+url.PathEscape(organizationId)+"/enterprise/packet", nil, nil, nil)
}
func (c *Client) ExportAuditLog(ctx context.Context, organizationId string, params map[string]any) (map[string]any, error) {
	return c.request(ctx, "GET", "/v1/organizations/"+url.PathEscape(organizationId)+"/audit-log/export", params, nil, nil)
}
func (c *Client) ExportAuditLogCsv(ctx context.Context, organizationId string, params map[string]any) (string, error) {
	return c.requestText(ctx, "GET", "/v1/organizations/"+url.PathEscape(organizationId)+"/audit-log/export", params, nil, nil)
}
func (c *Client) UpdateMemberRole(ctx context.Context, organizationId string, memberId string, params map[string]any) (map[string]any, error) {
	return c.request(ctx, "PATCH", "/v1/organizations/"+url.PathEscape(organizationId)+"/members/"+url.PathEscape(memberId)+"", nil, params, nil)
}
func (c *Client) RemoveMember(ctx context.Context, organizationId string, memberId string) (map[string]any, error) {
	return c.request(ctx, "DELETE", "/v1/organizations/"+url.PathEscape(organizationId)+"/members/"+url.PathEscape(memberId)+"", nil, nil, nil)
}
func (c *Client) ListReports(ctx context.Context, connectionId string) (map[string]any, error) {
	return c.request(ctx, "GET", "/v1/connections/"+url.PathEscape(connectionId)+"/reports", nil, nil, nil)
}
func (c *Client) GetReport(ctx context.Context, connectionId string, reportType string, params map[string]any) (map[string]any, error) {
	return c.request(ctx, "GET", "/v1/connections/"+url.PathEscape(connectionId)+"/reports/"+url.PathEscape(reportType)+"", params, nil, nil)
}
func (c *Client) ExportReportCsv(ctx context.Context, connectionId string, reportType string, params map[string]any) (string, error) {
	return c.requestText(ctx, "GET", "/v1/connections/"+url.PathEscape(connectionId)+"/reports/"+url.PathEscape(reportType)+"", params, nil, nil)
}
func (c *Client) ListInventoryQuantities(ctx context.Context, connectionId string, params map[string]any) (map[string]any, error) {
	return c.request(ctx, "GET", "/v1/connections/"+url.PathEscape(connectionId)+"/inventory/quantities", params, nil, nil)
}
func (c *Client) ListInventorySites(ctx context.Context, connectionId string, params map[string]any) (map[string]any, error) {
	return c.request(ctx, "GET", "/v1/connections/"+url.PathEscape(connectionId)+"/inventory/sites", params, nil, nil)
}
func (c *Client) ListInventoryAssemblies(ctx context.Context, connectionId string, params map[string]any) (map[string]any, error) {
	return c.request(ctx, "GET", "/v1/connections/"+url.PathEscape(connectionId)+"/inventory/assemblies", params, nil, nil)
}
func (c *Client) GetInventoryAssembly(ctx context.Context, connectionId string, assemblyId string) (map[string]any, error) {
	return c.request(ctx, "GET", "/v1/connections/"+url.PathEscape(connectionId)+"/inventory/assemblies/"+url.PathEscape(assemblyId)+"", nil, nil, nil)
}
func (c *Client) ListAttachments(ctx context.Context, connectionId string, params map[string]any) (map[string]any, error) {
	return c.request(ctx, "GET", "/v1/connections/"+url.PathEscape(connectionId)+"/attachments", params, nil, nil)
}
func (c *Client) UploadAttachment(ctx context.Context, connectionId string, params map[string]any) (map[string]any, error) {
	return c.request(ctx, "POST", "/v1/connections/"+url.PathEscape(connectionId)+"/attachments", nil, params, nil)
}
func (c *Client) GetAttachment(ctx context.Context, connectionId string, attachmentId string) (map[string]any, error) {
	return c.request(ctx, "GET", "/v1/connections/"+url.PathEscape(connectionId)+"/attachments/"+url.PathEscape(attachmentId)+"", nil, nil, nil)
}
func (c *Client) DownloadAttachment(ctx context.Context, connectionId string, attachmentId string, params map[string]any) (map[string]any, error) {
	return c.request(ctx, "GET", "/v1/connections/"+url.PathEscape(connectionId)+"/attachments/"+url.PathEscape(attachmentId)+"", params, nil, nil)
}
func (c *Client) DeleteAttachment(ctx context.Context, connectionId string, attachmentId string) (map[string]any, error) {
	return c.request(ctx, "DELETE", "/v1/connections/"+url.PathEscape(connectionId)+"/attachments/"+url.PathEscape(attachmentId)+"", nil, map[string]any{"confirm": true}, nil)
}
func (c *Client) ListInventoryAdjustments(ctx context.Context, connectionId string, params map[string]any) (map[string]any, error) {
	return c.request(ctx, "GET", "/v1/connections/"+url.PathEscape(connectionId)+"/inventory/adjustments", params, nil, nil)
}
func (c *Client) CreateInventoryAdjustment(ctx context.Context, connectionId string, params map[string]any) (map[string]any, error) {
	return c.request(ctx, "POST", "/v1/connections/"+url.PathEscape(connectionId)+"/inventory/adjustments", nil, params, nil)
}
func (c *Client) ListInventoryTransfers(ctx context.Context, connectionId string, params map[string]any) (map[string]any, error) {
	return c.request(ctx, "GET", "/v1/connections/"+url.PathEscape(connectionId)+"/inventory/transfers", params, nil, nil)
}
func (c *Client) CreateInventoryTransfer(ctx context.Context, connectionId string, params map[string]any) (map[string]any, error) {
	return c.request(ctx, "POST", "/v1/connections/"+url.PathEscape(connectionId)+"/inventory/transfers", nil, params, nil)
}
func (c *Client) ListInventoryBuilds(ctx context.Context, connectionId string, params map[string]any) (map[string]any, error) {
	return c.request(ctx, "GET", "/v1/connections/"+url.PathEscape(connectionId)+"/inventory/builds", params, nil, nil)
}
func (c *Client) CreateInventoryBuild(ctx context.Context, connectionId string, params map[string]any) (map[string]any, error) {
	return c.request(ctx, "POST", "/v1/connections/"+url.PathEscape(connectionId)+"/inventory/builds", nil, params, nil)
}
func (c *Client) ListInventorySerialLots(ctx context.Context, connectionId string, params map[string]any) (map[string]any, error) {
	return c.request(ctx, "GET", "/v1/connections/"+url.PathEscape(connectionId)+"/inventory/serial-lots", params, nil, nil)
}
func (c *Client) CreateWebhookEndpoint(ctx context.Context, params map[string]any) (map[string]any, error) {
	return c.request(ctx, "POST", "/v1/webhook-endpoints", nil, params, nil)
}
func (c *Client) ListWebhookEndpoints(ctx context.Context, params map[string]any) (map[string]any, error) {
	return c.request(ctx, "GET", "/v1/webhook-endpoints", params, nil, nil)
}
func (c *Client) GetWebhookEndpoint(ctx context.Context, endpointId string) (map[string]any, error) {
	return c.request(ctx, "GET", "/v1/webhook-endpoints/"+url.PathEscape(endpointId)+"", nil, nil, nil)
}
func (c *Client) UpdateWebhookEndpoint(ctx context.Context, endpointId string, params map[string]any) (map[string]any, error) {
	return c.request(ctx, "PATCH", "/v1/webhook-endpoints/"+url.PathEscape(endpointId)+"", nil, params, nil)
}
func (c *Client) DeleteWebhookEndpoint(ctx context.Context, endpointId string) (map[string]any, error) {
	return c.request(ctx, "DELETE", "/v1/webhook-endpoints/"+url.PathEscape(endpointId)+"", nil, nil, nil)
}
func (c *Client) RotateWebhookSecret(ctx context.Context, endpointId string) (map[string]any, error) {
	return c.request(ctx, "POST", "/v1/webhook-endpoints/"+url.PathEscape(endpointId)+"/rotate-secret", nil, map[string]any{}, nil)
}
func (c *Client) SendWebhookTestEvent(ctx context.Context, endpointId string) (map[string]any, error) {
	return c.request(ctx, "POST", "/v1/webhook-endpoints/"+url.PathEscape(endpointId)+"/test", nil, map[string]any{}, nil)
}
func (c *Client) ListWebhookDeliveries(ctx context.Context, params map[string]any) (map[string]any, error) {
	return c.request(ctx, "GET", "/v1/webhook-deliveries", params, nil, nil)
}
func (c *Client) RetryWebhookDelivery(ctx context.Context, deliveryId string) (map[string]any, error) {
	return c.request(ctx, "POST", "/v1/webhook-deliveries/"+url.PathEscape(deliveryId)+"/retry", nil, map[string]any{}, nil)
}
func (c *Client) ReplayWebhookDelivery(ctx context.Context, deliveryId string) (map[string]any, error) {
	return c.request(ctx, "POST", "/v1/webhook-deliveries/"+url.PathEscape(deliveryId)+"/replay", nil, map[string]any{}, nil)
}
func (c *Client) ListWebhookEvents(ctx context.Context, params map[string]any) (map[string]any, error) {
	return c.request(ctx, "GET", "/v1/webhook-events", params, nil, nil)
}
func (c *Client) SeedSample(ctx context.Context) (map[string]any, error) {
	return c.request(ctx, "POST", "/v1/sample/seed", nil, map[string]any{}, nil)
}
func (c *Client) ResetSample(ctx context.Context) (map[string]any, error) {
	return c.request(ctx, "POST", "/v1/sample/reset", nil, map[string]any{}, nil)
}
func (c *Client) ExportSample(ctx context.Context) (map[string]any, error) {
	return c.request(ctx, "GET", "/v1/sample/export", nil, nil, nil)
}
func (c *Client) ListSandboxFaults(ctx context.Context) (map[string]any, error) {
	return c.request(ctx, "GET", "/v1/sample/faults", nil, nil, nil)
}
func (c *Client) ActivateSandboxFault(ctx context.Context, faultId string) (map[string]any, error) {
	return c.request(ctx, "POST", "/v1/sample/faults/"+url.PathEscape(faultId)+"/activate", nil, map[string]any{}, nil)
}
func (c *Client) ClearSandboxFault(ctx context.Context) (map[string]any, error) {
	return c.request(ctx, "POST", "/v1/sample/faults/clear", nil, map[string]any{}, nil)
}
func (c *Client) GetPlayground(ctx context.Context) (map[string]any, error) {
	return c.request(ctx, "GET", "/v1/sample/playground", nil, nil, nil)
}
func (c *Client) RunPlayground(ctx context.Context, params map[string]any) (map[string]any, error) {
	return c.request(ctx, "POST", "/v1/sample/playground/run", nil, params, nil)
}
func (c *Client) GetStatus(ctx context.Context) (map[string]any, error) {
	return c.request(ctx, "GET", "/v1/status", nil, nil, nil)
}
func (c *Client) GetStatusHistory(ctx context.Context, params map[string]any) (map[string]any, error) {
	return c.request(ctx, "GET", "/v1/status/history", params, nil, nil)
}
func (c *Client) GetStatusLatency(ctx context.Context) (map[string]any, error) {
	return c.request(ctx, "GET", "/v1/status/latency", nil, nil, nil)
}
func (c *Client) SubscribeStatus(ctx context.Context, params map[string]any) (map[string]any, error) {
	return c.request(ctx, "POST", "/v1/status/subscribe", nil, params, nil)
}
func (c *Client) UnsubscribeStatus(ctx context.Context, params map[string]any) (map[string]any, error) {
	return c.request(ctx, "POST", "/v1/status/unsubscribe", nil, params, nil)
}
func (c *Client) CreateApiKey(ctx context.Context, connectionId string, params map[string]any) (map[string]any, error) {
	return c.request(ctx, "POST", "/v1/connections/"+url.PathEscape(connectionId)+"/api-keys", nil, params, nil)
}
func (c *Client) ListApiKeys(ctx context.Context, connectionId string) (map[string]any, error) {
	return c.request(ctx, "GET", "/v1/connections/"+url.PathEscape(connectionId)+"/api-keys", nil, nil, nil)
}
func (c *Client) RenameApiKey(ctx context.Context, connectionId string, keyId string, params map[string]any) (map[string]any, error) {
	return c.request(ctx, "PATCH", "/v1/connections/"+url.PathEscape(connectionId)+"/api-keys/"+url.PathEscape(keyId)+"", nil, params, nil)
}
func (c *Client) RevokeApiKey(ctx context.Context, connectionId string, keyId string) (map[string]any, error) {
	return c.request(ctx, "DELETE", "/v1/connections/"+url.PathEscape(connectionId)+"/api-keys/"+url.PathEscape(keyId)+"", nil, nil, nil)
}
