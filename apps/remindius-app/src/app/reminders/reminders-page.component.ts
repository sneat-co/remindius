import { Component, inject } from '@angular/core';
import { toSignal } from '@angular/core/rxjs-interop';
import { FormsModule } from '@angular/forms';
import { ActivatedRoute } from '@angular/router';
import {
  IonBadge,
  IonButton,
  IonButtons,
  IonBackButton,
  IonCard,
  IonCardContent,
  IonCardHeader,
  IonCardTitle,
  IonContent,
  IonHeader,
  IonInput,
  IonItem,
  IonLabel,
  IonList,
  IonNote,
  IonTitle,
  IonToolbar,
} from '@ionic/angular/standalone';
import { Observable, of } from 'rxjs';
import { STATUS_LABEL } from './reminder';
import { IDue, IReminder, ReminderService } from './reminder.service';

// Space-scoped reminders page. Reads a live list from Firestore (the per-space
// reminders the backend writes) and routes every mutation through the Go facade
// API via ReminderService: create → assign → snooze / decline / delegate →
// mark-done. Mounted under /space/:spaceType/:spaceID/reminders.
@Component({
  selector: 'remindius-reminders-page',
  providers: [ReminderService],
  imports: [
    FormsModule,
    IonHeader,
    IonToolbar,
    IonTitle,
    IonButtons,
    IonBackButton,
    IonContent,
    IonList,
    IonItem,
    IonLabel,
    IonInput,
    IonButton,
    IonBadge,
    IonCard,
    IonCardHeader,
    IonCardTitle,
    IonCardContent,
    IonNote,
  ],
  template: `
    <ion-header>
      <ion-toolbar>
        <ion-buttons slot="start">
          <ion-back-button defaultHref="./.." />
        </ion-buttons>
        <ion-title>Reminders</ion-title>
      </ion-toolbar>
    </ion-header>

    <ion-content class="ion-padding">
      <ion-card>
        <ion-card-header>
          <ion-card-title>New reminder</ion-card-title>
        </ion-card-header>
        <ion-card-content>
          <ion-input
            label="What needs doing?"
            labelPlacement="stacked"
            placeholder="e.g. Put the bins out"
            [(ngModel)]="title"
            name="title"
          />
          <ion-input
            label="Assign to"
            labelPlacement="stacked"
            placeholder="Me, or a person's name"
            [(ngModel)]="assignedTo"
            name="assignedTo"
          />
          <ion-input
            type="date"
            label="Due date"
            labelPlacement="stacked"
            [(ngModel)]="dueDate"
            name="dueDate"
          />
          <ion-input
            label="Or a note about when"
            labelPlacement="stacked"
            placeholder="e.g. Friday morning"
            [(ngModel)]="dueText"
            name="dueText"
          />
          <ion-button
            expand="block"
            class="ion-margin-top"
            [disabled]="!title.trim() || !spaceID"
            (click)="add()"
          >
            Add reminder
          </ion-button>
        </ion-card-content>
      </ion-card>

      <ion-list>
        @for (r of reminders(); track r.id) {
          <ion-item>
            <ion-label class="ion-text-wrap">
              <h2>{{ r.title }}</h2>
              <p>
                Assigned to <strong>{{ r.assignedTo }}</strong>
                @if (dueLabel(r.due)) { · due {{ dueLabel(r.due) }} }
                @if (r.sourceProduct && r.sourceProduct !== 'manual') { · from {{ r.sourceProduct }} }
              </p>

              @if (r.status === 'active' || r.status === 'snoozed') {
                <div class="actions">
                  <ion-button size="small" (click)="markDone(r)">Mark done</ion-button>
                  @if (r.status === 'active') {
                    <ion-button size="small" fill="outline" (click)="snooze(r)">Snooze</ion-button>
                  } @else {
                    <ion-button size="small" fill="outline" (click)="wake(r)">Wake</ion-button>
                  }
                  <ion-button size="small" fill="outline" color="medium" (click)="decline(r)">Can't do it</ion-button>
                  <ion-button size="small" fill="clear" (click)="askSomeoneElse(r)">Ask someone else</ion-button>
                </div>
              } @else {
                <ion-note>{{ label(r.status) }}</ion-note>
              }
            </ion-label>
            <ion-badge slot="end" [color]="badgeColor(r.status)">
              {{ label(r.status) }}
            </ion-badge>
          </ion-item>
        }
      </ion-list>
    </ion-content>
  `,
  styles: [
    `.actions { display: flex; flex-wrap: wrap; gap: 4px; margin-top: 6px; }`,
  ],
})
export class RemindersPageComponent {
  private readonly svc = inject(ReminderService);
  private readonly route = inject(ActivatedRoute);

  // spaceID lives on an ancestor route segment (space/:spaceType/:spaceID).
  protected readonly spaceID =
    this.route.pathFromRoot
      .map((r) => r.snapshot.paramMap.get('spaceID'))
      .find((v): v is string => !!v) ?? '';

  protected readonly reminders = toSignal(
    this.spaceID ? this.svc.watchReminders(this.spaceID) : of<IReminder[]>([]),
    { initialValue: [] as IReminder[] },
  );

  protected title = '';
  protected assignedTo = '';
  protected dueDate = '';
  protected dueText = '';

  protected add(): void {
    const title = this.title.trim();
    if (!title || !this.spaceID) return;
    const date = this.dueDate.trim();
    const text = this.dueText.trim();
    const due: IDue | undefined = date || text ? { date: date || undefined, text: text || undefined } : undefined;
    this.run(
      this.svc.create(this.spaceID, {
        title,
        assignedTo: this.assignedTo.trim() || undefined,
        due,
      }),
    );
    this.title = '';
    this.assignedTo = '';
    this.dueDate = '';
    this.dueText = '';
  }

  protected dueLabel(due?: IDue): string {
    if (!due) return '';
    if (due.date) return due.time ? `${due.date} ${due.time}` : due.date;
    return due.text ?? '';
  }

  protected markDone(r: IReminder): void {
    this.run(this.svc.markDone(this.spaceID, r.id));
  }
  protected snooze(r: IReminder): void {
    this.run(this.svc.snooze(this.spaceID, r.id));
  }
  protected wake(r: IReminder): void {
    this.run(this.svc.wake(this.spaceID, r.id));
  }
  protected decline(r: IReminder): void {
    this.run(this.svc.decline(this.spaceID, r.id));
  }
  protected askSomeoneElse(r: IReminder): void {
    const who = globalThis.prompt?.('Ask who instead?')?.trim();
    if (who) this.run(this.svc.delegate(this.spaceID, r.id, who));
  }

  private run(obs: Observable<unknown>): void {
    obs.subscribe({ error: (e) => console.error('remindius action failed', e) });
  }

  protected label(status: keyof typeof STATUS_LABEL): string {
    return STATUS_LABEL[status];
  }

  protected badgeColor(status: string): string {
    switch (status) {
      case 'completed':
        return 'success';
      case 'snoozed':
        return 'warning';
      case 'declined':
      case 'expired':
      case 'cancelled':
        return 'medium';
      default:
        return 'primary';
    }
  }
}
