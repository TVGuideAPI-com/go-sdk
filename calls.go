package tvguideapi

import (
	"context"
	"reflect"
)

// ChannelsService holds the calls of the group Channels. Every channel, and what is on it.
type ChannelsService struct{ service }

// ChannelsListParams are the choices of Channels.List. Leave out what is not needed.
type ChannelsListParams struct {
	Country  string `api:"country"`  // a country by its two letters, such as GB. Some calls take several, separated by commas
	Lang     string `api:"lang"`     // a language, such as en
	Category string `api:"category"` // a category, such as sports
	HasLogo  *bool  `api:"has_logo"` // Bool(true) for only the channels with a logo
	Limit    int    `api:"limit"`    // rows a page
	Cursor   string `api:"cursor"`   // where a page starts, from Meta.String("next_cursor")
	Fields   string `api:"fields"`   // only these fields, separated by commas, such as start,title
}

// List gives every channel, by country, language or category.
//
// GET /v1/channels
func (s *ChannelsService) List(ctx context.Context, params *ChannelsListParams) (*Response, error) {
	return s.c.Get(ctx, "/v1/channels", with(Params{}, params))
}

// ChannelsSearchParams are the choices of Channels.Search. Leave out what is not needed.
type ChannelsSearchParams struct {
	Country string `api:"country"` // a country by its two letters, such as GB. Some calls take several, separated by commas
	Limit   int    `api:"limit"`   // rows a page
}

// Search gives channels by name.
//
// GET /v1/channels/search
func (s *ChannelsService) Search(ctx context.Context, q string, params *ChannelsSearchParams) (*Response, error) {
	return s.c.Get(ctx, "/v1/channels/search", with(Params{"q": q}, params))
}

// ChannelsGetParams are the choices of Channels.Get. Leave out what is not needed.
type ChannelsGetParams struct {
	Fields string `api:"fields"` // only these fields, separated by commas, such as start,title
}

// Get gives one channel.
//
// GET /v1/channels/{id}
func (s *ChannelsService) Get(ctx context.Context, id string, params *ChannelsGetParams) (*Response, error) {
	return s.c.Get(ctx, "/v1/channels/{id}", with(Params{"id": id}, params))
}

// ChannelsScheduleParams are the choices of Channels.Schedule. Leave out what is not needed.
type ChannelsScheduleParams struct {
	Date   string `api:"date"`   // a day, such as 2026-01-31. Day writes a time.Time this way
	Tz     string `api:"tz"`     // a time zone, such as Europe/London. The day is cut at its midnight
	Fields string `api:"fields"` // only these fields, separated by commas, such as start,title
}

// Schedule gives a channel's day, programme by programme. Yesterday's opens with a free key.
//
// GET /v1/channels/{id}/schedule
func (s *ChannelsService) Schedule(ctx context.Context, id string, params *ChannelsScheduleParams) (*Response, error) {
	return s.c.Get(ctx, "/v1/channels/{id}/schedule", with(Params{"id": id}, params))
}

// Now gives now and next on a channel.
//
// GET /v1/channels/{id}/now
func (s *ChannelsService) Now(ctx context.Context, id string) (*Response, error) {
	return s.c.Get(ctx, "/v1/channels/{id}/now", Params{"id": id})
}

// ChannelsNextParams are the choices of Channels.Next. Leave out what is not needed.
type ChannelsNextParams struct {
	Count int `api:"count"` // how many programmes
}

// Next gives the programmes that come next on a channel.
//
// GET /v1/channels/{id}/next
func (s *ChannelsService) Next(ctx context.Context, id string, params *ChannelsNextParams) (*Response, error) {
	return s.c.Get(ctx, "/v1/channels/{id}/next", with(Params{"id": id}, params))
}

// FreeView gives where a channel can be watched free.
//
// GET /v1/channels/{id}/free-view
func (s *ChannelsService) FreeView(ctx context.Context, id string) (*Response, error) {
	return s.c.Get(ctx, "/v1/channels/{id}/free-view", Params{"id": id})
}

// ChannelsHistoryParams are the choices of Channels.History. Leave out what is not needed.
type ChannelsHistoryParams struct {
	Cursor string `api:"cursor"` // where a page starts, from Meta.String("next_cursor")
}

// History gives a channel's past schedules, up to 31 days a call. Needs the Archive plan.
//
// GET /v1/channels/{id}/history
func (s *ChannelsService) History(ctx context.Context, id string, from string, to string, params *ChannelsHistoryParams) (*Response, error) {
	return s.c.Get(ctx, "/v1/channels/{id}/history", with(Params{"id": id, "from": from, "to": to}, params))
}

// CountriesService holds the calls of the group Countries. Countries, and what is on in each.
type CountriesService struct{ service }

// List gives every country, with its number of channels.
//
// GET /v1/countries
func (s *CountriesService) List(ctx context.Context) (*Response, error) {
	return s.c.Get(ctx, "/v1/countries", nil)
}

// Get gives one country, and how full its data is.
//
// GET /v1/countries/{country}
func (s *CountriesService) Get(ctx context.Context, country string) (*Response, error) {
	return s.c.Get(ctx, "/v1/countries/{country}", Params{"country": country})
}

// CountriesChannelsParams are the choices of Countries.Channels. Leave out what is not needed.
type CountriesChannelsParams struct {
	HasGuide *bool  `api:"has_guide"` // Bool(true) for only the channels with a guide
	Limit    int    `api:"limit"`     // rows a page
	Cursor   string `api:"cursor"`    // where a page starts, from Meta.String("next_cursor")
}

// Channels gives every channel of a country.
//
// GET /v1/countries/{country}/channels
func (s *CountriesService) Channels(ctx context.Context, country string, params *CountriesChannelsParams) (*Response, error) {
	return s.c.Get(ctx, "/v1/countries/{country}/channels", with(Params{"country": country}, params))
}

// CountriesNowParams are the choices of Countries.Now. Leave out what is not needed.
type CountriesNowParams struct {
	Category string `api:"category"` // a category, such as sports
}

// Now gives now and next on every channel of a country, in one call.
//
// GET /v1/countries/{country}/now
func (s *CountriesService) Now(ctx context.Context, country string, params *CountriesNowParams) (*Response, error) {
	return s.c.Get(ctx, "/v1/countries/{country}/now", with(Params{"country": country}, params))
}

// CountriesTonightParams are the choices of Countries.Tonight. Leave out what is not needed.
type CountriesTonightParams struct {
	FromHour int `api:"from_hour"` // the hour it begins there, 19 when left out
}

// Tonight gives this evening on every channel of a country.
//
// GET /v1/countries/{country}/tonight
func (s *CountriesService) Tonight(ctx context.Context, country string, params *CountriesTonightParams) (*Response, error) {
	return s.c.Get(ctx, "/v1/countries/{country}/tonight", with(Params{"country": country}, params))
}

// CountriesCoverageParams are the choices of Countries.Coverage. Leave out what is not needed.
type CountriesCoverageParams struct {
	Date string `api:"date"` // a day, such as 2026-01-31. Day writes a time.Time this way
}

// Coverage gives how full a country's data is on a day.
//
// GET /v1/countries/{country}/coverage
func (s *CountriesService) Coverage(ctx context.Context, country string, params *CountriesCoverageParams) (*Response, error) {
	return s.c.Get(ctx, "/v1/countries/{country}/coverage", with(Params{"country": country}, params))
}

// GuideService holds the calls of the group Guide. The guide over many channels at once.
type GuideService struct{ service }

// GuideGridParams are the choices of Guide.Grid. Leave out what is not needed.
type GuideGridParams struct {
	Tz     string `api:"tz"`     // a time zone, such as Europe/London. The day is cut at its midnight
	Fields string `api:"fields"` // only these fields, separated by commas, such as start,title
}

// Grid gives a grid for up to 50 channels, over any window.
//
// GET /v1/guide
func (s *GuideService) Grid(ctx context.Context, channels string, from string, to string, params *GuideGridParams) (*Response, error) {
	return s.c.Get(ctx, "/v1/guide", with(Params{"channels": channels, "from": from, "to": to}, params))
}

// GuideNowParams are the choices of Guide.Now. Leave out what is not needed.
type GuideNowParams struct {
	Channels string `api:"channels"` // channel ids, separated by commas, up to 50
	Country  string `api:"country"`  // a country by its two letters, such as GB. Some calls take several, separated by commas
}

// Now gives now and next on chosen channels, or in a country.
//
// GET /v1/now
func (s *GuideService) Now(ctx context.Context, params *GuideNowParams) (*Response, error) {
	return s.c.Get(ctx, "/v1/now", with(Params{}, params))
}

// GuideNextParams are the choices of Guide.Next. Leave out what is not needed.
type GuideNextParams struct {
	Channels string `api:"channels"` // channel ids, separated by commas, up to 50
	Country  string `api:"country"`  // a country by its two letters, such as GB. Some calls take several, separated by commas
}

// Next gives what comes next on chosen channels, or in a country.
//
// GET /v1/next
func (s *GuideService) Next(ctx context.Context, params *GuideNextParams) (*Response, error) {
	return s.c.Get(ctx, "/v1/next", with(Params{}, params))
}

// Listing gives one programme of the guide.
//
// GET /v1/listings/{id}
func (s *GuideService) Listing(ctx context.Context, id string) (*Response, error) {
	return s.c.Get(ctx, "/v1/listings/{id}", Params{"id": id})
}

// GuideSearchParams are the choices of Guide.Search. Leave out what is not needed.
type GuideSearchParams struct {
	From   string `api:"from"`   // the first moment, such as 2026-01-31T19:00:00Z. Moment writes a time.Time this way
	Limit  int    `api:"limit"`  // rows a page
	Cursor string `api:"cursor"` // where a page starts, from Meta.String("next_cursor")
}

// Search gives programmes by the words in them.
//
// GET /v1/listings/search
func (s *GuideService) Search(ctx context.Context, q string, country string, params *GuideSearchParams) (*Response, error) {
	return s.c.Get(ctx, "/v1/listings/search", with(Params{"q": q, "country": country}, params))
}

// Live gives programmes that go out live now.
//
// GET /v1/live
func (s *GuideService) Live(ctx context.Context, country string) (*Response, error) {
	return s.c.Get(ctx, "/v1/live", Params{"country": country})
}

// GuidePremieresParams are the choices of Guide.Premieres. Leave out what is not needed.
type GuidePremieresParams struct {
	Date string `api:"date"` // a day, such as 2026-01-31. Day writes a time.Time this way
}

// Premieres gives new shows and first episodes of a season on a day.
//
// GET /v1/premieres
func (s *GuideService) Premieres(ctx context.Context, country string, params *GuidePremieresParams) (*Response, error) {
	return s.c.Get(ctx, "/v1/premieres", with(Params{"country": country}, params))
}

// GuideFilmsParams are the choices of Guide.Films. Leave out what is not needed.
type GuideFilmsParams struct {
	From     string `api:"from"`     // the first moment, such as 2026-01-31T19:00:00Z. Moment writes a time.Time this way
	To       string `api:"to"`       // the last moment, written the same way
	Channels string `api:"channels"` // channel ids, separated by commas, up to 50
	Q        string `api:"q"`        // words to look for
	Limit    int    `api:"limit"`    // rows a page
	Cursor   string `api:"cursor"`   // where a page starts, from Meta.String("next_cursor")
}

// Films gives films on TV.
//
// GET /v1/films
func (s *GuideService) Films(ctx context.Context, country string, params *GuideFilmsParams) (*Response, error) {
	return s.c.Get(ctx, "/v1/films", with(Params{"country": country}, params))
}

// GuideChangesParams are the choices of Guide.Changes. Leave out what is not needed.
type GuideChangesParams struct {
	Country  string `api:"country"`  // a country by its two letters, such as GB. Some calls take several, separated by commas
	Channels string `api:"channels"` // channel ids, separated by commas, up to 50
	Limit    int    `api:"limit"`    // rows a page
	Cursor   string `api:"cursor"`   // where a page starts, from Meta.String("next_cursor")
	Fields   string `api:"fields"`   // only these fields, separated by commas, such as start,title
}

// Changes gives every programme that moved, came in or went out since a time, up to seven days back.
//
// GET /v1/changes
func (s *GuideService) Changes(ctx context.Context, since string, params *GuideChangesParams) (*Response, error) {
	return s.c.Get(ctx, "/v1/changes", with(Params{"since": since}, params))
}

// ShowsService holds the calls of the group Shows. Shows, episodes and networks.
type ShowsService struct{ service }

// ShowsSearchParams are the choices of Shows.Search. Leave out what is not needed.
type ShowsSearchParams struct {
	Limit int `api:"limit"` // rows a page
}

// Search gives shows by title.
//
// GET /v1/shows/search
func (s *ShowsService) Search(ctx context.Context, q string, params *ShowsSearchParams) (*Response, error) {
	return s.c.Get(ctx, "/v1/shows/search", with(Params{"q": q}, params))
}

// Get gives one show.
//
// GET /v1/shows/{id}
func (s *ShowsService) Get(ctx context.Context, id string) (*Response, error) {
	return s.c.Get(ctx, "/v1/shows/{id}", Params{"id": id})
}

// ShowsEpisodesParams are the choices of Shows.Episodes. Leave out what is not needed.
type ShowsEpisodesParams struct {
	Season int    `api:"season"` // one season
	Limit  int    `api:"limit"`  // rows a page
	Cursor string `api:"cursor"` // where a page starts, from Meta.String("next_cursor")
}

// Episodes gives the episodes of a show.
//
// GET /v1/shows/{id}/episodes
func (s *ShowsService) Episodes(ctx context.Context, id string, params *ShowsEpisodesParams) (*Response, error) {
	return s.c.Get(ctx, "/v1/shows/{id}/episodes", with(Params{"id": id}, params))
}

// Cast gives who is in a show.
//
// GET /v1/shows/{id}/cast
func (s *ShowsService) Cast(ctx context.Context, id string) (*Response, error) {
	return s.c.Get(ctx, "/v1/shows/{id}/cast", Params{"id": id})
}

// ShowsAiringsParams are the choices of Shows.Airings. Leave out what is not needed.
type ShowsAiringsParams struct {
	Country string `api:"country"` // a country by its two letters, such as GB. Some calls take several, separated by commas
	Days    int    `api:"days"`    // how many days
}

// Airings gives where and when a show is on next.
//
// GET /v1/shows/{id}/airings
func (s *ShowsService) Airings(ctx context.Context, id string, params *ShowsAiringsParams) (*Response, error) {
	return s.c.Get(ctx, "/v1/shows/{id}/airings", with(Params{"id": id}, params))
}

// ShowsHistoryParams are the choices of Shows.History. Leave out what is not needed.
type ShowsHistoryParams struct {
	Cursor string `api:"cursor"` // where a page starts, from Meta.String("next_cursor")
}

// History gives past airings of a show, up to 31 days a call. Needs the Archive plan.
//
// GET /v1/shows/{id}/history
func (s *ShowsService) History(ctx context.Context, id string, from string, to string, params *ShowsHistoryParams) (*Response, error) {
	return s.c.Get(ctx, "/v1/shows/{id}/history", with(Params{"id": id, "from": from, "to": to}, params))
}

// Episode gives one episode.
//
// GET /v1/episodes/{id}
func (s *ShowsService) Episode(ctx context.Context, id string) (*Response, error) {
	return s.c.Get(ctx, "/v1/episodes/{id}", Params{"id": id})
}

// EpisodeAirings gives where and when an episode is on.
//
// GET /v1/episodes/{id}/airings
func (s *ShowsService) EpisodeAirings(ctx context.Context, id string) (*Response, error) {
	return s.c.Get(ctx, "/v1/episodes/{id}/airings", Params{"id": id})
}

// ShowsNetworksParams are the choices of Shows.Networks. Leave out what is not needed.
type ShowsNetworksParams struct {
	Country string `api:"country"` // a country by its two letters, such as GB. Some calls take several, separated by commas
	Limit   int    `api:"limit"`   // rows a page
	Cursor  string `api:"cursor"`  // where a page starts, from Meta.String("next_cursor")
}

// Networks gives tV networks.
//
// GET /v1/networks
func (s *ShowsService) Networks(ctx context.Context, params *ShowsNetworksParams) (*Response, error) {
	return s.c.Get(ctx, "/v1/networks", with(Params{}, params))
}

// ShowsNetworkShowsParams are the choices of Shows.NetworkShows. Leave out what is not needed.
type ShowsNetworkShowsParams struct {
	Status string `api:"status"` // one status, such as live
	Limit  int    `api:"limit"`  // rows a page
	Cursor string `api:"cursor"` // where a page starts, from Meta.String("next_cursor")
}

// NetworkShows gives the shows of a network.
//
// GET /v1/networks/{id}/shows
func (s *ShowsService) NetworkShows(ctx context.Context, id string, params *ShowsNetworkShowsParams) (*Response, error) {
	return s.c.Get(ctx, "/v1/networks/{id}/shows", with(Params{"id": id}, params))
}

// ShowsStreamingParams are the choices of Shows.Streaming. Leave out what is not needed.
type ShowsStreamingParams struct {
	Date    string `api:"date"`    // a day, such as 2026-01-31. Day writes a time.Time this way
	Country string `api:"country"` // a country by its two letters, such as GB. Some calls take several, separated by commas
	Service string `api:"service"` // a streaming service, by its id
	Limit   int    `api:"limit"`   // rows a page
	Cursor  string `api:"cursor"`  // where a page starts, from Meta.String("next_cursor")
}

// Streaming gives what comes to streaming services on a day.
//
// GET /v1/streaming
func (s *ShowsService) Streaming(ctx context.Context, params *ShowsStreamingParams) (*Response, error) {
	return s.c.Get(ctx, "/v1/streaming", with(Params{}, params))
}

// SportService holds the calls of the group Sport. Sport on TV, and the channels that show it.
type SportService struct{ service }

// Sports gives every sport.
//
// GET /v1/sports
func (s *SportService) Sports(ctx context.Context) (*Response, error) {
	return s.c.Get(ctx, "/v1/sports", nil)
}

// SportLeaguesParams are the choices of Sport.Leagues. Leave out what is not needed.
type SportLeaguesParams struct {
	Sport   string `api:"sport"`   // a sport, such as football
	Country string `api:"country"` // a country by its two letters, such as GB. Some calls take several, separated by commas
}

// Leagues gives leagues and competitions.
//
// GET /v1/leagues
func (s *SportService) Leagues(ctx context.Context, params *SportLeaguesParams) (*Response, error) {
	return s.c.Get(ctx, "/v1/leagues", with(Params{}, params))
}

// SportLeagueEventsParams are the choices of Sport.LeagueEvents. Leave out what is not needed.
type SportLeagueEventsParams struct {
	Limit  int    `api:"limit"`  // rows a page
	Cursor string `api:"cursor"` // where a page starts, from Meta.String("next_cursor")
}

// LeagueEvents gives the events of a league, up to 31 days a call.
//
// GET /v1/leagues/{id}/events
func (s *SportService) LeagueEvents(ctx context.Context, id string, from string, to string, params *SportLeagueEventsParams) (*Response, error) {
	return s.c.Get(ctx, "/v1/leagues/{id}/events", with(Params{"id": id, "from": from, "to": to}, params))
}

// SportEventsParams are the choices of Sport.Events. Leave out what is not needed.
type SportEventsParams struct {
	Sport   string `api:"sport"`   // a sport, such as football
	League  string `api:"league"`  // a league, by its id
	Team    string `api:"team"`    // a team, by its id
	Date    string `api:"date"`    // a day, such as 2026-01-31. Day writes a time.Time this way
	From    string `api:"from"`    // the first moment, such as 2026-01-31T19:00:00Z. Moment writes a time.Time this way
	To      string `api:"to"`      // the last moment, written the same way
	Include string `api:"include"` // broadcasts, for every showing of each event
	Country string `api:"country"` // a country by its two letters, such as GB. Some calls take several, separated by commas
	Limit   int    `api:"limit"`   // rows a page
	Cursor  string `api:"cursor"`  // where a page starts, from Meta.String("next_cursor")
}

// Events gives events by sport, league, team, country and day. Include: "broadcasts" brings every showing with them.
//
// GET /v1/events
func (s *SportService) Events(ctx context.Context, params *SportEventsParams) (*Response, error) {
	return s.c.Get(ctx, "/v1/events", with(Params{}, params))
}

// Event gives one event.
//
// GET /v1/events/{id}
func (s *SportService) Event(ctx context.Context, id string) (*Response, error) {
	return s.c.Get(ctx, "/v1/events/{id}", Params{"id": id})
}

// SportBroadcastsParams are the choices of Sport.Broadcasts. Leave out what is not needed.
type SportBroadcastsParams struct {
	Country string `api:"country"` // a country by its two letters, such as GB. Some calls take several, separated by commas
	Status  string `api:"status"`  // one status, such as live
	From    string `api:"from"`    // the first moment, such as 2026-01-31T19:00:00Z. Moment writes a time.Time this way
	To      string `api:"to"`      // the last moment, written the same way
}

// Broadcasts gives every channel that shows an event.
//
// GET /v1/events/{id}/broadcasts
func (s *SportService) Broadcasts(ctx context.Context, id string, params *SportBroadcastsParams) (*Response, error) {
	return s.c.Get(ctx, "/v1/events/{id}/broadcasts", with(Params{"id": id}, params))
}

// SportLiveParams are the choices of Sport.Live. Leave out what is not needed.
type SportLiveParams struct {
	Country string `api:"country"` // a country by its two letters, such as GB. Some calls take several, separated by commas
	Sport   string `api:"sport"`   // a sport, such as football
}

// Live gives events on now.
//
// GET /v1/events/live
func (s *SportService) Live(ctx context.Context, params *SportLiveParams) (*Response, error) {
	return s.c.Get(ctx, "/v1/events/live", with(Params{}, params))
}

// SportUpcomingParams are the choices of Sport.Upcoming. Leave out what is not needed.
type SportUpcomingParams struct {
	Country string `api:"country"` // a country by its two letters, such as GB. Some calls take several, separated by commas
	Hours   int    `api:"hours"`   // how many hours ahead, up to 168
	Limit   int    `api:"limit"`   // rows a page
	Cursor  string `api:"cursor"`  // where a page starts, from Meta.String("next_cursor")
}

// Upcoming gives events that begin in the next hours.
//
// GET /v1/events/upcoming
func (s *SportService) Upcoming(ctx context.Context, params *SportUpcomingParams) (*Response, error) {
	return s.c.Get(ctx, "/v1/events/upcoming", with(Params{}, params))
}

// Replays gives later showings of an event.
//
// GET /v1/events/{id}/replays
func (s *SportService) Replays(ctx context.Context, id string) (*Response, error) {
	return s.c.Get(ctx, "/v1/events/{id}/replays", Params{"id": id})
}

// SportTeamsParams are the choices of Sport.Teams. Leave out what is not needed.
type SportTeamsParams struct {
	Sport   string `api:"sport"`   // a sport, such as football
	Country string `api:"country"` // a country by its two letters, such as GB. Some calls take several, separated by commas
	Limit   int    `api:"limit"`   // rows a page
}

// Teams gives teams by name.
//
// GET /v1/teams/search
func (s *SportService) Teams(ctx context.Context, q string, params *SportTeamsParams) (*Response, error) {
	return s.c.Get(ctx, "/v1/teams/search", with(Params{"q": q}, params))
}

// SportTeamEventsParams are the choices of Sport.TeamEvents. Leave out what is not needed.
type SportTeamEventsParams struct {
	Country string `api:"country"` // a country by its two letters, such as GB. Some calls take several, separated by commas
	Limit   int    `api:"limit"`   // rows a page
	Cursor  string `api:"cursor"`  // where a page starts, from Meta.String("next_cursor")
}

// TeamEvents gives the events of a team, with their showings.
//
// GET /v1/teams/{id}/events
func (s *SportService) TeamEvents(ctx context.Context, id string, params *SportTeamEventsParams) (*Response, error) {
	return s.c.Get(ctx, "/v1/teams/{id}/events", with(Params{"id": id}, params))
}

// SportRightsParams are the choices of Sport.Rights. Leave out what is not needed.
type SportRightsParams struct {
	Country string `api:"country"` // a country by its two letters, such as GB. Some calls take several, separated by commas
	Season  string `api:"season"`  // one season
}

// Rights gives who may show a competition, by country and season.
//
// GET /v1/rights
func (s *SportService) Rights(ctx context.Context, competition string, params *SportRightsParams) (*Response, error) {
	return s.c.Get(ctx, "/v1/rights", with(Params{"competition": competition}, params))
}

// SportVenueTonightParams are the choices of Sport.VenueTonight. Leave out what is not needed.
type SportVenueTonightParams struct {
	Sports   string `api:"sports"`   // sports, separated by commas
	Channels string `api:"channels"` // channel ids, separated by commas, up to 50
}

// VenueTonight gives for bars and other venues: what to show tonight.
//
// GET /v1/venue/tonight
func (s *SportService) VenueTonight(ctx context.Context, country string, params *SportVenueTonightParams) (*Response, error) {
	return s.c.Get(ctx, "/v1/venue/tonight", with(Params{"country": country}, params))
}

// SportVenueWeekParams are the choices of Sport.VenueWeek. Leave out what is not needed.
type SportVenueWeekParams struct {
	Sports   string `api:"sports"`   // sports, separated by commas
	Channels string `api:"channels"` // channel ids, separated by commas, up to 50
}

// VenueWeek gives for bars and other venues: the week ahead.
//
// GET /v1/venue/week
func (s *SportService) VenueWeek(ctx context.Context, country string, params *SportVenueWeekParams) (*Response, error) {
	return s.c.Get(ctx, "/v1/venue/week", with(Params{"country": country}, params))
}

// AccountService holds the calls of the group Account. Your key, and the state of the API.
type AccountService struct{ service }

// Me gives your key and its plan.
//
// GET /v1/me
func (s *AccountService) Me(ctx context.Context) (*Response, error) {
	return s.c.Get(ctx, "/v1/me", nil)
}

// AccountUsageParams are the choices of Account.Usage. Leave out what is not needed.
type AccountUsageParams struct {
	Days int `api:"days"` // how many days
}

// Usage gives your calls by day, and what is left.
//
// GET /v1/usage
func (s *AccountService) Usage(ctx context.Context, params *AccountUsageParams) (*Response, error) {
	return s.c.Get(ctx, "/v1/usage", with(Params{}, params))
}

// Status gives the state of the API, and how fresh its data is.
//
// GET /v1/status
func (s *AccountService) Status(ctx context.Context) (*Response, error) {
	return s.c.Get(ctx, "/v1/status", nil)
}

// AccountFieldsParams are the choices of Account.Fields. Leave out what is not needed.
type AccountFieldsParams struct {
	Country string `api:"country"` // a country by its two letters, such as GB. Some calls take several, separated by commas
}

// Fields gives how often each field is filled, by country.
//
// GET /v1/fields
func (s *AccountService) Fields(ctx context.Context, params *AccountFieldsParams) (*Response, error) {
	return s.c.Get(ctx, "/v1/fields", with(Params{}, params))
}

// with adds the choices that were made to the parameters.
func with[T any](p Params, choices *T) Params {
	if choices == nil {
		return p
	}
	v := reflect.ValueOf(choices).Elem()
	for i := range v.NumField() {
		if f := v.Field(i); !f.IsZero() {
			p[v.Type().Field(i).Tag.Get("api")] = reflect.Indirect(f).Interface()
		}
	}
	return p
}
