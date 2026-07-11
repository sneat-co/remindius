// Reminder display types for the frontend. The authoritative object and its
// lifecycle state machine live in the Go backend
// (github.com/sneat-co/remindius/backend: dbo4remindius/status.go); the frontend
// only needs the status values and their gentle labels for rendering.

export type ReminderStatus =
  | 'draft'
  | 'active'
  | 'snoozed'
  | 'completed'
  | 'cancelled'
  | 'declined'
  | 'expired';

/** Gentle, human status labels for the UI. */
export const STATUS_LABEL: Record<ReminderStatus, string> = {
  draft: 'Draft',
  active: 'Waiting',
  snoozed: 'Snoozed',
  completed: 'Done',
  cancelled: 'Cancelled',
  declined: "Couldn't do it",
  expired: 'Expired',
};
