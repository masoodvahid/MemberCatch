package store

import (
	"database/sql"
	"errors"
	"time"
)

type Account struct {
	ID        int64     `json:"id"`
	Platform  string    `json:"platform"` // eitaa | bale
	Name      string    `json:"name"`
	Method    string    `json:"method"` // eitaayar | bale_bot
	SecretRef string    `json:"-"`
	CreatedAt time.Time `json:"createdAt"`
}

type Channel struct {
	ID        int64  `json:"id"`
	AccountID int64  `json:"accountId"`
	Platform  string `json:"platform"`
	Account   string `json:"accountName"`
	Title     string `json:"title"`
	ChatID    string `json:"chatId"`
	Signature string `json:"signature"`
	// PublicUsername is the channel's public @username on the platform (used to read Eitaa member counts from eitaa.com).
	PublicUsername string    `json:"publicUsername"`
	LastCount      *int64    `json:"lastCount"`
	CreatedAt      time.Time `json:"createdAt"`
}

type Post struct {
	ID           int64      `json:"id"`
	ChannelID    int64      `json:"channelId"`
	ChannelTitle string     `json:"channelTitle"`
	Platform     string     `json:"platform"`
	Text         string     `json:"text"`
	FilePath     string     `json:"filePath"`
	AddSignature bool       `json:"addSignature"`
	Status       string     `json:"status"`
	ScheduledAt  time.Time  `json:"scheduledAt"`
	SentAt       *time.Time `json:"sentAt"`
	Error        string     `json:"error"`
}

var ErrNotFound = errors.New("not found")

// ---- accounts

func (s *Store) CreateAccount(a *Account) error {
	res, err := s.DB.Exec(`INSERT INTO accounts(platform,name,method,secret_ref) VALUES (?,?,?,?)`,
		a.Platform, a.Name, a.Method, a.SecretRef)
	if err != nil {
		return err
	}
	a.ID, err = res.LastInsertId()
	return err
}

func (s *Store) Accounts() ([]Account, error) {
	rows, err := s.DB.Query(`SELECT id,platform,name,method,secret_ref,created_at FROM accounts ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Account{}
	for rows.Next() {
		var a Account
		if err := rows.Scan(&a.ID, &a.Platform, &a.Name, &a.Method, &a.SecretRef, &a.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

func (s *Store) Account(id int64) (Account, error) {
	var a Account
	err := s.DB.QueryRow(`SELECT id,platform,name,method,secret_ref,created_at FROM accounts WHERE id=?`, id).
		Scan(&a.ID, &a.Platform, &a.Name, &a.Method, &a.SecretRef, &a.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return a, ErrNotFound
	}
	return a, err
}

func (s *Store) DeleteAccount(id int64) error {
	_, err := s.DB.Exec(`DELETE FROM accounts WHERE id=?`, id)
	return err
}

// ---- channels

const channelCols = `c.id,c.account_id,a.platform,a.name,c.title,c.chat_id,c.signature,c.public_username,c.created_at,
	(SELECT s.count FROM member_snapshots s WHERE s.channel_id=c.id ORDER BY s.taken_at DESC LIMIT 1)`

func scanChannel(r interface{ Scan(...any) error }) (Channel, error) {
	var c Channel
	var last sql.NullInt64
	err := r.Scan(&c.ID, &c.AccountID, &c.Platform, &c.Account, &c.Title, &c.ChatID, &c.Signature, &c.PublicUsername, &c.CreatedAt, &last)
	if last.Valid {
		c.LastCount = &last.Int64
	}
	return c, err
}

func (s *Store) CreateChannel(c *Channel) error {
	res, err := s.DB.Exec(`INSERT INTO channels(account_id,title,chat_id,signature,public_username) VALUES (?,?,?,?,?)`,
		c.AccountID, c.Title, c.ChatID, c.Signature, c.PublicUsername)
	if err != nil {
		return err
	}
	c.ID, err = res.LastInsertId()
	return err
}

func (s *Store) UpdateChannel(c Channel) error {
	_, err := s.DB.Exec(`UPDATE channels SET title=?, chat_id=?, signature=?, public_username=? WHERE id=?`, c.Title, c.ChatID, c.Signature, c.PublicUsername, c.ID)
	return err
}

func (s *Store) DeleteChannel(id int64) error {
	_, err := s.DB.Exec(`DELETE FROM channels WHERE id=?`, id)
	return err
}

func (s *Store) Channels() ([]Channel, error) {
	rows, err := s.DB.Query(`SELECT ` + channelCols + ` FROM channels c JOIN accounts a ON a.id=c.account_id ORDER BY c.title, a.platform`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Channel{}
	for rows.Next() {
		c, err := scanChannel(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (s *Store) Channel(id int64) (Channel, error) {
	c, err := scanChannel(s.DB.QueryRow(`SELECT `+channelCols+` FROM channels c JOIN accounts a ON a.id=c.account_id WHERE c.id=?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return c, ErrNotFound
	}
	return c, err
}

// ---- posts

const postCols = `p.id,p.channel_id,c.title,a.platform,p.text,p.file_path,p.add_signature,p.status,p.scheduled_at,p.sent_at,p.error`

func scanPost(r interface{ Scan(...any) error }) (Post, error) {
	var p Post
	var sent sql.NullTime
	err := r.Scan(&p.ID, &p.ChannelID, &p.ChannelTitle, &p.Platform, &p.Text, &p.FilePath, &p.AddSignature, &p.Status, &p.ScheduledAt, &sent, &p.Error)
	if sent.Valid {
		t := sent.Time
		p.SentAt = &t
	}
	return p, err
}

func (s *Store) CreatePost(p *Post) error {
	res, err := s.DB.Exec(`INSERT INTO posts(channel_id,text,file_path,add_signature,status,scheduled_at) VALUES (?,?,?,?,?,?)`,
		p.ChannelID, p.Text, p.FilePath, p.AddSignature, p.Status, p.ScheduledAt.UTC())
	if err != nil {
		return err
	}
	p.ID, err = res.LastInsertId()
	return err
}

// Posts lists posts filtered by status group: "scheduled", "sent", "failed" or "" for all.
func (s *Store) Posts(status string, limit int) ([]Post, error) {
	q := `SELECT ` + postCols + ` FROM posts p JOIN channels c ON c.id=p.channel_id JOIN accounts a ON a.id=c.account_id`
	args := []any{}
	if status != "" {
		q += ` WHERE p.status=?`
		args = append(args, status)
	}
	if status == "scheduled" {
		q += ` ORDER BY p.scheduled_at ASC`
	} else {
		q += ` ORDER BY p.id DESC`
	}
	q += ` LIMIT ?`
	args = append(args, limit)
	rows, err := s.DB.Query(q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Post{}
	for rows.Next() {
		p, err := scanPost(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// ClaimDue atomically moves due scheduled posts to 'sending' and returns them,
// so a post is never sent twice even if two ticks overlap.
func (s *Store) ClaimDue(now time.Time, limit int) ([]Post, error) {
	tx, err := s.DB.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	rows, err := tx.Query(`SELECT `+postCols+` FROM posts p JOIN channels c ON c.id=p.channel_id JOIN accounts a ON a.id=c.account_id
		WHERE p.status='scheduled' AND p.scheduled_at<=? ORDER BY p.scheduled_at LIMIT ?`, now.UTC(), limit)
	if err != nil {
		return nil, err
	}
	out := []Post{}
	for rows.Next() {
		p, err := scanPost(rows)
		if err != nil {
			rows.Close()
			return nil, err
		}
		out = append(out, p)
	}
	rows.Close()
	for _, p := range out {
		if _, err := tx.Exec(`UPDATE posts SET status='sending' WHERE id=?`, p.ID); err != nil {
			return nil, err
		}
	}
	return out, tx.Commit()
}

func (s *Store) MarkSent(id int64, at time.Time) error {
	_, err := s.DB.Exec(`UPDATE posts SET status='sent', sent_at=?, error='' WHERE id=?`, at.UTC(), id)
	return err
}

func (s *Store) MarkFailed(id int64, msg string) error {
	_, err := s.DB.Exec(`UPDATE posts SET status='failed', error=? WHERE id=?`, msg, id)
	return err
}

// RecoverSending resets posts left in 'sending' after a crash back to 'failed'
// (not 'scheduled', to avoid a possible duplicate post; the user can retry).
func (s *Store) RecoverSending() error {
	_, err := s.DB.Exec(`UPDATE posts SET status='failed', error='برنامه هنگام ارسال بسته شد؛ وضعیت نامعلوم است' WHERE status='sending'`)
	return err
}

func (s *Store) RetryPost(id int64, at time.Time) error {
	_, err := s.DB.Exec(`UPDATE posts SET status='scheduled', scheduled_at=?, error='' WHERE id=? AND status='failed'`, at.UTC(), id)
	return err
}

func (s *Store) DeletePost(id int64) error {
	_, err := s.DB.Exec(`DELETE FROM posts WHERE id=? AND status IN ('scheduled','failed')`, id)
	return err
}

type Stats struct {
	SentToday int `json:"sentToday"`
	Scheduled int `json:"scheduled"`
	Failed    int `json:"failed"`
	Channels  int `json:"channels"`
}

func (s *Store) Stats(dayStart time.Time) (Stats, error) {
	var st Stats
	err := s.DB.QueryRow(`SELECT
		(SELECT COUNT(*) FROM posts WHERE status='sent' AND sent_at>=?),
		(SELECT COUNT(*) FROM posts WHERE status='scheduled'),
		(SELECT COUNT(*) FROM posts WHERE status='failed'),
		(SELECT COUNT(*) FROM channels)`, dayStart.UTC()).Scan(&st.SentToday, &st.Scheduled, &st.Failed, &st.Channels)
	return st, err
}
