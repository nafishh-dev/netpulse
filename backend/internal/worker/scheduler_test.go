package worker

import (
	"context"
	"sort"
	"testing"

	"github.com/nafishh-dev/netpulse/backend/internal/domain"
)

type testUserPager struct {
	ids     []int64
	cursors []int64
}

func (p *testUserPager) ListIDsAfter(_ context.Context, afterID int64, limit int) ([]int64, error) {
	p.cursors = append(p.cursors, afterID)
	result := make([]int64, 0, limit)
	for _, id := range p.ids {
		if id > afterID {
			result = append(result, id)
			if len(result) == limit {
				break
			}
		}
	}
	return result, nil
}

type testDueMonitorPager struct {
	monitors []domain.Monitor
	cursors  []int64
}

func (p *testDueMonitorPager) ListDueActive(_ context.Context, userID, afterID int64, limit int) ([]domain.Monitor, error) {
	p.cursors = append(p.cursors, afterID)
	result := make([]domain.Monitor, 0, limit)
	for _, monitor := range p.monitors {
		if monitor.UserID == userID && monitor.ID > afterID {
			result = append(result, monitor)
			if len(result) == limit {
				break
			}
		}
	}
	return result, nil
}

type testBackgroundSubmitter struct {
	ids []int64
}

func (s *testBackgroundSubmitter) SubmitBackground(monitor domain.Monitor) error {
	s.ids = append(s.ids, monitor.ID)
	return nil
}

func TestSchedulerPaginatesUsersAndDueMonitors(t *testing.T) {
	userIDs := make([]int64, userPageSize+1)
	for index := range userIDs {
		userIDs[index] = int64(index + 1)
	}
	users := &testUserPager{ids: userIDs}
	monitors := &testDueMonitorPager{}
	for id := int64(1); id <= monitorPageSize+1; id++ {
		monitors.monitors = append(monitors.monitors, domain.Monitor{ID: id, UserID: userIDs[len(userIDs)-1]})
	}
	sort.Slice(monitors.monitors, func(i, j int) bool {
		return monitors.monitors[i].ID < monitors.monitors[j].ID
	})
	pool := &testBackgroundSubmitter{}
	scheduler := NewScheduler(users, monitors, pool, 0)

	scheduler.scanDue(context.Background())

	if len(users.cursors) != 2 || users.cursors[0] != 0 || users.cursors[1] != userPageSize {
		t.Fatalf("user cursors = %v, want [0 %d]", users.cursors, userPageSize)
	}
	if len(monitors.cursors) != userPageSize+2 ||
		monitors.cursors[userPageSize] != 0 ||
		monitors.cursors[userPageSize+1] != monitorPageSize {
		t.Fatalf("monitor cursors = %v, want final cursor sequence [0 %d]", monitors.cursors, monitorPageSize)
	}
	if len(pool.ids) != monitorPageSize+1 {
		t.Fatalf("dispatched monitors = %d, want %d", len(pool.ids), monitorPageSize+1)
	}
}
