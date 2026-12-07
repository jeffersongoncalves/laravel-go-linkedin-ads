package linkedinads_test

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"

	linkedinads "github.com/jeffersongoncalves/laravel-go-linkedin-ads"
)

func newApp(t *testing.T) (*laraveltest.Client, *httpclienttest.Fake) {
	t.Helper()
	client := laraveltest.New(t, laravel.Options{Packages: []laravel.Package{linkedinads.New()}},
		laraveltest.Env(map[string]string{"LINKEDIN_ADS_ACCESS_TOKEN": "tok"}))
	return client, httpclienttest.New(client)
}

func TestCallsTheMarketingAPI(t *testing.T) {
	client, fake := newApp(t)
	fake.Respond("*", httpclienttest.JSON(map[string]any{"elements": []any{}}))
	ctx := client.Context()
	ads := linkedinads.From(ctx)
	day := func(d int) time.Time { return time.Date(2026, 1, d, 0, 0, 0, 0, time.UTC) }
	if _, err := ads.Campaigns(ctx, "42"); err != nil {
		t.Fatal(err)
	}
	if _, err := ads.CreateCampaign(ctx, "42", "7", linkedinads.NewCampaign("Launch")); err != nil {
		t.Fatal(err)
	}
	if _, err := ads.CampaignAnalytics(ctx, "9", day(1), day(31)); err != nil {
		t.Fatal(err)
	}
	if _, err := ads.UpdateCampaignStatus(ctx, "9", "ACTIVE"); err != nil {
		t.Fatal(err)
	}

	sent := fake.Sent()
	if !strings.HasPrefix(sent[0].URL, "https://api.linkedin.com/v2/adCampaignsV2?") ||
		!strings.Contains(sent[0].URL, "urn%3Ali%3AsponsoredAccount%3A42") ||
		sent[0].Header.Get("Authorization") != "Bearer tok" || sent[0].Header.Get("X-RestLi-Protocol-Version") != "2.0.0" {
		t.Errorf("campaigns request = %s %v", sent[0].URL, sent[0].Header)
	}
	var created struct {
		CampaignGroup string
		UnitCost      struct{ Amount float64 }
		Status        string
	}
	if json.Unmarshal(sent[1].Body, &created) != nil || created.CampaignGroup != "urn:li:sponsoredCampaignGroup:7" ||
		created.UnitCost.Amount != 5 || created.Status != "PAUSED" {
		t.Errorf("create = %s", sent[1].Body)
	}
	if !strings.Contains(sent[2].URL, "dateRange.end.day=31") || !strings.Contains(sent[2].URL, "dateRange.start.month=1") {
		t.Errorf("analytics = %s", sent[2].URL)
	}
	if !strings.HasSuffix(sent[3].URL, "/adCampaignsV2/9") || !strings.Contains(string(sent[3].Body), `{"patch":{"$set":{"status":"ACTIVE"}}}`) {
		t.Errorf("status = %s %s", sent[3].URL, sent[3].Body)
	}
}

func TestErrors(t *testing.T) {
	client, fake := newApp(t)
	fake.Respond("*", httpclienttest.JSON(map[string]any{"message": "Invalid access token", "status": 401}).WithStatus(401))
	ctx := client.Context()
	var api *linkedinads.APIError
	if _, err := linkedinads.WithConfig(linkedinads.DefaultConfig()).Accounts(ctx); !errors.As(err, &api) ||
		api.Status != 401 || api.Message != "Invalid access token" {
		t.Errorf("Accounts = %v", err)
	}
	if fake.Sent()[0].Header.Get("Authorization") != "" {
		t.Error("sent an Authorization header without a token")
	}
}
