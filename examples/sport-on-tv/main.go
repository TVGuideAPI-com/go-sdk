// The matches of the next three days, with the channels that show each one live. Needs a paid plan.
//
// Run: TVG_KEY=tvg_live_... go run ./examples/sport-on-tv football GB
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/TVGuideAPI-com/go-sdk"
)

func main() {
	ctx := context.Background()
	tvg := tvguideapi.NewClient("")
	now := time.Now()
	events, err := tvg.Sport.Events(ctx, &tvguideapi.SportEventsParams{
		Sport: given(1, "football"), Country: given(2, "GB"), Include: "broadcasts", Limit: 50,
		From: tvguideapi.Moment(now), To: tvguideapi.Moment(now.AddDate(0, 0, 3)),
	})
	if err != nil {
		log.Fatal(err)
	}
	matches, err := events.Collect(ctx, 100)
	if err != nil {
		log.Fatal(err)
	}
	for _, match := range matches {
		var live []string
		for _, showing := range match.Rows("broadcasts") {
			if name := showing.String("channel_name"); showing.String("status") == "live" && !slices.Contains(live, name) {
				live = append(live, name)
			}
		}
		if len(live) > 0 {
			fmt.Printf("%s  %s\n    %s\n", match.String("start"), match.String("name"), strings.Join(live, ", "))
		}
	}
}

// given is an argument of the command, or what stands in for it.
func given(n int, other string) string {
	if len(os.Args) > n {
		return os.Args[n]
	}
	return other
}
