package api4remindius

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/dal-go/dalgo/dal"
	"github.com/sneat-co/remindius/backend/dto4remindius"
	"github.com/sneat-co/sneat-core-modules/spaceus/dbo4spaceus"
	"github.com/sneat-co/sneat-core-modules/spaceus/dto4spaceus"
	"github.com/sneat-co/sneat-go-core/apicore"
	"github.com/sneat-co/sneat-go-core/apicore/verify"
	"github.com/sneat-co/sneat-go-core/coretypes"
	"github.com/sneat-co/sneat-go-core/facade"
	"github.com/sneat-co/sneat-go-core/models/dbmodels"
	"github.com/sneat-co/sneat-go-core/sneatcoretesting"
)

const testSpaceID = coretypes.SpaceID("space1")
const testUserID = "user1"

func setupTestContext(t *testing.T) (facade.ContextWithUser, dal.DB) {
	t.Helper()
	ctx, db := sneatcoretesting.SetupMemoryDB(t)
	now := time.Now()
	space := dbo4spaceus.NewSpaceEntry(testSpaceID)
	space.Data.Type = coretypes.SpaceTypeFamily
	space.Data.Title = "Test family space"
	space.Data.Status = dbmodels.StatusActive
	space.Data.CreatedAt = now
	space.Data.CreatedBy = "seed"
	space.Data.IncreaseVersion(now, "seed")
	space.Data.UserIDs = []string{testUserID}
	if err := db.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		return tx.Insert(ctx, space.Record)
	}); err != nil {
		t.Fatalf("failed to seed space: %v", err)
	}
	return facade.NewContextWithUserID(ctx, testUserID), db
}

func TestRegisterHttpRoutes(t *testing.T) {
	registered := make(map[string]bool)
	RegisterHttpRoutes(func(method, path string, handler http.HandlerFunc) {
		registered[method+" "+path] = true
	})

	expectedRoutes := []string{
		"POST /v0/remindius/create_reminder",
		"POST /v0/remindius/mark_done",
		"POST /v0/remindius/snooze",
		"POST /v0/remindius/wake",
		"POST /v0/remindius/decline",
		"POST /v0/remindius/cancel",
		"POST /v0/remindius/delegate",
		"POST /v0/remindius/cron/sweep",
	}

	for _, route := range expectedRoutes {
		if !registered[route] {
			t.Errorf("missing expected route: %s", route)
		}
	}
}

func TestHttpCronSweep(t *testing.T) {
	uCtx, _ := setupTestContext(t)
	req := httptest.NewRequest(http.MethodPost, "/v0/remindius/cron/sweep", nil).WithContext(uCtx)
	w := httptest.NewRecorder()

	httpCronSweep(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d; body: %s", w.Code, w.Body.String())
	}
}

func TestHttpPostCreateReminder(t *testing.T) {
	uCtx, _ := setupTestContext(t)

	origVerify := apicore.VerifyAuthenticatedRequestAndDecodeBody
	t.Cleanup(func() { apicore.VerifyAuthenticatedRequestAndDecodeBody = origVerify })

	// 1. Auth / decode error
	apicore.VerifyAuthenticatedRequestAndDecodeBody = func(
		w http.ResponseWriter, r *http.Request, options verify.RequestOptions, request facade.Request,
	) (facade.ContextWithUser, error) {
		return nil, errors.New("auth failed")
	}

	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPost, "/v0/remindius/create_reminder", bytes.NewBufferString("{}"))
	httpPostCreateReminder(w, r)

	// 2. Success path
	apicore.VerifyAuthenticatedRequestAndDecodeBody = func(
		w http.ResponseWriter, r *http.Request, options verify.RequestOptions, request facade.Request,
	) (facade.ContextWithUser, error) {
		if req, ok := request.(*dto4remindius.CreateReminderRequest); ok {
			req.SpaceID = testSpaceID
			req.Title = "Test reminder"
			req.AssignedTo = testUserID
		}
		return uCtx, nil
	}

	w = httptest.NewRecorder()
	r = httptest.NewRequest(http.MethodPost, "/v0/remindius/create_reminder", bytes.NewBufferString("{}"))
	httpPostCreateReminder(w, r)

	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201 Created, got %d; body: %s", w.Code, w.Body.String())
	}
	var resp dto4remindius.CreateReminderResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if resp.ID == "" {
		t.Errorf("expected non-empty reminder ID")
	}
}

func TestHttpPostDelegate(t *testing.T) {
	uCtx, _ := setupTestContext(t)

	origVerify := apicore.VerifyAuthenticatedRequestAndDecodeBody
	t.Cleanup(func() { apicore.VerifyAuthenticatedRequestAndDecodeBody = origVerify })

	// 1. Auth error
	apicore.VerifyAuthenticatedRequestAndDecodeBody = func(
		w http.ResponseWriter, r *http.Request, options verify.RequestOptions, request facade.Request,
	) (facade.ContextWithUser, error) {
		return nil, errors.New("auth failed")
	}

	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPost, "/v0/remindius/delegate", bytes.NewBufferString("{}"))
	httpPostDelegate(w, r)

	// Create a reminder to delegate
	origCreate := createReminder
	created, err := origCreate(uCtx, dto4remindius.CreateReminderRequest{
		SpaceRequest: dto4spaceus.SpaceRequest{SpaceID: testSpaceID},
		Title:        "Delegatable",
		AssignedTo:   testUserID,
	})
	if err != nil {
		t.Fatalf("failed to create reminder: %v", err)
	}

	// 2. Success path
	apicore.VerifyAuthenticatedRequestAndDecodeBody = func(
		w http.ResponseWriter, r *http.Request, options verify.RequestOptions, request facade.Request,
	) (facade.ContextWithUser, error) {
		if req, ok := request.(*dto4remindius.DelegateReminderRequest); ok {
			req.SpaceID = testSpaceID
			req.ReminderID = created.ID
			req.AssignTo = "user2"
		}
		return uCtx, nil
	}

	w = httptest.NewRecorder()
	r = httptest.NewRequest(http.MethodPost, "/v0/remindius/delegate", bytes.NewBufferString("{}"))
	httpPostDelegate(w, r)

	if w.Code != http.StatusNoContent {
		t.Fatalf("expected 204 No Content, got %d; body: %s", w.Code, w.Body.String())
	}
}

func TestHttpPostTransitions(t *testing.T) {
	uCtx, _ := setupTestContext(t)

	origVerify := apicore.VerifyAuthenticatedRequestAndDecodeBody
	t.Cleanup(func() { apicore.VerifyAuthenticatedRequestAndDecodeBody = origVerify })

	// 1. Auth error
	apicore.VerifyAuthenticatedRequestAndDecodeBody = func(
		w http.ResponseWriter, r *http.Request, options verify.RequestOptions, request facade.Request,
	) (facade.ContextWithUser, error) {
		return nil, errors.New("auth failed")
	}

	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPost, "/v0/remindius/mark_done", bytes.NewBufferString("{}"))
	httpPostMarkDone(w, r)

	// Create reminder for transitions
	newRem := func(title string) string {
		created, err := createReminder(uCtx, dto4remindius.CreateReminderRequest{
			SpaceRequest: dto4spaceus.SpaceRequest{SpaceID: testSpaceID},
			Title:        title,
			AssignedTo:   testUserID,
		})
		if err != nil {
			t.Fatalf("failed to create reminder: %v", err)
		}
		return created.ID
	}

	testTransition := func(name string, handler http.HandlerFunc, remID string) {
		apicore.VerifyAuthenticatedRequestAndDecodeBody = func(
			w http.ResponseWriter, r *http.Request, options verify.RequestOptions, request facade.Request,
		) (facade.ContextWithUser, error) {
			if req, ok := request.(*dto4remindius.ReminderRequest); ok {
				req.SpaceID = testSpaceID
				req.ReminderID = remID
			}
			return uCtx, nil
		}

		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/v0/remindius/"+name, bytes.NewBufferString("{}"))
		handler(rec, req)
		if rec.Code != http.StatusNoContent {
			t.Errorf("%s expected 204, got %d; body: %s", name, rec.Code, rec.Body.String())
		}
	}

	// Snooze and Wake
	rem1 := newRem("SnoozeWake")
	testTransition("snooze", httpPostSnooze, rem1)
	testTransition("wake", httpPostWake, rem1)
	testTransition("mark_done", httpPostMarkDone, rem1)

	// Decline
	rem2 := newRem("Decline")
	testTransition("decline", httpPostDecline, rem2)

	// Cancel
	rem3 := newRem("Cancel")
	testTransition("cancel", httpPostCancel, rem3)
}
