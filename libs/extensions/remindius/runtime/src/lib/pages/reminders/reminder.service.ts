import { Injectable, inject } from '@angular/core';
import {
  Firestore,
  CollectionReference,
  DocumentData,
  Query,
  collection,
  onSnapshot,
} from 'firebase/firestore';
import { SneatApiService } from '@sneat/api';
import { Observable } from 'rxjs';
import { ReminderStatus } from './reminder';

// When a reminder is due — references Calendarius (date/time in its ISO format,
// or a happening). Text is an optional human label for a loose due.
export interface IDue {
  date?: string; // YYYY-MM-DD
  time?: string; // HH:MM
  happeningID?: string;
  text?: string;
}

// A reminder as read from Firestore (the Go ReminderDbo shape) plus its doc ID.
export interface IReminder {
  id: string;
  title: string;
  description?: string;
  status: ReminderStatus;
  priority?: string;
  assignedTo: string;
  due?: IDue;
  sourceProduct?: string;
  createdBy?: string;
  observers?: string[];
}

export interface CreateReminderInput {
  title: string;
  description?: string;
  assignedTo?: string;
  due?: IDue;
  priority?: string;
  sourceProduct?: string;
}

// The modular `firebase/firestore` SDK has no `collectionData` observable wrapper
// (those were rxfire helpers the old Angular Firebase integration re-exported), so this
// reimplements the same idField-merging behavior directly on top of `onSnapshot` —
// mirroring the pattern @sneat/api's own SneatFirestoreService uses.
function watchCollectionData<T>(
  ref: Query<DocumentData> | CollectionReference<DocumentData>,
  idField: string,
): Observable<T[]> {
  return new Observable<T[]>((subscriber) => {
    return onSnapshot(
      ref,
      (snapshot) => {
        subscriber.next(
          snapshot.docs.map(
            (d) => ({ ...(d.data() as object), [idField]: d.id }) as T,
          ),
        );
      },
      (err) => subscriber.error(err),
    );
  });
}

// Backend-connected reminder service. Mutations go through the Go facade API
// (POST /v0/remindius/*, which validates + enforces space membership and owns
// the lifecycle state machine); reads are a live Firestore subscription to the
// per-space reminders collection the backend writes. Provided at the
// space-scoped reminders route (needs a spaceID).
@Injectable()
export class ReminderService {
  private readonly api = inject(SneatApiService);
  private readonly afs = inject(Firestore);

  /** Live list of the space's reminders (newest-first ordering done in the page). */
  watchReminders(spaceID: string): Observable<IReminder[]> {
    const col = collection(this.afs, 'spaces', spaceID, 'ext', 'remindius', 'reminders');
    return watchCollectionData<IReminder>(col, 'id');
  }

  create(spaceID: string, input: CreateReminderInput): Observable<{ id: string }> {
    return this.api.post<{ id: string }>('remindius/create_reminder', {
      spaceID,
      ...input,
    });
  }

  markDone(spaceID: string, reminderID: string): Observable<void> {
    return this.api.post<void>('remindius/mark_done', { spaceID, reminderID });
  }

  snooze(spaceID: string, reminderID: string): Observable<void> {
    return this.api.post<void>('remindius/snooze', { spaceID, reminderID });
  }

  wake(spaceID: string, reminderID: string): Observable<void> {
    return this.api.post<void>('remindius/wake', { spaceID, reminderID });
  }

  decline(spaceID: string, reminderID: string): Observable<void> {
    return this.api.post<void>('remindius/decline', { spaceID, reminderID });
  }

  cancel(spaceID: string, reminderID: string): Observable<void> {
    return this.api.post<void>('remindius/cancel', { spaceID, reminderID });
  }

  delegate(spaceID: string, reminderID: string, assignTo: string): Observable<void> {
    return this.api.post<void>('remindius/delegate', {
      spaceID,
      reminderID,
      assignTo,
    });
  }
}
