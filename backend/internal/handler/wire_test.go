package handler

import "testing"

func TestProvideHandlersIncludesModelStatusHandler(t *testing.T) {

	userCustomGroupHandler := &UserCustomGroupHandler{}
	checkinHandler := &CheckinHandler{}
	onsiteSupportHandler := &OnsiteSupportHandler{}
	imageStudioHandler := &ImageStudioHandler{}
	modelStatusHandler := &ModelStatusHandler{}
	lotteryHandler := &LotteryHandler{}
	releaseNotesHandler := &ReleaseNotesHandler{}
	invoiceHandler := &InvoiceHandler{}
	handlers := ProvideHandlers(
		nil, nil, nil, nil, userCustomGroupHandler, nil, nil, nil, nil, nil, nil,
		nil, nil, nil, nil, nil, nil, nil, nil, nil,
		checkinHandler, onsiteSupportHandler, imageStudioHandler, nil, modelStatusHandler, nil, nil,
		lotteryHandler, nil, releaseNotesHandler, invoiceHandler, nil, nil, nil, nil, nil,
	)

	if handlers.ModelStatus != modelStatusHandler {
		t.Fatalf("expected model status handler to be wired into Handlers")
	}
	if handlers.UserCustomGroup != userCustomGroupHandler {
		t.Fatalf("expected user custom group handler to be wired into Handlers")
	}
	if handlers.Checkin != checkinHandler {
		t.Fatalf("expected check-in handler to be wired into Handlers")
	}
	if handlers.OnsiteSupport != onsiteSupportHandler {
		t.Fatalf("expected onsite support handler to be wired into Handlers")
	}
	if handlers.ImageStudio != imageStudioHandler {
		t.Fatalf("expected image studio handler to be wired into Handlers")
	}
	if handlers.Lottery != lotteryHandler {
		t.Fatalf("expected lottery handler to be wired into Handlers")
	}
	if handlers.ReleaseNotes != releaseNotesHandler {
		t.Fatalf("expected release notes handler to be wired into Handlers")
	}
	if handlers.Invoice != invoiceHandler {
		t.Fatalf("expected invoice handler to be wired into Handlers")
	}
}
