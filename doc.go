/*
Package tvguideapi is the official Go client for the TV Guide API: TV listings and EPG data
worldwide, what is on now, sport on TV with its channels, shows and episodes, and schedule history since 2010.

Get a free key at https://tvguideapi.com/account, then:

	tvg := tvguideapi.NewClient("tvg_live_...") // or set TVG_KEY
	now, err := tvg.Countries.Now(ctx, "GB", nil)
	if err != nil {
		return err
	}
	for _, row := range now.Rows() {
		fmt.Println(row.String("name"), row.String("now.title"))
	}

The documentation shows the fields of each answer: https://tvguideapi.com/documentation
*/
package tvguideapi
