// The Remindius core object — a Reminder / Responsibility — and its lifecycle
// state machine. Mirrors the backstage feature spec
// (spec/features/remindius/responsibility-core). This is the front-end model
// for the first vertical slice; persistence graduates to dalgo at
// /spaces/{spaceID}/ext/remindius/... via the (not-yet-built) ext-remindius
// backend. See reminder.service.ts.

export type ReminderStatus =
  | 'draft'
  | 'active'
  | 'snoozed'
  | 'completed'
  | 'cancelled'
  | 'declined'
  | 'expired';

/** Products that can create/own a responsibility (sourceProduct). */
export type SourceProduct =
  | 'manual'
  | 'renewon'
  | 'debtus'
  | 'assetus'
  | 'documentus'
  | 'bookius'
  | 'calendarius'
  | 'contactius'
  | 'school-portal'
  | 'accommops';

export interface ReminderHistoryEntry {
  at: string; // ISO timestamp
  actor: string;
  from: ReminderStatus;
  to: ReminderStatus;
  note?: string;
}

export interface Reminder {
  id: string;
  title: string;
  description?: string;
  createdBy: string;
  /** The responsible person; MAY differ from createdBy. */
  assignedTo: string;
  observers: string[];
  dueAt?: string; // references a Calendarius date/event; loose ISO date for the slice
  status: ReminderStatus;
  priority: 'low' | 'normal' | 'high';
  sourceProduct: SourceProduct;
  sourceEntityRef?: string;
  privacy: 'private' | 'shared';
  history: ReminderHistoryEntry[];
}

/** Terminal states — no transition out of these in MVP. */
export const TERMINAL_STATUSES: readonly ReminderStatus[] = [
  'completed',
  'cancelled',
  'declined',
  'expired',
];

/**
 * Allowed status transitions (see responsibility-core#REQ:transitions).
 * Any (from → to) not listed here is illegal.
 */
export const ALLOWED_TRANSITIONS: Readonly<
  Record<ReminderStatus, readonly ReminderStatus[]>
> = {
  draft: ['active', 'cancelled'],
  active: ['snoozed', 'completed', 'declined', 'cancelled', 'expired'],
  snoozed: ['active', 'completed', 'declined', 'cancelled', 'expired'],
  completed: [],
  cancelled: [],
  declined: [],
  expired: [],
};

export function canTransition(
  from: ReminderStatus,
  to: ReminderStatus,
): boolean {
  return ALLOWED_TRANSITIONS[from].includes(to);
}

export function isTerminal(status: ReminderStatus): boolean {
  return TERMINAL_STATUSES.includes(status);
}

/** Human, gentle status labels for the UI. */
export const STATUS_LABEL: Record<ReminderStatus, string> = {
  draft: 'Draft',
  active: 'Waiting',
  snoozed: 'Snoozed',
  completed: 'Done',
  cancelled: 'Cancelled',
  declined: "Couldn't do it",
  expired: 'Expired',
};
