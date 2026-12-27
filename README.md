# TV Guide API: Go client

The official Go client for the [TV Guide API](https://tvguideapi.com): worldwide TV listings for 250 countries, what is on now on every channel, sport on TV with the channels that show it, shows and episodes, and schedule history back to 2010.

[Website](https://tvguideapi.com) · [Documentation](https://tvguideapi.com/documentation) · [Get a free key](https://tvguideapi.com/account) · [Plans](https://tvguideapi.com/pricing) · [Support](https://tvguideapi.com/support)

```go
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/TVGuideAPI-com/go-sdk"
)

func main() {
	tvg := tvguideapi.NewClient("tvg_live_...")

	now, err := tvg.Countries.Now(context.Background(), "GB", nil)
	if err != nil {
		log.Fatal(err)
	}
	for _, row := range now.Rows() {
		fmt.Printf("%s: %s\n", row.String("name"), row.String("now.title"))
	}
}
```

## Contents

- [Why the TV Guide API](#why-the-tv-guide-api)
- [Install](#install)
- [Quick start](#quick-start)
- [Recipes](#recipes): [tonight on TV](#tonight-on-tv) · [one channel's day](#one-channels-day) · [a guide grid](#a-guide-grid) · [sport on TV](#sport-on-tv) · [when a team plays](#when-a-team-plays) · [when a show is on](#when-a-show-is-on) · [the archive](#the-archive) · [keep a copy in step](#keep-a-copy-in-step) · [several calls at once](#several-calls-at-once)
- [Every endpoint](#every-endpoint)
- [Paging](#paging)
- [Times and days](#times-and-days)
- [Errors](#errors)
- [Limits and retries](#limits-and-retries)
- [Settings](#settings)
- [TV guides by country](#tv-guides-by-country)
- [Questions](#questions)

## Why the TV Guide API

- 250 countries and tens of thousands of channels, joined to one channel registry. See [coverage by country](https://tvguideapi.com/coverage).
- Every listing checked against the other feeds for the same channel, with shifted clocks put right and the confidence said on each slot.
- Programmes joined to their show and episode (season, number, episode name, first air date, cast), so a slot is more than a title.
- Sport on TV: fixtures found in every country's guides, with every channel showing each match and whether it is live.
- An archive of past schedules back to 2010 for the channels we hold history for, with the same fields as today.
- A change feed to keep your own copy in step, and an [MCP server](https://tvguideapi.com/mcp) for AI assistants.

## Install

```bash
go get github.com/TVGuideAPI-com/go-sdk
```

Go 1.23 or newer. It uses the standard library and nothing else.

## Quick start

1. Get a [free key](https://tvguideapi.com/account). No card is needed.
2. Set it as `TVG_KEY`, or pass it to `tvguideapi.NewClient("tvg_live_...")`.
3. Ask for something. This works on the free key, which reads yesterday:

```go
found, err := tvg.Channels.Search(ctx, "BBC One", &tvguideapi.ChannelsSearchParams{Country: "GB"})
if err != nil {
	return err
}
for _, channel := range found.Rows()[:1] {
	day, err := tvg.Channels.Schedule(ctx, channel.String("id"), nil)
	if err != nil {
		return err
	}
	for _, slot := range day.Rows() {
		fmt.Println(slot.String("start"), slot.String("title"))
	}
}
```

One client is enough for a whole program, and many goroutines can use it at once. An answer holds the data, and also tells you about the call. A dot in a name goes inside: `String("now.title")`. A field that is missing comes back empty, and `Has` tells whether it is there:

```go
channels, err := tvg.Countries.Channels(ctx, "GB", &tvguideapi.CountriesChannelsParams{Limit: 50})
if err != nil {
	return err
}
fmt.Println(len(channels.Rows()))              // the rows of this page
fmt.Println(channels.Rows()[0].String("name")) // one field of one row
fmt.Println(channels.Meta)                     // paging, and how long it took
fmt.Println(tvg.Limits().QuotaRemaining)       // calls left
```

What a call must have goes first. Everything else is a field of its `Params`, and `nil` when there is nothing to choose.

To read an answer into a type of your own:

```go
answer, err := tvg.Channels.Search(ctx, "Sky Sports", &tvguideapi.ChannelsSearchParams{Country: "GB"})
if err != nil {
	return err
}
var own []struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}
if err := answer.Decode(&own); err != nil {
	return err
}
for _, c := range own {
	fmt.Println(c.ID, c.Name)
}
```

There are more ready-to-run programs in [`examples/`](examples). The shorter pieces here stand inside a function that returns an error.

## Recipes

The free key reads yesterday's schedules, every channel list and the coverage figures. Today, the days ahead and sport are on the [paid plans](https://tvguideapi.com/pricing).

### Tonight on TV

```go
tonight, err := tvg.Countries.Tonight(ctx, "GB", &tvguideapi.CountriesTonightParams{FromHour: 20})
if err != nil {
	return err
}
for _, channel := range tonight.Rows() {
	fmt.Println(channel.String("name"))
	for _, slot := range channel.Rows("slots") {
		fmt.Println(" ", slot.String("start"), slot.String("title"), slot.String("sub_title"))
	}
}
```

### One channel's day

```go
bbc, err := tvg.Channels.Search(ctx, "BBC One", &tvguideapi.ChannelsSearchParams{Country: "GB"})
if err != nil {
	return err
}
id := bbc.Rows()[0].String("id")
yesterday := tvguideapi.Day(time.Now().UTC().AddDate(0, 0, -1))
day, err := tvg.Channels.Schedule(ctx, id, &tvguideapi.ChannelsScheduleParams{Date: yesterday, Tz: "Europe/London"})
if err != nil {
	return err
}
fmt.Println(len(day.Rows()), "programmes on", yesterday)

next, err := tvg.Channels.Next(ctx, id, &tvguideapi.ChannelsNextParams{Count: 5})
if err != nil {
	return err
}
for _, p := range next.Rows() {
	fmt.Println("then", p.String("title"))
}
```

### A guide grid

Up to 50 channels over any window, with only the fields you want:

```go
itv, err := tvg.Channels.Search(ctx, "ITV", &tvguideapi.ChannelsSearchParams{Country: "GB", Limit: 5})
if err != nil {
	return err
}
var ids []string
for _, c := range itv.Rows() {
	ids = append(ids, c.String("id"))
}
from := time.Now()
grid, err := tvg.Guide.Grid(ctx, strings.Join(ids, ","), tvguideapi.Moment(from), tvguideapi.Moment(from.Add(3*time.Hour)), &tvguideapi.GuideGridParams{Fields: "channel,start,title"})
if err != nil {
	return err
}
fmt.Println(len(grid.Rows()), "programmes in the next three hours")
```

### Sport on TV

Every match with the channels that show it. A showing is `live`, `delayed`, `repeat` or `highlights`:

```go
today := time.Now()
events, err := tvg.Sport.Events(ctx, &tvguideapi.SportEventsParams{
	Sport: "football", Country: "GB", Include: "broadcasts", Limit: 50,
	From: tvguideapi.Moment(today), To: tvguideapi.Moment(today.AddDate(0, 0, 3)),
})
if err != nil {
	return err
}
for _, match := range events.Rows() {
	fmt.Println(match.String("start"), match.String("name"))
	for _, showing := range match.Rows("broadcasts") {
		if showing.String("status") == "live" {
			fmt.Println("  live on", showing.String("channel_name"))
		}
	}
}
```

### When a team plays

```go
teams, err := tvg.Sport.Teams(ctx, "Arsenal", &tvguideapi.SportTeamsParams{Sport: "football"})
if err != nil {
	return err
}
matches, err := tvg.Sport.TeamEvents(ctx, teams.Rows()[0].String("id"), &tvguideapi.SportTeamEventsParams{Country: "GB"})
if err != nil {
	return err
}
for _, match := range matches.Rows() {
	fmt.Println(match.String("start"), match.String("name"))
}
```

### When a show is on

```go
shows, err := tvg.Shows.Search(ctx, "EastEnders", nil)
if err != nil {
	return err
}
airings, err := tvg.Shows.Airings(ctx, shows.Rows()[0].String("id"), &tvguideapi.ShowsAiringsParams{Country: "GB", Days: 7})
if err != nil {
	return err
}
for _, airing := range airings.Rows() {
	fmt.Println(airing.String("start"), airing.String("channel"), "new:", airing.Bool("new"))
}
```

### The archive

On the Archive plan, any channel's past schedules, up to 31 days a call:

```go
one, err := tvg.Channels.Search(ctx, "BBC One", &tvguideapi.ChannelsSearchParams{Country: "GB"})
if err != nil {
	return err
}
christmas, err := tvg.Channels.History(ctx, one.Rows()[0].String("id"), "2025-12-24T00:00:00Z", "2025-12-26T00:00:00Z", nil)
if err != nil {
	return err
}
fmt.Println(len(christmas.Rows()), "programmes")
```

For most channels the archive begins in 2023 or later, and for some in 2010. How far back each country goes is on its [coverage page](https://tvguideapi.com/coverage).

### Keep a copy in step

Read what moved, came in or went out since you last asked, instead of the whole guide again:

```go
since := tvguideapi.Moment(time.Now().Add(-time.Hour)) // or the moment you kept last time
changes, err := tvg.Guide.Changes(ctx, since, &tvguideapi.GuideChangesParams{Country: "IE"})
if err != nil {
	return err
}
for change, err := range changes.All(ctx) {
	if err != nil {
		return err
	}
	fmt.Println(change.String("op"), change.String("id"), change.String("start"), change.String("title")) // into your own database here
}
fmt.Println("next time from", changes.Meta.String("until"))
```

### Several calls at once

Every call takes a `context.Context`, so several can run side by side and stop together. Keep to three or so: the API takes four calls at a time. One too many waits and tries again by itself.

```go
countries := []string{"GB", "IE", "FR"}
answers, failed := make([]*tvguideapi.Response, len(countries)), make([]error, len(countries))
var wg sync.WaitGroup
for i, country := range countries {
	wg.Add(1)
	go func() {
		defer wg.Done()
		answers[i], failed[i] = tvg.Countries.Now(ctx, country, nil)
	}()
}
wg.Wait()
if err := errors.Join(failed...); err != nil {
	return err
}
for i, country := range countries {
	fmt.Println(country, len(answers[i].Rows()), "channels")
}
```

## Every endpoint

### Channels

| Call | Endpoint | What it gives |
|---|---|---|
| `Channels.List` | [`GET /v1/channels`](https://tvguideapi.com/documentation/channels) | Every channel, by country, language or category |
| `Channels.Search` | [`GET /v1/channels/search`](https://tvguideapi.com/documentation/channels-search) | Channels by name |
| `Channels.Get` | [`GET /v1/channels/{id}`](https://tvguideapi.com/documentation/channels-id) | One channel |
| `Channels.Schedule` | [`GET /v1/channels/{id}/schedule`](https://tvguideapi.com/documentation/channels-id-schedule) | A channel's day, programme by programme. Yesterday's opens with a free key |
| `Channels.Now` | [`GET /v1/channels/{id}/now`](https://tvguideapi.com/documentation/channels-id-now) | Now and next on a channel |
| `Channels.Next` | [`GET /v1/channels/{id}/next`](https://tvguideapi.com/documentation/channels-id-next) | The programmes that come next on a channel |
| `Channels.FreeView` | [`GET /v1/channels/{id}/free-view`](https://tvguideapi.com/documentation/channels-id-free-view) | Where a channel can be watched free |
| `Channels.History` | [`GET /v1/channels/{id}/history`](https://tvguideapi.com/documentation/channels-id-history) | A channel's past schedules, up to 31 days a call. Needs the Archive plan |

### Countries

| Call | Endpoint | What it gives |
|---|---|---|
| `Countries.List` | [`GET /v1/countries`](https://tvguideapi.com/documentation/countries) | Every country, with its number of channels |
| `Countries.Get` | [`GET /v1/countries/{country}`](https://tvguideapi.com/documentation/countries-country) | One country, and how full its data is |
| `Countries.Channels` | [`GET /v1/countries/{country}/channels`](https://tvguideapi.com/documentation/countries-country-channels) | Every channel of a country |
| `Countries.Now` | [`GET /v1/countries/{country}/now`](https://tvguideapi.com/documentation/countries-country-now) | Now and next on every channel of a country, in one call |
| `Countries.Tonight` | [`GET /v1/countries/{country}/tonight`](https://tvguideapi.com/documentation/countries-country-tonight) | This evening on every channel of a country |
| `Countries.Coverage` | [`GET /v1/countries/{country}/coverage`](https://tvguideapi.com/documentation/countries-country-coverage) | How full a country's data is on a day |

### Guide

| Call | Endpoint | What it gives |
|---|---|---|
| `Guide.Grid` | [`GET /v1/guide`](https://tvguideapi.com/documentation/guide) | A grid for up to 50 channels, over any window |
| `Guide.Now` | [`GET /v1/now`](https://tvguideapi.com/documentation/now) | Now and next on chosen channels, or in a country |
| `Guide.Next` | [`GET /v1/next`](https://tvguideapi.com/documentation/next) | What comes next on chosen channels, or in a country |
| `Guide.Listing` | [`GET /v1/listings/{id}`](https://tvguideapi.com/documentation/listings-id) | One programme of the guide |
| `Guide.Search` | [`GET /v1/listings/search`](https://tvguideapi.com/documentation/listings-search) | Programmes by the words in them |
| `Guide.Live` | [`GET /v1/live`](https://tvguideapi.com/documentation/live) | Programmes that go out live now |
| `Guide.Premieres` | [`GET /v1/premieres`](https://tvguideapi.com/documentation/premieres) | New shows and first episodes of a season on a day |
| `Guide.Films` | [`GET /v1/films`](https://tvguideapi.com/documentation/films) | Films on TV |
| `Guide.Changes` | [`GET /v1/changes`](https://tvguideapi.com/documentation/changes) | Every programme that moved, came in or went out since a time, up to seven days back |

### Shows

| Call | Endpoint | What it gives |
|---|---|---|
| `Shows.Search` | [`GET /v1/shows/search`](https://tvguideapi.com/documentation/shows-search) | Shows by title |
| `Shows.Get` | [`GET /v1/shows/{id}`](https://tvguideapi.com/documentation/shows-id) | One show |
| `Shows.Episodes` | [`GET /v1/shows/{id}/episodes`](https://tvguideapi.com/documentation/shows-id-episodes) | The episodes of a show |
| `Shows.Cast` | [`GET /v1/shows/{id}/cast`](https://tvguideapi.com/documentation/shows-id-cast) | Who is in a show |
| `Shows.Airings` | [`GET /v1/shows/{id}/airings`](https://tvguideapi.com/documentation/shows-id-airings) | Where and when a show is on next |
| `Shows.History` | [`GET /v1/shows/{id}/history`](https://tvguideapi.com/documentation/shows-id-history) | Past airings of a show, up to 31 days a call. Needs the Archive plan |
| `Shows.Episode` | [`GET /v1/episodes/{id}`](https://tvguideapi.com/documentation/episodes-id) | One episode |
| `Shows.EpisodeAirings` | [`GET /v1/episodes/{id}/airings`](https://tvguideapi.com/documentation/episodes-id-airings) | Where and when an episode is on |
| `Shows.Networks` | [`GET /v1/networks`](https://tvguideapi.com/documentation/networks) | TV networks |
| `Shows.NetworkShows` | [`GET /v1/networks/{id}/shows`](https://tvguideapi.com/documentation/networks-id-shows) | The shows of a network |
| `Shows.Streaming` | [`GET /v1/streaming`](https://tvguideapi.com/documentation/streaming) | What comes to streaming services on a day |

### Sport

| Call | Endpoint | What it gives |
|---|---|---|
| `Sport.Sports` | [`GET /v1/sports`](https://tvguideapi.com/documentation/sports) | Every sport |
| `Sport.Leagues` | [`GET /v1/leagues`](https://tvguideapi.com/documentation/leagues) | Leagues and competitions |
| `Sport.LeagueEvents` | [`GET /v1/leagues/{id}/events`](https://tvguideapi.com/documentation/leagues-id-events) | The events of a league, up to 31 days a call |
| `Sport.Events` | [`GET /v1/events`](https://tvguideapi.com/documentation/events) | Events by sport, league, team, country and day. Include: "broadcasts" brings every showing with them |
| `Sport.Event` | [`GET /v1/events/{id}`](https://tvguideapi.com/documentation/events-id) | One event |
| `Sport.Broadcasts` | [`GET /v1/events/{id}/broadcasts`](https://tvguideapi.com/documentation/events-id-broadcasts) | Every channel that shows an event |
| `Sport.Live` | [`GET /v1/events/live`](https://tvguideapi.com/documentation/events-live) | Events on now |
| `Sport.Upcoming` | [`GET /v1/events/upcoming`](https://tvguideapi.com/documentation/events-upcoming) | Events that begin in the next hours |
| `Sport.Replays` | [`GET /v1/events/{id}/replays`](https://tvguideapi.com/documentation/events-id-replays) | Later showings of an event |
| `Sport.Teams` | [`GET /v1/teams/search`](https://tvguideapi.com/documentation/teams-search) | Teams by name |
| `Sport.TeamEvents` | [`GET /v1/teams/{id}/events`](https://tvguideapi.com/documentation/teams-id-events) | The events of a team, with their showings |
| `Sport.Rights` | [`GET /v1/rights`](https://tvguideapi.com/documentation/rights) | Who may show a competition, by country and season |
| `Sport.VenueTonight` | [`GET /v1/venue/tonight`](https://tvguideapi.com/documentation/venue-tonight) | For bars and other venues: what to show tonight |
| `Sport.VenueWeek` | [`GET /v1/venue/week`](https://tvguideapi.com/documentation/venue-week) | For bars and other venues: the week ahead |

### Account

| Call | Endpoint | What it gives |
|---|---|---|
| `Account.Me` | [`GET /v1/me`](https://tvguideapi.com/documentation/me) | Your key and its plan |
| `Account.Usage` | [`GET /v1/usage`](https://tvguideapi.com/documentation/usage) | Your calls by day, and what is left |
| `Account.Status` | [`GET /v1/status`](https://tvguideapi.com/documentation/status) | The state of the API, and how fresh its data is |
| `Account.Fields` | [`GET /v1/fields`](https://tvguideapi.com/documentation/fields) | How often each field is filled, by country |

## Paging

Long lists come a page at a time. `Rows` gives the page you have. `All` goes through every page, each asked for as it is reached, and `Collect` gives the first so many:

```go
all, err := tvg.Countries.Channels(ctx, "US", &tvguideapi.CountriesChannelsParams{Limit: 500})
if err != nil {
	return err
}
fmt.Println(len(all.Rows())) // this page

first, err := all.Collect(ctx, 100) // the first 100, or 0 for every one
if err != nil {
	return err
}
fmt.Println(len(first))

for channel, err := range all.All(ctx) { // every channel
	if err != nil {
		return err
	}
	fmt.Println(channel.String("name"))
}
```

Each page is one call. Ask for only the fields you need with `Fields`, where a call takes it.

## Times and days

Every time in an answer is UTC, written as `2026-12-24T19:00:00Z`. `time.Parse(time.RFC3339, slot.String("start"))` reads it, and `In` shows it where the viewer is.

- `from`, `to` and `since` are moments. `tvguideapi.Moment` writes a `time.Time` the way they are read, in UTC.
- `Date` is a day. `tvguideapi.Day` writes it from a `time.Time`. With `Tz` the day is cut at midnight in that zone, such as `Europe/London`.

## Errors

Every error can be told apart with `errors.Is`. Those the API sends are also an `*APIError`, with `Status`, `Code`, `RequestID` and everything the API said in `Details`.

| Error | When |
|---|---|
| `ErrAuthentication` | The key is missing, or not one the API knows |
| `ErrUpgradeRequired` | The call or the day needs a bigger plan, which `PlanNeeded` names |
| `ErrNotFound` | No channel, show, programme or event has that id |
| `ErrInvalid` | A parameter is wrong or unknown. The message names it |
| `ErrRateLimited` | Too many calls this minute, or at once, and the retries ran out |
| `ErrQuotaExceeded` | The day's or the month's calls are spent |
| `ErrServer` | Something went wrong on the API's side |
| `ErrNoAnswer` | No answer came back |

```go
now, err := tvg.Countries.Now(ctx, "GB", nil)
var said *tvguideapi.APIError
switch {
case errors.Is(err, tvguideapi.ErrUpgradeRequired) && errors.As(err, &said):
	fmt.Println(said.Message, "Plan needed:", said.PlanNeeded) // a free key reads yesterday
case errors.Is(err, tvguideapi.ErrNotFound):
	fmt.Println("no such country")
case err != nil:
	return err // anything else, a lost connection included
default:
	fmt.Println(len(now.Rows()), "channels")
}
```

The API's own list is on the [errors page](https://tvguideapi.com/documentation/errors).

## Limits and retries

- The minute's limit is waited out, for as long as the API asks. Server errors and lost connections are tried twice more. Everything else is an error at once.
- `tvg.Limits()` holds the limits from the last answer, and `tvg.Account.Usage` gives your calls by day.
- What each plan allows is on the [pricing page](https://tvguideapi.com/pricing).

## Settings

```go
patient := tvguideapi.NewClient("",
	tvguideapi.WithTimeout(30*time.Second), // for one call
	tvguideapi.WithMaxRetries(2),
	tvguideapi.WithMaxRetryDelay(time.Minute), // a longer wait is an error instead
)
fmt.Println(patient)
```

`WithTransport` sends the calls through a transport of your own, such as one that logs or keeps answers.

Any path can also be asked for directly:

```go
status, err := tvg.Get(ctx, "/v1/status", nil)
if err != nil {
	return err
}
fmt.Println(status.Row())
```

## TV guides by country

Every country has its own TV guide page: what is on now, the channels and their owners, sport on TV this week with the channels showing it, and the API calls filled in for that country.

| Europe | Americas | Asia and Pacific | Middle East and Africa |
|---|---|---|---|
| [United Kingdom](https://tvguideapi.com/guide/united-kingdom) | [United States](https://tvguideapi.com/guide/united-states) | [Australia](https://tvguideapi.com/guide/australia) | [South Africa](https://tvguideapi.com/guide/south-africa) |
| [Ireland](https://tvguideapi.com/guide/ireland) | [Canada](https://tvguideapi.com/guide/canada) | [New Zealand](https://tvguideapi.com/guide/new-zealand) | [Nigeria](https://tvguideapi.com/guide/nigeria) |
| [Germany](https://tvguideapi.com/guide/germany) | [Mexico](https://tvguideapi.com/guide/mexico) | [India](https://tvguideapi.com/guide/india) | [Egypt](https://tvguideapi.com/guide/egypt) |
| [France](https://tvguideapi.com/guide/france) | [Brazil](https://tvguideapi.com/guide/brazil) | [Japan](https://tvguideapi.com/guide/japan) | [Saudi Arabia](https://tvguideapi.com/guide/saudi-arabia) |
| [Spain](https://tvguideapi.com/guide/spain) | [Argentina](https://tvguideapi.com/guide/argentina) | [South Korea](https://tvguideapi.com/guide/south-korea) | [United Arab Emirates](https://tvguideapi.com/guide/united-arab-emirates) |
| [Italy](https://tvguideapi.com/guide/italy) | [Chile](https://tvguideapi.com/guide/chile) | [Thailand](https://tvguideapi.com/guide/thailand) | [Qatar](https://tvguideapi.com/guide/qatar) |
| [Netherlands](https://tvguideapi.com/guide/netherlands) | [Colombia](https://tvguideapi.com/guide/colombia) | [Philippines](https://tvguideapi.com/guide/philippines) | [Morocco](https://tvguideapi.com/guide/morocco) |
| [Portugal](https://tvguideapi.com/guide/portugal) | [Peru](https://tvguideapi.com/guide/peru) | [Indonesia](https://tvguideapi.com/guide/indonesia) | [Kenya](https://tvguideapi.com/guide/kenya) |
| [Poland](https://tvguideapi.com/guide/poland) | [Panama](https://tvguideapi.com/guide/panama) | [Malaysia](https://tvguideapi.com/guide/malaysia) | [Israel](https://tvguideapi.com/guide/israel) |
| [Croatia](https://tvguideapi.com/guide/croatia) | [Jamaica](https://tvguideapi.com/guide/jamaica) | [Singapore](https://tvguideapi.com/guide/singapore) | |
| [Sweden](https://tvguideapi.com/guide/sweden) | | [Vietnam](https://tvguideapi.com/guide/vietnam) | |
| [Norway](https://tvguideapi.com/guide/norway) | | [Hong Kong](https://tvguideapi.com/guide/hong-kong) | |
| [Denmark](https://tvguideapi.com/guide/denmark) | | [Taiwan](https://tvguideapi.com/guide/taiwan) | |
| [Belgium](https://tvguideapi.com/guide/belgium) | | | |

Every other country is on the [coverage page](https://tvguideapi.com/coverage).

## Questions

**Is there a free TV guide API?** Yes. A [free key](https://tvguideapi.com/account) reads yesterday's schedules in full, every channel list and the coverage figures, with no card.

**Which countries does it cover?** All of them, with a guide where there is one. The [coverage page](https://tvguideapi.com/coverage) says how full each is.

**Can it write an XMLTV file for Kodi, Plex or Jellyfin?** Not this client. [xmltv-guide](https://github.com/TVGuideAPI-com/xmltv-guide) does that from the same key.

**Which fields does an answer have?** Each call's page in the [documentation](https://tvguideapi.com/documentation) shows a real answer. Read it with `String`, `Int`, `Float` and `Bool`, or into a type of your own with `Decode`.

**Can several goroutines share a client?** Yes. Make one and pass it around.

**Is there a client for another language?** Yes: [Python](https://github.com/TVGuideAPI-com/python-sdk), [JavaScript](https://github.com/TVGuideAPI-com/javascript-sdk), [PHP](https://github.com/TVGuideAPI-com/php-sdk) and [Java](https://github.com/TVGuideAPI-com/java-sdk).

**Can an AI assistant use it?** Yes. The API has its own [MCP server](https://tvguideapi.com/mcp) for Claude, ChatGPT and other assistants.

**Something is wrong or missing.** For the data or your account, use the [support page](https://tvguideapi.com/support). For this client, open an [issue](https://github.com/TVGuideAPI-com/go-sdk/issues).

## Licence

The code is MIT licensed, see [LICENSE](LICENSE). The data is under the [API's terms](https://tvguideapi.com/terms).
