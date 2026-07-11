package api4remindius

import (
	"net/http"

	"github.com/sneat-co/remindius/backend/dto4remindius"
	"github.com/sneat-co/remindius/backend/facade4remindius"
	"github.com/sneat-co/sneat-go-core/apicore"
	"github.com/sneat-co/sneat-go-core/apicore/verify"
)

var createReminder = facade4remindius.CreateReminder

// httpPostCreateReminder creates a new reminder/responsibility.
func httpPostCreateReminder(w http.ResponseWriter, r *http.Request) {
	var request dto4remindius.CreateReminderRequest
	ctx, err := apicore.VerifyAuthenticatedRequestAndDecodeBody(w, r, verify.DefaultJsonWithAuthRequired, &request)
	if err != nil {
		return
	}
	response, err := createReminder(ctx, request)
	apicore.ReturnJSON(ctx, w, r, http.StatusCreated, err, &response)
}
