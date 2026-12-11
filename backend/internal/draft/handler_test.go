package draft

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

type receivedEvent struct {
	Type  string `json:"type"`
	Field string `json:"field"`
	Text  string `json:"text"`
	Draft struct {
		SMS          string `json:"sms"`
		EmailSubject string `json:"email_subject"`
		EmailBody    string `json:"email_body"`
	} `json:"draft"`
}

func TestDraftResponse(t *testing.T) {
	release := make(chan struct{})
	handler := NewHandler(func(ctx context.Context, brief, language, _ string, stream Stream) error {
		if brief != "Send a cart reminder" || language != "fr" {
			return errors.New("brief was not forwarded")
		}
		if err := stream.Emit("sms", "Sepetini"); err != nil {
			return err
		}
		select {
		case <-release:
		case <-ctx.Done():
			return ctx.Err()
		}
		return emitParts(stream.Emit, " hatırla", "İndirim", "Sepetin seni bekliyor.")
	})
	response, cancel := openDraft(t, handler)
	defer cancel()
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK || response.Header.Get("Content-Type") != "application/x-ndjson" {
		t.Fatalf("want a streamed response; got %d %s", response.StatusCode, response.Header.Get("Content-Type"))
	}
	decoder := json.NewDecoder(response.Body)
	first := readEvent(t, decoder)
	if first.Type != "delta" || first.Field != "sms" || first.Text != "Sepetini" {
		t.Fatalf("unexpected first event: %+v", first)
	}
	close(release)
	for _, want := range [][2]string{{"sms", " hatırla"}, {"email_subject", "İndirim"}, {"email_body", "Sepetin seni bekliyor."}} {
		event := readEvent(t, decoder)
		if event.Type != "delta" || event.Field != want[0] || event.Text != want[1] {
			t.Fatalf("want delta %v; got %+v", want, event)
		}
	}
	final := readEvent(t, decoder)
	if final.Type != "done" || final.Draft.SMS != "Sepetini hatırla" || final.Draft.EmailSubject != "İndirim" || final.Draft.EmailBody != "Sepetin seni bekliyor." {
		t.Fatalf("unexpected final event: %+v", final)
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		t.Fatalf("expected EOF after done, got %v", err)
	}
}

func TestDraftStreamsRequestedLanguage(t *testing.T) {
	response := postDraft(NewHandler(MockGenerate), `{"brief":"Sepet hatırlatması, %30 indirim","language":"fr"}`)
	if response.Code != http.StatusOK {
		t.Fatalf("expected a French draft stream, got %d: %s", response.Code, response.Body)
	}
	decoder := json.NewDecoder(response.Body)
	if first := readEvent(t, decoder); first.Type != "delta" || !strings.Contains(first.Text, "Votre") {
		t.Fatalf("expected a French delta before completion, got %+v", first)
	}
	for {
		event := readEvent(t, decoder)
		if event.Type != "delta" {
			if event.Type != "done" || !strings.Contains(event.Draft.SMS, "Votre") || event.Draft.EmailSubject == "" || event.Draft.EmailBody == "" {
				t.Fatalf("expected validated French draft, got %+v", event)
			}
			break
		}
	}
}

func TestDemoDraftDoesNotAddDiscountToFreeBrief(t *testing.T) {
	r := postDraft(NewHandler(MockGenerate), `{"brief":"Yarınki etkinlik için kısa bir hatırlatma yaz","language":"tr"}`)
	if strings.Contains(r.Body.String(), "%30") || strings.Contains(strings.ToLower(r.Body.String()), "sepet") {
		t.Fatalf("free brief received an unrelated offer: %s", r.Body)
	}
	assertTerminalEvent(t, r, "done")
}

func TestDemoDraftMatchesExampleTopic(t *testing.T) {
	for _, tc := range []struct{ brief, want string }{
		{"Samsun, Kocaeli veya Eskişehir'de son 90 günde alışveriş yapmış ama son 30 günde alışveriş yapmamış, son 45 günde sepete ürün eklemiş ve son 7 günde sepete dönmemiş müşterileri ücretsiz kargo fırsatıyla geri kazan.", "ücretsiz kargo"},
		{"Samsun, Kocaeli veya Eskişehir'de son 30 günde hem alışveriş yapmış hem sepetine ürün eklemiş müşterilere sadakatleri için teşekkür et ve yeni koleksiyona erken erişim davetini ilet.", "erken erişim"},
		{"Kocaeli'de son 45 günde sepetine ürün ekleyen, son 21 günde alışveriş yapmayan ve son 2 günde sepete dönmeyen müşterilere yeni koleksiyonu kendi dillerinde tanıt.", "koleksiyon"},
		{"Samsun'da son 7 günde alışveriş yapmamış ve son 3 günde sepete ürün eklememiş müşterilere yeni koleksiyonu duyur.", "koleksiyon"},
	} {
		t.Run(tc.want, func(t *testing.T) {
			body, _ := json.Marshal(map[string]string{"brief": tc.brief, "language": "tr"})
			r := postDraft(NewHandler(MockGenerate), string(body))
			stream := r.Body.String()
			assertTerminalEvent(t, r, "done")
			if !strings.Contains(strings.ToLower(stream), tc.want) {
				t.Fatalf("demo draft does not match the brief topic %q: %s", tc.want, stream)
			}
		})
	}
}

func TestDraftStreamsRequestedVariant(t *testing.T) {
	for _, language := range []string{"fr", "tr", "en", "it", "de"} {
		t.Run(language, func(t *testing.T) {
			read := func(variant string) receivedEvent {
				t.Helper()
				response := postDraft(NewHandler(MockGenerate), `{"brief":"Send a cart reminder","language":"`+language+`"`+variant+`}`)
				if response.Code != http.StatusOK {
					t.Fatalf("expected stream: %d %s", response.Code, response.Body)
				}
				decoder := json.NewDecoder(response.Body)
				if first := readEvent(t, decoder); first.Type != "delta" || first.Text == "" {
					t.Fatalf("missing delta: %+v", first)
				}
				for {
					event := readEvent(t, decoder)
					if event.Type == "delta" {
						continue
					}
					if event.Type != "done" {
						t.Fatalf("missing validated draft: %+v", event)
					}
					return event
				}
			}
			a, b := read(`,"variant":"A"`), read(`,"variant":"B"`)
			if a.Draft == b.Draft || a.Draft != read("").Draft {
				t.Fatalf("want different A and B drafts and unchanged default: A=%+v B=%+v", a.Draft, b.Draft)
			}
		})
	}
}

func TestRejectInvalidBrief(t *testing.T) {
	for _, body := range []string{`{"brief":"Valid","language":"tr","variant":"C"}`, `{"brief":"Valid"}`, `{"brief":"Valid","language":""}`, `{"brief":"Valid","language":"xx"}`, `{"brief":"  ","language":"tr"}`, `{"brief":`, `{"brief":"Valid"}{}`, `{"brief":"` + strings.Repeat("a", 17<<10) + `"}`} {
		handler := NewHandler(func(context.Context, string, string, string, Stream) error {
			t.Fatal("generation started for an invalid brief")
			return nil
		})
		if response := postDraft(handler, body); response.Code != http.StatusBadRequest {
			t.Errorf("status = %d, want 400", response.Code)
		}
	}
}

func TestValidateProviderOutput(t *testing.T) {
	for _, tc := range []struct {
		name, sms, subject, body, want string
	}{
		{"missing body", "SMS", "Subject", "", "error"},
		{"blank sms", " ", "Subject", "Body", "error"},
		{"sms too long", strings.Repeat("ş", 161), "Subject", "Body", "error"},
		{"subject too long", "SMS", strings.Repeat("ş", 81), "Body", "error"},
		{"exact limits", strings.Repeat("ş", 160), strings.Repeat("ş", 80), "Body", "done"},
		{"template longer than rendered message", strings.Repeat("ş", 153) + " {{first_name}}", "Sayın {{last_name}}", "Body", "done"},
		{"unsupported placeholder", "Hello {{city}}", "Subject", "Body", "error"},
		{"broken placeholder", "SMS", "Subject", "Body {{last_name}", "error"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			handler := NewHandler(func(_ context.Context, _, _, _ string, stream Stream) error {
				return emitParts(stream.Emit, tc.sms, tc.subject, tc.body)
			})
			response := postDraft(handler, `{"brief":"Create a draft","language":"tr"}`)
			assertTerminalEvent(t, response, tc.want)
		})
	}
}

func TestProviderFailureDoesNotExposeDetails(t *testing.T) {
	for _, started := range []bool{false, true} {
		handler := NewHandler(func(_ context.Context, _, _, _ string, stream Stream) error {
			if started {
				if err := stream.Emit("sms", "Partial"); err != nil {
					return err
				}
			}
			return errors.New("private provider details")
		})
		response := postDraft(handler, `{"brief":"Create a draft","language":"tr"}`)
		if strings.Contains(response.Body.String(), "private provider details") {
			t.Fatalf("provider failure leaked: %s", response.Body)
		}
		if started {
			assertTerminalEvent(t, response, "error")
		} else if response.Code != http.StatusBadGateway {
			t.Fatalf("want 502, got %d: %s", response.Code, response.Body)
		}
	}
}

func TestRejectUnknownProviderField(t *testing.T) {
	handler := NewHandler(func(_ context.Context, _, _, _ string, stream Stream) error {
		if err := stream.Emit("sms", "Partial"); err != nil {
			return err
		}
		return stream.Emit("unknown", "Not part of a draft")
	})
	response := postDraft(handler, `{"brief":"Create a draft","language":"tr"}`)
	assertTerminalEvent(t, response, "error")
	if strings.Contains(response.Body.String(), "Not part of a draft") {
		t.Fatalf("unsupported field leaked: %s", response.Body)
	}
}

func TestCancelStopsProvider(t *testing.T) {
	stopped := make(chan struct{})
	handler := NewHandler(func(ctx context.Context, _, _, _ string, stream Stream) error {
		if err := stream.Emit("sms", "Partial"); err != nil {
			return err
		}
		<-ctx.Done()
		close(stopped)
		return ctx.Err()
	})
	response, cancel := openDraft(t, handler)
	defer cancel()
	defer response.Body.Close()
	if event := readEvent(t, json.NewDecoder(response.Body)); event.Type != "delta" {
		t.Fatalf("unexpected first event: %+v", event)
	}
	cancel()
	select {
	case <-stopped:
	case <-time.After(3 * time.Second):
		t.Fatal("provider did not stop after cancelling the request")
	}
}

func openDraft(t *testing.T, handler http.Handler) (*http.Response, context.CancelFunc) {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	t.Cleanup(cancel)
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, server.URL+"/api/drafts", strings.NewReader(`{"brief":"Send a cart reminder","language":"fr"}`))
	if err != nil {
		t.Fatal(err)
	}
	response, err := server.Client().Do(request)
	if err != nil {
		t.Fatal(err)
	}
	return response, cancel
}

func readEvent(t *testing.T, decoder *json.Decoder) receivedEvent {
	t.Helper()
	var event receivedEvent
	if err := decoder.Decode(&event); err != nil {
		t.Fatal(err)
	}
	return event
}

func assertTerminalEvent(t *testing.T, response *httptest.ResponseRecorder, want string) {
	t.Helper()
	if response.Code != http.StatusOK {
		t.Fatalf("expected HTTP stream, got %d: %s", response.Code, response.Body)
	}
	decoder := json.NewDecoder(response.Body)
	for {
		event := readEvent(t, decoder)
		if event.Type == "delta" {
			continue
		}
		if event.Type != want {
			t.Fatalf("want terminal event %s, got %+v", want, event)
		}
		if err := decoder.Decode(new(any)); err != io.EOF {
			t.Fatalf("expected EOF after %s, got %v", want, err)
		}
		return
	}
}

func emitParts(emit func(string, string) error, sms, subject, body string) error {
	for _, part := range [][2]string{{"sms", sms}, {"email_subject", subject}, {"email_body", body}} {
		if err := emit(part[0], part[1]); err != nil {
			return err
		}
	}
	return nil
}

func postDraft(handler http.Handler, body string) *httptest.ResponseRecorder {
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/api/drafts", strings.NewReader(body)))
	return response
}
