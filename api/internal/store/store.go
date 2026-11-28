// Package store is Jobbi's data access layer. Every method that reads user
// data takes a userID and scopes its query by it.
package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	_ "github.com/go-sql-driver/mysql"

	"jobbi/api/internal/db/gen"
	"jobbi/api/internal/profile"
)

// ErrNotFound is returned for missing rows and for rows owned by another user.
var ErrNotFound = errors.New("not found")

type Store struct {
	db *sql.DB
	q  *gen.Queries
}

func Open(dsn string) (*Store, error) {
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, err
	}
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, err
	}
	return &Store{db: db, q: gen.New(db)}, nil
}

func (s *Store) Close() error { return s.db.Close() }

type User struct {
	ID           int64
	Email        string
	PasswordHash string
}

type Job struct {
	Company     string
	Title       string
	Description string
	Analysis    json.RawMessage
}

type Tailoring struct {
	ID             int64
	JobID          int64
	Company        string
	Title          string
	Description    string
	Analysis       json.RawMessage
	ProfileVersion int
	Intensity      string
	Resume         profile.Profile
	Fit            json.RawMessage
	Coverage       json.RawMessage
	Violations     json.RawMessage
	Synonyms       json.RawMessage
	PDF            []byte
	Pages          int
	CreatedAt      time.Time
}

type TailoringSummary struct {
	ID        int64
	Company   string
	Title     string
	Intensity string
	Fit       json.RawMessage
	Coverage  json.RawMessage
	Blocked   bool // has guardrail violations, so no PDF download
	CreatedAt time.Time
}

func notFound(err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	return err
}

func (s *Store) CreateUser(ctx context.Context, email, passwordHash string) (int64, error) {
	return s.q.CreateUser(ctx, gen.CreateUserParams{Email: email, PasswordHash: passwordHash})
}

func (s *Store) UserByEmail(ctx context.Context, email string) (User, error) {
	r, err := s.q.UserByEmail(ctx, email)
	if err != nil {
		return User{}, notFound(err)
	}
	return User{ID: int64(r.ID), Email: r.Email, PasswordHash: r.PasswordHash}, nil
}

func (s *Store) UserByID(ctx context.Context, id int64) (User, error) {
	r, err := s.q.UserByID(ctx, uint64(id))
	if err != nil {
		return User{}, notFound(err)
	}
	return User{ID: int64(r.ID), Email: r.Email, PasswordHash: r.PasswordHash}, nil
}

func (s *Store) CreateSession(ctx context.Context, userID int64, tokenHash string, expires time.Time) error {
	return s.q.CreateSession(ctx, gen.CreateSessionParams{TokenHash: tokenHash, UserID: uint64(userID), ExpiresAt: expires})
}

func (s *Store) SessionUser(ctx context.Context, tokenHash string, now time.Time) (int64, error) {
	id, err := s.q.SessionUser(ctx, gen.SessionUserParams{TokenHash: tokenHash, ExpiresAt: now})
	if err != nil {
		return 0, notFound(err)
	}
	return int64(id), nil
}

// DeleteExpiredSessions removes sessions that expired at or before now.
func (s *Store) DeleteExpiredSessions(ctx context.Context, now time.Time) error {
	return s.q.DeleteExpiredSessions(ctx, now)
}

func (s *Store) DeleteSession(ctx context.Context, tokenHash string) error {
	return s.q.DeleteSession(ctx, tokenHash)
}

// SaveProfile stores p as the user's next profile version.
func (s *Store) SaveProfile(ctx context.Context, userID int64, p profile.Profile) (int, error) {
	data, err := json.Marshal(p)
	if err != nil {
		return 0, err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	q := s.q.WithTx(tx)
	max, err := q.MaxProfileVersion(ctx, uint64(userID))
	if err != nil {
		return 0, err
	}
	v := int(max) + 1
	if err := q.InsertProfile(ctx, gen.InsertProfileParams{UserID: uint64(userID), Version: int32(v), Data: data}); err != nil {
		return 0, err
	}
	return v, tx.Commit()
}

func (s *Store) LatestProfile(ctx context.Context, userID int64) (int, profile.Profile, error) {
	r, err := s.q.LatestProfile(ctx, uint64(userID))
	if err != nil {
		return 0, profile.Profile{}, notFound(err)
	}
	var p profile.Profile
	if err := json.Unmarshal(r.Data, &p); err != nil {
		return 0, profile.Profile{}, err
	}
	return int(r.Version), p, nil
}

func (s *Store) SaveRules(ctx context.Context, userID int64, r profile.HonestyRules) error {
	data, err := json.Marshal(r)
	if err != nil {
		return err
	}
	return s.q.UpsertRules(ctx, gen.UpsertRulesParams{UserID: uint64(userID), Data: data})
}

// Rules returns the user's honesty rules, or zero-value rules when none are saved.
func (s *Store) Rules(ctx context.Context, userID int64) (profile.HonestyRules, error) {
	data, err := s.q.GetRules(ctx, uint64(userID))
	if errors.Is(err, sql.ErrNoRows) {
		return profile.HonestyRules{}, nil
	}
	if err != nil {
		return profile.HonestyRules{}, err
	}
	var r profile.HonestyRules
	return r, json.Unmarshal(data, &r)
}

// SaveTailoring writes the job and its tailoring in one transaction.
func (s *Store) SaveTailoring(ctx context.Context, userID int64, j Job, t Tailoring) (int64, error) {
	resume, err := json.Marshal(t.Resume)
	if err != nil {
		return 0, err
	}
	if len(t.Synonyms) == 0 {
		t.Synonyms = json.RawMessage(`[]`)
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	q := s.q.WithTx(tx)
	jobID, err := q.CreateJob(ctx, gen.CreateJobParams{UserID: uint64(userID), Company: j.Company, Title: j.Title, Description: j.Description, Analysis: j.Analysis})
	if err != nil {
		return 0, err
	}
	id, err := q.CreateTailoring(ctx, gen.CreateTailoringParams{
		UserID: uint64(userID), JobID: uint64(jobID), ProfileVersion: int32(t.ProfileVersion),
		Intensity: gen.TailoringsIntensity(t.Intensity), Resume: resume, Fit: t.Fit, Coverage: t.Coverage,
		Violations: t.Violations, Synonyms: t.Synonyms, Pdf: t.PDF, Pages: int32(t.Pages),
	})
	if err != nil {
		return 0, err
	}
	return id, tx.Commit()
}

func (s *Store) ListTailorings(ctx context.Context, userID int64) ([]TailoringSummary, error) {
	rows, err := s.q.ListTailorings(ctx, uint64(userID))
	if err != nil {
		return nil, err
	}
	out := make([]TailoringSummary, 0, len(rows))
	for _, r := range rows {
		out = append(out, TailoringSummary{ID: int64(r.ID), Company: r.Company, Title: r.Title, Intensity: string(r.Intensity), Fit: r.Fit, Coverage: r.Coverage,
			Blocked: len(r.Violations) > 0 && string(r.Violations) != "[]" && string(r.Violations) != "null", CreatedAt: r.CreatedAt})
	}
	return out, nil
}

func (s *Store) GetTailoring(ctx context.Context, userID, id int64) (Tailoring, error) {
	r, err := s.q.GetTailoring(ctx, gen.GetTailoringParams{UserID: uint64(userID), ID: uint64(id)})
	if err != nil {
		return Tailoring{}, notFound(err)
	}
	var resume profile.Profile
	if err := json.Unmarshal(r.Resume, &resume); err != nil {
		return Tailoring{}, err
	}
	return Tailoring{
		ID: int64(r.ID), JobID: int64(r.JobID), Company: r.Company, Title: r.Title, Description: r.Description,
		Analysis: r.Analysis, ProfileVersion: int(r.ProfileVersion), Intensity: string(r.Intensity), Resume: resume,
		Fit: r.Fit, Coverage: r.Coverage, Violations: r.Violations, Synonyms: r.Synonyms, PDF: r.Pdf, Pages: int(r.Pages), CreatedAt: r.CreatedAt,
	}, nil
}

// ProfileAt returns a specific saved version of the user's profile.
func (s *Store) ProfileAt(ctx context.Context, userID int64, version int) (profile.Profile, error) {
	data, err := s.q.ProfileAt(ctx, gen.ProfileAtParams{UserID: uint64(userID), Version: int32(version)})
	if err != nil {
		return profile.Profile{}, notFound(err)
	}
	var p profile.Profile
	return p, json.Unmarshal(data, &p)
}

// UpdateTailoring replaces an edited tailoring's resume, checks and PDF.
func (s *Store) UpdateTailoring(ctx context.Context, userID, id int64, t Tailoring) error {
	resume, err := json.Marshal(t.Resume)
	if err != nil {
		return err
	}
	n, err := s.q.UpdateTailoring(ctx, gen.UpdateTailoringParams{
		Resume: resume, Coverage: t.Coverage, Violations: t.Violations, Pdf: t.PDF, Pages: int32(t.Pages),
		UserID: uint64(userID), ID: uint64(id),
	})
	if err != nil || n > 0 {
		return err
	}
	// MySQL reports 0 rows when nothing changed; only a missing row is an error.
	_, err = s.GetTailoring(ctx, userID, id)
	return err
}
