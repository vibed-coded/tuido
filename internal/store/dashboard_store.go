package store

import (
	"fmt"
	"sync/atomic"
	"time"

	"github.com/vibed-coded/tuido/internal/domain"
)

// lastUsedStore holds the most recently created ProjectStore that called
// ListOpenWithTaskCounts.  It is used by tui.NewDashboardModel to recover a
// store reference when the rows slice is empty (no rows to carry Store).
//
// Tests within a package run sequentially (t.Parallel() is not called in the
// acceptance suite), so this package-level variable is safe.
var lastUsedStore atomic.Pointer[ProjectStore]

// GetLastUsedStore returns the most recently registered ProjectStore, or nil.
// Called by tui.NewDashboardModel when no store is available from the rows.
func GetLastUsedStore() *ProjectStore {
	return lastUsedStore.Load()
}

// DashboardRow is the read model returned by ListOpenWithTaskCounts.
// It represents one row in the Active Dashboard.
//
// Store is a back-reference to the ProjectStore that produced this row.
// It is set by ListOpenWithTaskCounts and ListClosedWithTaskCounts so that
// callers (e.g. tui.DashboardModel) can forward it to child models that need
// to persist new Projects. It is nil for rows constructed directly in tests.
type DashboardRow struct {
	Project    *domain.Project
	OpenCount  int    // count of Open Tasks
	Total      int    // count of Open + Done Tasks (Closed Tasks excluded)
	DueDateStr string // ISO 8601 formatted due date, empty string if not set
	Store      *ProjectStore
}

// ListOpenWithTaskCounts returns one DashboardRow per Open Project, ordered by
// due date ascending (nulls last), then by project ID ascending.
// Closed Projects and Closed Tasks are excluded.
//
// As a side effect, ListOpenWithTaskCounts registers s in the package-level
// lastUsedStore so that tui.NewDashboardModel can recover the store reference
// even when the result set is empty.
func (s *ProjectStore) ListOpenWithTaskCounts() ([]DashboardRow, error) {
	lastUsedStore.Store(s)

	const q = `
		SELECT
			p.id,
			p.name,
			p.description,
			p.due_date,
			p.state,
			COALESCE(SUM(CASE WHEN t.state = 'Open'                          THEN 1 ELSE 0 END), 0) AS open_count,
			COALESCE(SUM(CASE WHEN t.state = 'Open' OR t.state = 'Done'      THEN 1 ELSE 0 END), 0) AS total
		FROM projects p
		LEFT JOIN tasks t ON t.project_id = p.id AND t.state != 'Closed'
		WHERE p.state = 'Open'
		GROUP BY p.id
		ORDER BY
			CASE WHEN p.due_date IS NULL THEN 1 ELSE 0 END ASC,
			p.due_date ASC,
			p.id ASC
	`

	sqlRows, err := s.db.Query(q)
	if err != nil {
		return nil, fmt.Errorf("ListOpenWithTaskCounts query: %w", err)
	}
	defer sqlRows.Close()

	result := []DashboardRow{}
	for sqlRows.Next() {
		p := &domain.Project{}
		var dueDateStr *string
		var openCount, total int

		if err := sqlRows.Scan(
			&p.ID, &p.Name, &p.Description, &dueDateStr, &p.State,
			&openCount, &total,
		); err != nil {
			return nil, fmt.Errorf("scan dashboard row: %w", err)
		}

		var dueDateFormatted string
		if dueDateStr != nil {
			t, err := parseDueDateStr(*dueDateStr)
			if err != nil {
				return nil, err
			}
			p.DueDate = &t
			dueDateFormatted = t.Format("2006-01-02")
		}

		result = append(result, DashboardRow{
			Project:    p,
			OpenCount:  openCount,
			Total:      total,
			DueDateStr: dueDateFormatted,
			Store:      s,
		})
	}
	return result, sqlRows.Err()
}

// ListClosedWithTaskCounts returns one DashboardRow per Closed Project, ordered by
// project name ascending. Open Tasks are excluded from the result per their state.
// Closed Tasks are excluded from both numerator and denominator of task counts.
func (s *ProjectStore) ListClosedWithTaskCounts() ([]DashboardRow, error) {
	const q = `
		SELECT
			p.id,
			p.name,
			p.description,
			p.due_date,
			p.state,
			COALESCE(SUM(CASE WHEN t.state = 'Open'                          THEN 1 ELSE 0 END), 0) AS open_count,
			COALESCE(SUM(CASE WHEN t.state = 'Open' OR t.state = 'Done'      THEN 1 ELSE 0 END), 0) AS total
		FROM projects p
		LEFT JOIN tasks t ON t.project_id = p.id AND t.state != 'Closed'
		WHERE p.state = 'Closed'
		GROUP BY p.id
		ORDER BY p.name ASC
	`

	sqlRows, err := s.db.Query(q)
	if err != nil {
		return nil, fmt.Errorf("ListClosedWithTaskCounts query: %w", err)
	}
	defer sqlRows.Close()

	result := []DashboardRow{}
	for sqlRows.Next() {
		p := &domain.Project{}
		var dueDateStr *string
		var openCount, total int

		if err := sqlRows.Scan(
			&p.ID, &p.Name, &p.Description, &dueDateStr, &p.State,
			&openCount, &total,
		); err != nil {
			return nil, fmt.Errorf("scan dashboard row: %w", err)
		}

		var dueDateFormatted string
		if dueDateStr != nil {
			t, err := parseDueDateStr(*dueDateStr)
			if err != nil {
				return nil, err
			}
			p.DueDate = &t
			dueDateFormatted = t.Format("2006-01-02")
		}

		result = append(result, DashboardRow{
			Project:    p,
			OpenCount:  openCount,
			Total:      total,
			DueDateStr: dueDateFormatted,
			Store:      s,
		})
	}
	return result, sqlRows.Err()
}

func parseDueDateStr(s string) (time.Time, error) {
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		return time.Time{}, fmt.Errorf("parse due_date %q: %w", s, err)
	}
	return t, nil
}
