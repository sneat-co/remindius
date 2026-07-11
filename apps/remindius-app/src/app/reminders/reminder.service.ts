import { Injectable, computed, signal } from '@angular/core';
import {
  Reminder,
  ReminderStatus,
  SourceProduct,
  canTransition,
} from './reminder';

export interface CreateReminderInput {
  title: string;
  description?: string;
  assignedTo?: string;
  createdBy?: string;
  dueAt?: string;
  priority?: Reminder['priority'];
  sourceProduct?: SourceProduct;
  observers?: string[];
}

// In-memory reminder store for the first vertical slice. It owns the lifecycle
// state machine (reminder.ts) and demonstrates create → assign → snooze /
// decline / delegate → mark-done end to end.
//
// The dalgo persistence layer now exists in the Go backend
// (`backend/facade4remindius`: Create/MarkDone/Snooze/Wake/Decline/Cancel/
// Delegate/GetReminder, storing at /spaces/{spaceID}/ext/remindius/reminders/…).
// The remaining wiring is to swap the in-memory methods below for calls to that
// backend (via its HTTP api + the @sneat/* data services) — the method surface
// here is intentionally shaped to match. Provided at the reminders route.
@Injectable()
export class ReminderService {
  private readonly _reminders = signal<Reminder[]>(seed());
  private seq = 100;

  /** All reminders, newest first. */
  readonly reminders = computed(() =>
    [...this._reminders()].sort((a, b) => b.id.localeCompare(a.id)),
  );

  create(input: CreateReminderInput): Reminder {
    const now = new Date().toISOString();
    const createdBy = (input.createdBy ?? 'You').trim() || 'You';
    const assignedTo = (input.assignedTo ?? createdBy).trim() || createdBy;
    const reminder: Reminder = {
      id: `r${++this.seq}`,
      title: input.title.trim(),
      description: input.description?.trim() || undefined,
      createdBy,
      assignedTo,
      observers: input.observers ?? [],
      dueAt: input.dueAt || undefined,
      status: 'active',
      priority: input.priority ?? 'normal',
      sourceProduct: input.sourceProduct ?? 'manual',
      privacy: 'private',
      history: [{ at: now, actor: createdBy, from: 'draft', to: 'active' }],
    };
    this._reminders.update((rs) => [...rs, reminder]);
    return reminder;
  }

  markDone(id: string, actor = 'You'): void {
    this.transition(id, 'completed', actor);
  }

  snooze(id: string, actor = 'You'): void {
    this.transition(id, 'snoozed', actor);
  }

  wake(id: string, actor = 'You'): void {
    this.transition(id, 'active', actor);
  }

  decline(id: string, actor = 'You'): void {
    this.transition(id, 'declined', actor, "Can't do it");
  }

  cancel(id: string, actor = 'You'): void {
    this.transition(id, 'cancelled', actor);
  }

  /** Ask someone else — reassign without leaving active/snoozed. */
  delegate(id: string, toPerson: string, actor = 'You'): void {
    const to = toPerson.trim();
    if (!to) return;
    this._reminders.update((rs) =>
      rs.map((r) => {
        if (r.id !== id) return r;
        if (r.status !== 'active' && r.status !== 'snoozed') return r;
        return {
          ...r,
          assignedTo: to,
          history: [
            ...r.history,
            {
              at: new Date().toISOString(),
              actor,
              from: r.status,
              to: r.status,
              note: `Delegated to ${to}`,
            },
          ],
        };
      }),
    );
  }

  /** Apply a lifecycle transition, rejecting illegal ones. */
  private transition(
    id: string,
    to: ReminderStatus,
    actor: string,
    note?: string,
  ): void {
    this._reminders.update((rs) =>
      rs.map((r) => {
        if (r.id !== id) return r;
        if (!canTransition(r.status, to)) return r; // illegal → no-op
        return {
          ...r,
          status: to,
          history: [
            ...r.history,
            { at: new Date().toISOString(), actor, from: r.status, to, note },
          ],
        };
      }),
    );
  }
}

// A couple of illustrative reminders so the page isn't empty on first open.
function seed(): Reminder[] {
  const now = new Date().toISOString();
  return [
    {
      id: 'r001',
      title: 'Put the bins out',
      createdBy: 'You',
      assignedTo: 'Alex',
      observers: [],
      dueAt: 'Friday morning',
      status: 'active',
      priority: 'normal',
      sourceProduct: 'manual',
      privacy: 'private',
      history: [{ at: now, actor: 'You', from: 'draft', to: 'active' }],
    },
    {
      id: 'r002',
      title: 'Gentle nudge: €25 from dinner',
      createdBy: 'You',
      assignedTo: 'Sam',
      observers: [],
      status: 'active',
      priority: 'low',
      sourceProduct: 'debtus',
      privacy: 'private',
      history: [{ at: now, actor: 'You', from: 'draft', to: 'active' }],
    },
  ];
}
