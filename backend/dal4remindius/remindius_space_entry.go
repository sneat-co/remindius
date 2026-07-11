package dal4remindius

import (
	"github.com/dal-go/dalgo/record"
	"github.com/sneat-co/remindius/backend/dbo4remindius"
)

// RemindiusSpaceEntry is the per-space module record.
type RemindiusSpaceEntry = record.DataWithID[string, *dbo4remindius.RemindiusSpaceDbo]
