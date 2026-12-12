package store

import (
	"database/sql"
	"errors"
	"time"
)

// Setting returns the stored value or def when the key is missing.
func (s *Store) Setting(key, def string) string {
	var v string
	err := s.DB.QueryRow(`SELECT value FROM settings WHERE key=?`, key).Scan(&v)
	if errors.Is(err, sql.ErrNoRows) || err != nil {
		return def
	}
	return v
}

func (s *Store) SetSetting(key, value string) error {
	_, err := s.DB.Exec(`INSERT INTO settings(key,value) VALUES (?,?) ON CONFLICT(key) DO UPDATE SET value=excluded.value`, key, value)
	return err
}

// ---- member snapshots

type Snapshot struct {
	ChannelID int64
	Count     int64
	TakenAt   time.Time
}

func (s *Store) AddSnapshot(channelID, count int64, source string, at time.Time) error {
	_, err := s.DB.Exec(`INSERT INTO member_snapshots(channel_id,count,source,taken_at) VALUES (?,?,?,?)`, channelID, count, source, at.UTC())
	return err
}

// Snapshots returns snapshots since `from`, oldest first; channelID 0 means all channels.
func (s *Store) Snapshots(channelID int64, from time.Time) ([]Snapshot, error) {
	q := `SELECT channel_id,count,taken_at FROM member_snapshots WHERE taken_at>=?`
	args := []any{from.UTC()}
	if channelID > 0 {
		q += ` AND channel_id=?`
		args = append(args, channelID)
	}
	q += ` ORDER BY taken_at`
	rows, err := s.DB.Query(q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Snapshot{}
	for rows.Next() {
		var sn Snapshot
		if err := rows.Scan(&sn.ChannelID, &sn.Count, &sn.TakenAt); err != nil {
			return nil, err
		}
		out = append(out, sn)
	}
	return out, rows.Err()
}
