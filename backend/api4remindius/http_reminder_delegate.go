package api4remindius

import (
	"net/http"

	"github.com/sneat-co/remindius/backend/dto4remindius"
	"github.com/sneat-co/remindius/backend/facade4remindius"
	"github.com/sneat-co/sneat-go-core/apicore"
	"github.com/sneat-co/sneat-go-core/apicore/verify"
)

// httpPostDelegate reassigns a reminder to another responsible person.
func httpPostDelegate(w http.ResponseWriter, r *http.Request) {
	var request dto4remindius.DelegateReminderRequest
	ctx, err := apicore.VerifyAuthenticatedRequestAndDecodeBody(w, r, verify.DefaultJsonWithAuthRequired, &request)
	if err != nil {
		return
	}
	err = facade4remindius.Delegate(ctx, request)
	apicore.ReturnJSON(ctx, w, r, http.StatusNoContent, err, nil)
}
