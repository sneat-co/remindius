package api4remindius

import (
	"net/http"

	"github.com/sneat-co/remindius/backend/dto4remindius"
	"github.com/sneat-co/remindius/backend/facade4remindius"
	"github.com/sneat-co/sneat-go-core/apicore"
	"github.com/sneat-co/sneat-go-core/apicore/verify"
	"github.com/sneat-co/sneat-go-core/facade"
)

// transitionFunc is a facade lifecycle action on a single reminder.
type transitionFunc = func(ctx facade.ContextWithUser, request dto4remindius.ReminderRequest) error

// handleTransition decodes a ReminderRequest (spaceID + reminderID) from the
// authenticated JSON body and applies the given lifecycle transition.
func handleTransition(w http.ResponseWriter, r *http.Request, fn transitionFunc) {
	var request dto4remindius.ReminderRequest
	ctx, err := apicore.VerifyAuthenticatedRequestAndDecodeBody(w, r, verify.DefaultJsonWithAuthRequired, &request)
	if err != nil {
		return
	}
	err = fn(ctx, request)
	apicore.ReturnJSON(ctx, w, r, http.StatusNoContent, err, nil)
}

func httpPostMarkDone(w http.ResponseWriter, r *http.Request) {
	handleTransition(w, r, facade4remindius.MarkDone)
}

func httpPostSnooze(w http.ResponseWriter, r *http.Request) {
	handleTransition(w, r, facade4remindius.Snooze)
}

func httpPostWake(w http.ResponseWriter, r *http.Request) {
	handleTransition(w, r, facade4remindius.Wake)
}

func httpPostDecline(w http.ResponseWriter, r *http.Request) {
	handleTransition(w, r, facade4remindius.Decline)
}

func httpPostCancel(w http.ResponseWriter, r *http.Request) {
	handleTransition(w, r, facade4remindius.Cancel)
}
