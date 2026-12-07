![Laravel Go LinkedIn Ads](banners/laravel-go-linkedin-ads.png)

# Laravel Go LinkedIn Ads

[![Release](https://img.shields.io/github/v/release/jeffersongoncalves/laravel-go-linkedin-ads?style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-linkedin-ads/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/jeffersongoncalves/laravel-go-linkedin-ads/tests.yml?branch=main&label=tests&style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-linkedin-ads/actions/workflows/tests.yml)
[![License](https://img.shields.io/github/license/jeffersongoncalves/laravel-go-linkedin-ads?style=flat-square)](LICENSE.md)

LinkedIn Marketing API client for [Laravel for Go](https://go.laravel.com): ad accounts, campaigns (list, create, status), campaign analytics, creatives and audience counts.

Go port of [jeffersongoncalves/laravel-linkedin-ads](https://github.com/jeffersongoncalves/laravel-linkedin-ads). Where the PHP package returns `null` on failure, every method here returns an `error`: API failures are a `*linkedinads.APIError` with the body's `message`.

> Laravel for Go is in beta (0.x). This module follows it and may break with it until 1.0.

## Installation

```bash
go get github.com/jeffersongoncalves/laravel-go-linkedin-ads
```

```go
import linkedinads "github.com/jeffersongoncalves/laravel-go-linkedin-ads"

laravel.Options{
	Packages: []laravel.Package{linkedinads.New()},
}
```

## Configuration

| Env | Default | Meaning |
|---|---|---|
| `LINKEDIN_ADS_ACCESS_TOKEN` | | OAuth token (empty sends no `Authorization` header) |
| `LINKEDIN_ADS_API_VERSION` | `v2` | |
| `LINKEDIN_ADS_TIMEOUT` | `8` | Seconds |

## Usage

```go
ads := linkedinads.From(r)

accounts, err := ads.Accounts(r)
campaigns, err := ads.Campaigns(r, "42") // campaigns["elements"]

c := linkedinads.NewCampaign("Launch") // SPONSORED_UPDATES, CPC, 5.00 USD, 100.00 USD/day
c.DailyBudget = 250
created, err := ads.CreateCampaign(r, "42", "7", c) // starts PAUSED
ads.UpdateCampaignStatus(r, "9", "ACTIVE")

stats, err := ads.CampaignAnalytics(r, "9", start, end) // inclusive dates
creatives, err := ads.Creatives(r, "9")
size, err := ads.AudienceCount(r, map[string]any{"include": map[string]any{}})

// Anything else
result, err := ads.Get(r, "/me", nil)
```

## Testing

```bash
go test ./...
```

## License

The MIT License (MIT). See [LICENSE](LICENSE.md).
