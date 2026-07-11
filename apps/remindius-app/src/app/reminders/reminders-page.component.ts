import { Component, inject, signal } from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { FormsModule } from '@angular/forms';
import { ActivatedRoute } from '@angular/router';
import {
  AlertController,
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
  IonSpinner,
  IonTitle,
  IonToolbar,
} from '@ionic/angular/standalone';
import { Observable } from 'rxjs';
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
    IonSpinner,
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

      @if (loading()) {
        <div class="state"><ion-spinner /></div>
      } @else if (loadError()) {
        <ion-note color="danger" class="state">
          Couldn't load reminders. Please try again.
        </ion-note>
      } @else if (!reminders().length) {
        <div class="state empty">
          <p>No reminders yet.</p>
          <p class="muted">
            Add one above — assign it to someone and it waits here until it's done.
          </p>
        </div>
      } @else {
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
      }
    </ion-content>
  `,
  styles: [
    `.actions { display: flex; flex-wrap: wrap; gap: 4px; margin-top: 6px; }`,
    `.state { display: block; text-align: center; padding: 24px 8px; }`,
    `.empty .muted { color: var(--ion-color-medium); font-size: 0.9rem; }`,
  ],
})
export class RemindersPageComponent {
  private readonly svc = inject(ReminderService);
  private readonly route = inject(ActivatedRoute);
  private readonly alertCtrl = inject(AlertController);

  // spaceID lives on an ancestor route segment (space/:spaceType/:spaceID).
  protected readonly spaceID =
    this.route.pathFromRoot
      .map((r) => r.snapshot.paramMap.get('spaceID'))
      .find((v): v is string => !!v) ?? '';

  protected readonly reminders = signal<IReminder[]>([]);
  protected readonly loading = signal(true);
  protected readonly loadError = signal(false);

  protected title = '';
  protected assignedTo = '';
  protected dueDate = '';
  protected dueText = '';

  constructor() {
    if (!this.spaceID) {
      this.loading.set(false);
      return;
    }
    this.svc
      .watchReminders(this.spaceID)
      .pipe(takeUntilDestroyed())
      .subscribe({
        next: (rs) => {
          this.reminders.set(this.sort(rs));
          this.loading.set(false);
        },
        error: () => {
          this.loadError.set(true);
          this.loading.set(false);
        },
      });
  }

  // Active first, then snoozed, then terminal; within each, by due date, then title.
  private sort(rs: readonly IReminder[]): IReminder[] {
    const rank = (s: string) => (s === 'active' ? 0 : s === 'snoozed' ? 1 : 2);
    return [...rs].sort(
      (a, b) =>
        rank(a.status) - rank(b.status) ||
        (a.due?.date ?? '').localeCompare(b.due?.date ?? '') ||
        a.title.localeCompare(b.title),
    );
  }

  protected add(): void {
    const title = this.title.trim();
    if (!title || !this.spaceID) return;
    const date = this.dueDate.trim();
    const text = this.dueText.trim();
    const due: IDue | undefined =
      date || text ? { date: date || undefined, text: text || undefined } : undefined;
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

  protected async askSomeoneElse(r: IReminder): Promise<void> {
    const alert = await this.alertCtrl.create({
      header: 'Ask someone else',
      message: 'Who should take this on instead?',
      inputs: [{ name: 'who', type: 'text', placeholder: "Person's name" }],
      buttons: [
        { text: 'Cancel', role: 'cancel' },
        {
          text: 'Ask',
          handler: (data: { who?: string }) => {
            const who = (data?.who ?? '').trim();
            if (who) this.run(this.svc.delegate(this.spaceID, r.id, who));
          },
        },
      ],
    });
    await alert.present();
  }

  private run(obs: Observable<unknown>): void {
    obs.subscribe({ error: (e) => console.error('remindius action failed', e) });
  }

  protected dueLabel(due?: IDue): string {
    if (!due) return '';
    if (due.date) return due.time ? `${due.date} ${due.time}` : due.date;
    return due.text ?? '';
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
