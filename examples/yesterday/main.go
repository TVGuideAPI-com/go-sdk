// A channel's whole day, yesterday, in its own local time. Works on the free key.
//
// Run: TVG_KEY=tvg_live_... go run ./examples/yesterday "BBC One" GB Europe/London
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"
	_ "time/tzdata" // the time zones, for a machine without them

	"github.com/TVGuideAPI-com/go-sdk"
)

func main() {
	ctx := context.Background()
	tvg := tvguideapi.NewClient("")
	zone, err := time.LoadLocation(given(3, "Europe/London"))
	if err != nil {
		log.Fatal(err)
	}
	name := given(1, "BBC One")
	found, err := tvg.Channels.Search(ctx, name, &tvguideapi.ChannelsSearchParams{Country: given(2, "GB")})
	if err != nil {
		log.Fatal(err)
	}
	if len(found.Rows()) == 0 {
		fmt.Println("No channel found for", name)
		return
	}
	channel := found.Rows()[0]
	yesterday := tvguideapi.Day(time.Now().In(zone).AddDate(0, 0, -1))
	day, err := tvg.Channels.Schedule(ctx, channel.String("id"), &tvguideapi.ChannelsScheduleParams{Date: yesterday, Tz: zone.String()})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%s, %s\n\n", channel.String("name"), yesterday)
	for _, slot := range day.Rows() {
		start, err := time.Parse(time.RFC3339, slot.String("start"))
		if err != nil {
			continue
		}
		fmt.Printf("%s  %s\n", start.In(zone).Format("15:04"), slot.String("title"))
	}
}

// given is an argument of the command, or what stands in for it.
func given(n int, other string) string {
	if len(os.Args) > n {
		return os.Args[n]
	}
	return other
}
