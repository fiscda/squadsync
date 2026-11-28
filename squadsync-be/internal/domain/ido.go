package domain

import (
	"fmt"
	"time"
)

// BudapestName is the one time zone of the app.
const BudapestName = "Europe/Budapest"

// Budapest is the one time zone of the app, shared by the core and the
// gateways. Times are stored in UTC and shown in Budapest time; there are
// no per-user time zones.
var Budapest = func() *time.Location {
	loc, err := time.LoadLocation(BudapestName)
	if err != nil {
		panic(fmt.Sprintf("load time zone %s: %v", BudapestName, err))
	}
	return loc
}()
