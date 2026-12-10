package workspace

import (
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"smart-campaign-composer/backend/internal/campaignhttp"
)

type campaign struct {
	ID         string          `json:"id"`
	Title      string          `json:"title"`
	Step       string          `json:"step"`
	Version    int             `json:"version"`
	CreatedAt  *time.Time      `json:"created_at"`
	UpdatedAt  time.Time       `json:"updated_at"`
	Draft      json.RawMessage `json:"draft,omitempty"`
	ApprovalID string          `json:"approval_id,omitempty"`
	DeliveryID string          `json:"delivery_id,omitempty"`
	Status     string          `json:"status,omitempty"`
}

// campaignStatus derives the list badge from the approval, the schedule and
// the current job states, so it always matches the delivery screen.
const campaignStatus = `CASE
  WHEN c.approval_id IS NULL THEN 'draft'
  WHEN d.id IS NULL THEN 'approved'
  WHEN d.scheduled_at > clock_timestamp() AND j.started = 0 THEN 'scheduled'
  WHEN j.pending > 0 THEN 'sending'
  WHEN j.problems > 0 THEN 'completed_with_issues'
  ELSE 'completed' END`

const record = `SELECT c.id,c.title,CASE WHEN d.id IS NOT NULL THEN 'delivery' ELSE c.step END,c.version,c.created_at,c.updated_at,c.draft,
 COALESCE(c.approval_id,''),COALESCE(d.id,'') FROM campaigns c LEFT JOIN deliveries d ON d.approval_id=c.approval_id`

type scanner interface{ Scan(...any) error }

func scan(s scanner) (campaign, error) {
	var c campaign
	err := s.Scan(&c.ID, &c.Title, &c.Step, &c.Version, &c.CreatedAt, &c.UpdatedAt, &c.Draft, &c.ApprovalID, &c.DeliveryID)
	return c, err
}

func Register(mux *http.ServeMux, db *sql.DB, claude bool) {
	mux.HandleFunc("GET /api/workspace/config", func(w http.ResponseWriter, r *http.Request) {
		mode := "demo"
		if claude {
			mode = "claude"
		}
		campaignhttp.WriteJSON(w, 200, map[string]string{"mode": mode})
	})
	mux.HandleFunc("GET /api/campaigns", func(w http.ResponseWriter, r *http.Request) {
		rows, err := db.QueryContext(r.Context(), `SELECT c.id,c.title,CASE WHEN d.id IS NOT NULL THEN 'delivery' ELSE c.step END,c.version,c.created_at,c.updated_at,
  COALESCE(c.approval_id,''),COALESCE(d.id,''),`+campaignStatus+`
  FROM campaigns c LEFT JOIN deliveries d ON d.approval_id=c.approval_id
  LEFT JOIN LATERAL (SELECT
    count(*) FILTER (WHERE status IN ('queued','processing')) AS pending,
    count(*) FILTER (WHERE status IN ('failed','uncertain')) AS problems,
    count(*) FILTER (WHERE status <> 'queued' OR attempts > 0) AS started
    FROM delivery_jobs WHERE delivery_id=d.id) j ON true
  WHERE c.deleted_at IS NULL ORDER BY c.updated_at DESC,c.id LIMIT 100`)
		if err != nil {
			unavailable(w)
			return
		}
		defer rows.Close()
		result := make([]campaign, 0)
		for rows.Next() {
			var c campaign
			if err := rows.Scan(&c.ID, &c.Title, &c.Step, &c.Version, &c.CreatedAt, &c.UpdatedAt, &c.ApprovalID, &c.DeliveryID, &c.Status); err != nil {
				unavailable(w)
				return
			}
			result = append(result, c)
		}
		if rows.Err() != nil {
			unavailable(w)
			return
		}
		campaignhttp.WriteJSON(w, 200, map[string][]campaign{"campaigns": result})
	})
	mux.HandleFunc("POST /api/campaigns", func(w http.ResponseWriter, r *http.Request) {
		id := rand.Text()
		c, err := scan(db.QueryRowContext(r.Context(), `INSERT INTO campaigns(id,title) VALUES ($1,'') RETURNING id,title,step,version,created_at,updated_at,draft,'',''`, id))
		if err != nil {
			unavailable(w)
			return
		}
		campaignhttp.WriteJSON(w, 201, c)
	})
	mux.HandleFunc("GET /api/campaigns/{id}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		c, err := scan(db.QueryRowContext(r.Context(), record+` WHERE c.id=$1 AND c.deleted_at IS NULL`, r.PathValue("id")))
		if errors.Is(err, sql.ErrNoRows) {
			campaignhttp.WriteError(w, 404, "Campaign not found.")
			return
		}
		if err != nil {
			unavailable(w)
			return
		}
		campaignhttp.WriteJSON(w, 200, c)
	})
	mux.HandleFunc("PUT /api/campaigns/{id}", func(w http.ResponseWriter, r *http.Request) {
		var input struct {
			Title   string          `json:"title"`
			Step    string          `json:"step"`
			Version int             `json:"version"`
			Draft   json.RawMessage `json:"draft"`
		}
		d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
		d.DisallowUnknownFields()
		if d.Decode(&input) != nil || d.Decode(new(any)) != io.EOF || input.Version < 1 || !validDraft(input.Step, input.Draft) {
			campaignhttp.WriteError(w, 400, "Invalid campaign draft.")
			return
		}
		input.Title = strings.TrimSpace(input.Title)
		if utf8.RuneCountInString(input.Title) > 120 {
			campaignhttp.WriteError(w, 400, "Campaign title is too long.")
			return
		}
		c, err := scan(db.QueryRowContext(r.Context(), `WITH locked AS MATERIALIZED (SELECT id,approval_id FROM campaigns WHERE id=$1 AND version=$5 AND deleted_at IS NULL FOR UPDATE),
   current AS (SELECT l.id FROM locked l WHERE NOT EXISTS (SELECT 1 FROM deliveries d WHERE d.approval_id=l.approval_id))
   UPDATE campaigns c SET title=$2,step=$3,version=c.version+1,draft=$4,
   approval_id=CASE WHEN c.draft=$4::jsonb THEN c.approval_id ELSE NULL END,updated_at=clock_timestamp()
   FROM current WHERE c.id=current.id
   RETURNING c.id,c.title,c.step,c.version,c.created_at,c.updated_at,c.draft,COALESCE(c.approval_id,''),''`, r.PathValue("id"), input.Title, input.Step, input.Draft, input.Version))
		if errors.Is(err, sql.ErrNoRows) {
			campaignhttp.WriteError(w, 409, "Campaign changed or already has a delivery.")
			return
		}
		if err != nil {
			unavailable(w)
			return
		}
		campaignhttp.WriteJSON(w, 200, c)
	})
	mux.HandleFunc("DELETE /api/campaigns/{id}", func(w http.ResponseWriter, r *http.Request) {
		version, err := strconv.Atoi(r.URL.Query().Get("version"))
		if err != nil || version < 1 {
			campaignhttp.WriteError(w, 400, "A campaign version is required.")
			return
		}
		var deleted string
		// Keep historical approvals linked and never allow a removed draft to resume.
		err = db.QueryRowContext(r.Context(), `UPDATE campaigns SET deleted_at=clock_timestamp(),version=version+1,draft='{}',title=''
			WHERE id=$1 AND version=$2 AND deleted_at IS NULL AND approval_id IS NULL AND step<>'delivery'
			RETURNING id`, r.PathValue("id"), version).Scan(&deleted)
		if errors.Is(err, sql.ErrNoRows) {
			campaignhttp.WriteError(w, 409, "Only the current unapproved draft can be deleted.")
			return
		}
		if err != nil {
			unavailable(w)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
}

func validDraft(step string, raw json.RawMessage) bool {
	var draft struct {
		Brief   string `json:"brief"`
		Preview *struct {
			ID string `json:"preview_id"`
		} `json:"preview"`
		Completed map[string]json.RawMessage `json:"completed"`
		Edited    map[string]json.RawMessage `json:"edited"`
	}
	if len(raw) == 0 || raw[0] != '{' || json.Unmarshal(raw, &draft) != nil || len(draft.Brief) > 16<<10 {
		return false
	}
	if step == "brief" {
		return true
	}
	if strings.TrimSpace(draft.Brief) == "" || draft.Preview == nil || draft.Preview.ID == "" {
		return false
	}
	switch step {
	case "audience", "content":
		return true
	case "approval":
		return len(draft.Completed) > 0 && len(draft.Edited) > 0
	}
	return false
}

func unavailable(w http.ResponseWriter) {
	campaignhttp.WriteError(w, 503, "Campaign storage is unavailable.")
}
