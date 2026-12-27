// What is on now on every channel of a country, and what comes next. Needs a paid plan.
//
// Run: TVG_KEY=tvg_live_... go run ./examples/on-now GB
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/TVGuideAPI-com/go-sdk"
)

func main() {
	country := "GB"
	if len(os.Args) > 1 {
		country = os.Args[1]
	}
	now, err := tvguideapi.NewClient("").Countries.Now(context.Background(), country, nil)
	if err != nil {
		log.Fatal(err)
	}
	for _, row := range now.Rows() {
		if row.Has("now.title") {
			fmt.Printf("%-28s %-40s then %s\n", row.String("name"), row.String("now.title"), row.String("next.title"))
		}
	}
}
