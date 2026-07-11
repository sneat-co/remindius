import { Component, inject } from '@angular/core';
import { FormsModule } from '@angular/forms';
import {
  IonBackButton,
  IonBadge,
  IonButton,
  IonButtons,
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
import { STATUS_LABEL } from './reminder';
import { ReminderService } from './reminder.service';

// First Remindius vertical slice: create → assign → snooze / decline / delegate
// → mark-done, over the ReminderService in-memory store and the lifecycle state
// machine (reminder.ts). Deliberately front-end only for now; the same actions
// map onto the eventual shared internal API (CreateReminder/Assign/Complete/
// Snooze/Delegate/…) once dalgo persistence lands. Reached at /reminders.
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
          <ion-back-button defaultHref="/" />
        </ion-buttons>
        <ion-title>Reminders</ion-title>
      </ion-toolbar>
    </ion-header>

    <ion-content class="ion-padding">
      <!-- Create -->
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
            label="Due (when)"
            labelPlacement="stacked"
            placeholder="e.g. Friday morning"
            [(ngModel)]="dueAt"
            name="dueAt"
          />
          <ion-button
            expand="block"
            class="ion-margin-top"
            [disabled]="!title.trim()"
            (click)="add()"
          >
            Add reminder
          </ion-button>
        </ion-card-content>
      </ion-card>

      <!-- List -->
      <ion-list>
        @for (r of svc.reminders(); track r.id) {
          <ion-item>
            <ion-label class="ion-text-wrap">
              <h2>{{ r.title }}</h2>
              <p>
                Assigned to <strong>{{ r.assignedTo }}</strong>
                @if (r.dueAt) { · due {{ r.dueAt }} }
                @if (r.sourceProduct !== 'manual') { · from {{ r.sourceProduct }} }
              </p>

              <!-- Actions by state -->
              @if (r.status === 'active' || r.status === 'snoozed') {
                <div class="actions">
                  <ion-button size="small" (click)="svc.markDone(r.id)">Mark done</ion-button>
                  @if (r.status === 'active') {
                    <ion-button size="small" fill="outline" (click)="svc.snooze(r.id)">Snooze</ion-button>
                  } @else {
                    <ion-button size="small" fill="outline" (click)="svc.wake(r.id)">Wake</ion-button>
                  }
                  <ion-button size="small" fill="outline" color="medium" (click)="svc.decline(r.id)">Can't do it</ion-button>
                  <ion-button size="small" fill="clear" (click)="askSomeoneElse(r.id)">Ask someone else</ion-button>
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
  protected readonly svc = inject(ReminderService);

  protected title = '';
  protected assignedTo = '';
  protected dueAt = '';

  protected add(): void {
    const title = this.title.trim();
    if (!title) return;
    this.svc.create({
      title,
      assignedTo: this.assignedTo.trim() || undefined,
      dueAt: this.dueAt.trim() || undefined,
    });
    this.title = '';
    this.assignedTo = '';
    this.dueAt = '';
  }

  protected askSomeoneElse(id: string): void {
    const who = globalThis.prompt?.('Ask who instead?')?.trim();
    if (who) this.svc.delegate(id, who);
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
