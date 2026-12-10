package delivery

import (
	"log/slog"
	"net/http"
	"strings"
	"testing"

	"smart-campaign-composer/backend/internal/approval"
	"smart-campaign-composer/backend/internal/testdb"
)

func TestSMSOnlyRoutesEligibleRecipientsAcrossVariants(t *testing.T) {
	db := testdb.Connect(t, testdb.New(t))
	logger := slog.New(slog.DiscardHandler)
	approvals := approval.NewHandler(logger, db)
	mux := http.NewServeMux()
	mux.Handle("POST /api/approvals", approvals)
	NewHandler(logger, db, approvals, NewMockProvider(db)).Register(mux)
	seedDeliveryFixtures(t, db, []fixtureUser{
		{ID: "turkish", City: "Ankara", SMSConsent: true, EmailConsent: true},
		{ID: "french", City: "Ankara", SMSConsent: true, EmailConsent: true},
		{ID: "email-only", City: "Ankara", EmailConsent: true},
	})
	if _, err := db.ExecContext(t.Context(), `UPDATE users SET preferred_language=CASE id WHEN 'french' THEN 'fr' ELSE 'de' END WHERE id IN ('french','email-only')`); err != nil {
		t.Fatal(err)
	}
	id := approve(t, mux, `{"preview_id":"ankara","channels":["sms"],"routing":{"direct_languages":["tr","fr"],"remaining":""},"ab_test":true,"drafts":[{"language":"tr","variant":"A","draft":{"sms":"Merhaba A"}},{"language":"tr","variant":"B","draft":{"sms":"Merhaba B"}},{"language":"fr","variant":"A","draft":{"sms":"Bonjour A"}},{"language":"fr","variant":"B","draft":{"sms":"Bonjour B"}}]}`)
	result := readStatus(t, start(mux, id), http.StatusAccepted)
	var jobsA, jobsB, wrong int
	if err := db.QueryRowContext(t.Context(), `SELECT count(*) FILTER (WHERE variant='A'), count(*) FILTER (WHERE variant='B'),
		count(*) FILTER (WHERE channel <> 'sms' OR recipient_id NOT IN ('turkish','french') OR body <> CASE recipient_id WHEN 'turkish' THEN 'Merhaba ' ELSE 'Bonjour ' END || variant)
		FROM delivery_jobs WHERE delivery_id=$1`, result.DeliveryID).Scan(&jobsA, &jobsB, &wrong); err != nil {
		t.Fatal(err)
	}
	if result.Queued != 2 || jobsA != 1 || jobsB != 1 || wrong != 0 {
		t.Fatalf("want two localized SMS jobs, one per variant; got %d queued, A=%d B=%d wrong=%d", result.Queued, jobsA, jobsB, wrong)
	}
}

func TestApprovalChannelSelectionControlsJobs(t *testing.T) {
	for _, tc := range []struct {
		name, channels, sms, subject, body string
		status, smsJobs, emailJobs         int
	}{
		{"omitted uses both", "", "SMS", "Subject", "Body", 201, 1, 1},
		{"sms only", `"channels":["sms"],`, "SMS", "", "", 201, 1, 0},
		{"email only", `"channels":["email"],`, "", "Subject", "Body", 201, 0, 1},
		{"empty selection", `"channels":[],`, "SMS", "Subject", "Body", 400, 0, 0},
		{"null selection", `"channels":null,`, "SMS", "Subject", "Body", 400, 0, 0},
		{"unknown channel", `"channels":["push"],`, "SMS", "Subject", "Body", 400, 0, 0},
		{"duplicate channel", `"channels":["sms","sms"],`, "SMS", "Subject", "Body", 400, 0, 0},
		{"selected field missing", `"channels":["email"],`, "SMS", "Subject", "", 400, 0, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db := testdb.Connect(t, testdb.New(t))
			logger := slog.New(slog.DiscardHandler)
			approvals := approval.NewHandler(logger, db)
			mux := http.NewServeMux()
			mux.Handle("POST /api/approvals", approvals)
			mux.HandleFunc("POST /api/approvals/check", approvals.Check)
			NewHandler(logger, db, approvals, NewMockProvider(db)).Register(mux)
			seedDeliveryFixtures(t, db, []fixtureUser{{ID: "both", City: "İstanbul", SMSConsent: true, EmailConsent: true, AddedToCartAt: fixtureTime}})
			body := strings.NewReplacer(
				`"preview_id":`, tc.channels+`"preview_id":`,
				"Approved SMS", tc.sms, "Approved subject", tc.subject, "Approved body", tc.body,
			).Replace(approvalBody)
			if tc.status != http.StatusCreated {
				for _, path := range []string{"/api/approvals", "/api/approvals/check"} {
					res := request(mux, http.MethodPost, path, body)
					if res.Code != tc.status {
						t.Errorf("%s: want %d, got %d %s", path, tc.status, res.Code, res.Body)
					}
				}
				return
			}
			res := request(mux, http.MethodPost, "/api/approvals/check", body)
			if res.Code != http.StatusOK {
				t.Fatalf("check: want 200, got %d %s", res.Code, res.Body)
			}
			id := approve(t, mux, body)
			result := readStatus(t, start(mux, id), http.StatusAccepted)
			var sms, email int
			err := db.QueryRowContext(t.Context(), `SELECT count(*) FILTER (WHERE channel='sms'), count(*) FILTER (WHERE channel='email') FROM delivery_jobs WHERE delivery_id=$1`, result.DeliveryID).Scan(&sms, &email)
			if err != nil || sms != tc.smsJobs || email != tc.emailJobs || result.Queued != tc.smsJobs+tc.emailJobs {
				t.Fatalf("want %d SMS, %d email; got %d SMS, %d email, %d queued (%v)", tc.smsJobs, tc.emailJobs, sms, email, result.Queued, err)
			}
		})
	}
}
