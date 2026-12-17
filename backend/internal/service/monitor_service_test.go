package service

import (
	"context"
	"errors"
	"testing"

	"github.com/nafishh-dev/netpulse/backend/internal/domain"
)

type memoryMonitorRepo struct {
	monitors map[int64]domain.Monitor
	created  *domain.Monitor
	updated  *domain.Monitor
	lastUser int64
}

func (r *memoryMonitorRepo) Create(_ context.Context, monitor *domain.Monitor) error {
	monitor.ID = 1
	r.created = monitor
	r.monitors[monitor.ID] = *monitor
	return nil
}

func (r *memoryMonitorRepo) ListByUser(_ context.Context, userID int64) ([]domain.Monitor, error) {
	r.lastUser = userID
	result := make([]domain.Monitor, 0)
	for _, monitor := range r.monitors {
		if monitor.UserID == userID {
			result = append(result, monitor)
		}
	}
	return result, nil
}

func (r *memoryMonitorRepo) GetByID(_ context.Context, id, userID int64) (domain.Monitor, error) {
	r.lastUser = userID
	monitor, ok := r.monitors[id]
	if !ok || monitor.UserID != userID {
		return domain.Monitor{}, domain.ErrNotFound
	}
	return monitor, nil
}

func (r *memoryMonitorRepo) Update(_ context.Context, monitor *domain.Monitor) error {
	r.updated = monitor
	r.monitors[monitor.ID] = *monitor
	return nil
}

func (r *memoryMonitorRepo) Delete(_ context.Context, id, userID int64) error {
	r.lastUser = userID
	monitor, ok := r.monitors[id]
	if !ok || monitor.UserID != userID {
		return domain.ErrNotFound
	}
	delete(r.monitors, id)
	return nil
}

type recordingURLValidator struct {
	called string
	err    error
}

func (v *recordingURLValidator) Validate(_ context.Context, raw string) error {
	v.called = raw
	return v.err
}

func TestMonitorServiceValidatesCreateAndUpdateURLs(t *testing.T) {
	repo := &memoryMonitorRepo{monitors: make(map[int64]domain.Monitor)}
	validator := &recordingURLValidator{}
	service := NewMonitorService(repo, validator)

	created, err := service.Create(context.Background(), 42, MonitorInput{
		Name: "API", URL: "https://api.example", IntervalSeconds: 30,
	})
	if err != nil {
		t.Fatal(err)
	}
	if validator.called != created.URL || created.UserID != 42 || created.LastStatus != "PENDING" {
		t.Fatalf("Create() did not validate/set monitor fields: %#v", created)
	}

	active := false
	updated, err := service.Update(context.Background(), created.ID, 42, MonitorInput{
		Name: "API v2", URL: "https://api.example/v2", IntervalSeconds: 60, IsActive: &active,
	})
	if err != nil {
		t.Fatal(err)
	}
	if validator.called != updated.URL || updated.IsActive {
		t.Fatalf("Update() did not validate URL or preserve requested state: %#v", updated)
	}
}

func TestMonitorServiceRejectsInvalidTargetBeforePersistence(t *testing.T) {
	repo := &memoryMonitorRepo{monitors: make(map[int64]domain.Monitor)}
	validator := &recordingURLValidator{err: errors.New("private target")}
	service := NewMonitorService(repo, validator)
	_, err := service.Create(context.Background(), 42, MonitorInput{Name: "API", URL: "http://127.0.0.1"})
	if !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("Create() error = %v, want invalid input", err)
	}
	if repo.created != nil {
		t.Fatal("monitor was persisted after SSRF validation failed")
	}
}

func TestMonitorServiceScopesOwnershipForReadAndDelete(t *testing.T) {
	repo := &memoryMonitorRepo{
		monitors: map[int64]domain.Monitor{7: {ID: 7, UserID: 10, Name: "owned"}},
	}
	service := NewMonitorService(repo, &recordingURLValidator{})
	if _, err := service.Get(context.Background(), 7, 11); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("Get() error = %v, want not found for another owner", err)
	}
	if err := service.Delete(context.Background(), 7, 11); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("Delete() error = %v, want not found for another owner", err)
	}
	if repo.lastUser != 11 {
		t.Fatalf("repository received user ID %d, want 11", repo.lastUser)
	}
}
