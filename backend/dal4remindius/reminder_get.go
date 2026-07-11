package dal4remindius

import (
	"context"

	"github.com/dal-go/dalgo/dal"
)

// GetReminderByID reads a reminder record.
func GetReminderByID(ctx context.Context, getter dal.ReadSession, reminder ReminderEntry) error {
	return getter.Get(ctx, reminder.Record)
}

// GetReminderForUpdate reads a reminder record inside a read-write transaction.
func GetReminderForUpdate(ctx context.Context, tx dal.ReadwriteTransaction, reminder ReminderEntry) error {
	return GetReminderByID(ctx, tx, reminder)
}
