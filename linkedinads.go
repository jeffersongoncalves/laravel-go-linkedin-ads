// Package linkedinads is a LinkedIn Marketing API client for Laravel for Go: ad accounts,
// campaigns (list, create, status), campaign analytics, creatives and audience counts.
package linkedinads

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/httpclient"
)

// APIError is a LinkedIn error answer (message from the body when present).
type APIError struct {
	Status  int
	Message string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("linkedinads: LinkedIn API error (%d): %s", e.Status, e.Message)
}

// Result is a Marketing API answer, such as {"elements": [...], "paging": {...}}.
type Result = map[string]any

// Config holds the package settings.
type Config struct {
	// AccessToken is LINKEDIN_ADS_ACCESS_TOKEN. Empty sends no Authorization header.
	AccessToken string
	// APIVersion is LINKEDIN_ADS_API_VERSION, default v2.
	APIVersion string
	// Timeout is LINKEDIN_ADS_TIMEOUT in seconds, default 8.
	Timeout time.Duration
}

// DefaultConfig is the config without env vars.
func DefaultConfig() Config { return Config{APIVersion: "v2", Timeout: 8 * time.Second} }

// Campaign holds the settings for CreateCampaign. Amounts are in USD.
type Campaign struct {
	Name        string
	Type        string  // default SPONSORED_UPDATES
	CostType    string  // default CPC
	UnitCost    float64 // default 5.00
	DailyBudget float64 // default 100.00
}

// NewCampaign returns a campaign with the defaults.
func NewCampaign(name string) Campaign {
	return Campaign{Name: name, Type: "SPONSORED_UPDATES", CostType: "CPC", UnitCost: 5, DailyBudget: 100}
}

// Ads is the LinkedIn Marketing API client.
type Ads struct {
	configure []func(cfg *Config)
	config    Config
}

// New returns the package. configure runs after the env vars.
func New(configure ...func(cfg *Config)) *Ads {
	cfg := DefaultConfig()
	for _, c := range configure {
		c(&cfg)
	}
	return &Ads{configure: configure, config: cfg}
}

// WithConfig returns a client for cfg (for use without registering the package).
func WithConfig(cfg Config) *Ads { return &Ads{config: cfg} }

// Register reads LINKEDIN_ADS_*.
func (a *Ads) Register(app *laravel.Registrar) error {
	env := app.Env()
	cfg := DefaultConfig()
	cfg.AccessToken = env.String("LINKEDIN_ADS_ACCESS_TOKEN", "")
	cfg.APIVersion = env.String("LINKEDIN_ADS_API_VERSION", cfg.APIVersion)
	cfg.Timeout = time.Duration(env.Int("LINKEDIN_ADS_TIMEOUT", 8)) * time.Second
	for _, c := range a.configure {
		c(&cfg)
	}
	a.config = cfg
	app.Services(a)
	return nil
}

// From resolves the registered service.
func From(ctx context.Context) *Ads { return laravel.ServicesOf[*Ads](ctx) }

func (a *Ads) http() *httpclient.Client {
	c := httpclient.BaseURL("https://api.linkedin.com/"+a.config.APIVersion).Timeout(a.config.Timeout).
		AcceptJSON().Header("X-RestLi-Protocol-Version", "2.0.0")
	if a.config.AccessToken != "" {
		c = c.Token(a.config.AccessToken)
	}
	return c
}

func decode(res *httpclient.Response, err error) (Result, error) {
	if err != nil {
		return nil, err
	}
	if res.Failed() {
		message := string(res.Body)
		var body struct{ Message string }
		if json.Unmarshal(res.Body, &body) == nil && body.Message != "" {
			message = body.Message
		}
		return nil, &APIError{Status: res.Status, Message: message}
	}
	var result Result
	if len(res.Body) == 0 {
		return result, nil
	}
	return result, json.Unmarshal(res.Body, &result)
}

// Get reads a Marketing API path.
func (a *Ads) Get(ctx context.Context, path string, query url.Values) (Result, error) {
	return decode(a.http().Query(query).Get(ctx, path))
}

// Post writes to a Marketing API path.
func (a *Ads) Post(ctx context.Context, path string, data any) (Result, error) {
	return decode(a.http().JSON(data).Post(ctx, path))
}

// Accounts lists the token's ad accounts.
func (a *Ads) Accounts(ctx context.Context) (Result, error) {
	return a.Get(ctx, "/adAccountsV2", url.Values{"q": {"search"}})
}

// Campaigns lists an ad account's campaigns.
func (a *Ads) Campaigns(ctx context.Context, accountID string) (Result, error) {
	return a.Get(ctx, "/adCampaignsV2", url.Values{"q": {"search"},
		"search.account.values[0]": {"urn:li:sponsoredAccount:" + accountID}})
}

// CreateCampaign creates a campaign in a campaign group. It starts PAUSED.
func (a *Ads) CreateCampaign(ctx context.Context, accountID, campaignGroupID string, c Campaign) (Result, error) {
	usd := func(amount float64) map[string]any { return map[string]any{"amount": amount, "currencyCode": "USD"} }
	return a.Post(ctx, "/adCampaignsV2", map[string]any{
		"account":       "urn:li:sponsoredAccount:" + accountID,
		"campaignGroup": "urn:li:sponsoredCampaignGroup:" + campaignGroupID,
		"name":          c.Name,
		"type":          c.Type,
		"costType":      c.CostType,
		"unitCost":      usd(c.UnitCost),
		"dailyBudget":   usd(c.DailyBudget),
		"status":        "PAUSED",
	})
}

// UpdateCampaignStatus sets a campaign's status (ACTIVE, PAUSED, ARCHIVED).
func (a *Ads) UpdateCampaignStatus(ctx context.Context, campaignID, status string) (Result, error) {
	return a.Post(ctx, "/adCampaignsV2/"+campaignID,
		map[string]any{"patch": map[string]any{"$set": map[string]string{"status": status}}})
}

// CampaignAnalytics returns impressions, clicks, cost and conversions between two dates
// (inclusive).
func (a *Ads) CampaignAnalytics(ctx context.Context, campaignID string, start, end time.Time) (Result, error) {
	q := url.Values{
		"q":         {"analytics"},
		"pivot":     {"CAMPAIGN"},
		"campaigns": {"urn:li:sponsoredCampaign:" + campaignID},
		"fields":    {"impressions,clicks,costInLocalCurrency,conversions"},
	}
	for name, d := range map[string]time.Time{"start": start, "end": end} {
		q.Set("dateRange."+name+".year", strconv.Itoa(d.Year()))
		q.Set("dateRange."+name+".month", strconv.Itoa(int(d.Month())))
		q.Set("dateRange."+name+".day", strconv.Itoa(d.Day()))
	}
	return a.Get(ctx, "/adAnalyticsV2", q)
}

// Creatives lists a campaign's creatives.
func (a *Ads) Creatives(ctx context.Context, campaignID string) (Result, error) {
	return a.Get(ctx, "/adCreativesV2", url.Values{"q": {"search"},
		"search.campaign.values[0]": {"urn:li:sponsoredCampaign:" + campaignID}})
}

// AudienceCount returns the audience size for targeting criteria.
func (a *Ads) AudienceCount(ctx context.Context, targeting any) (Result, error) {
	return a.Post(ctx, "/audienceCountsV2", map[string]any{"audienceCriteria": targeting})
}
