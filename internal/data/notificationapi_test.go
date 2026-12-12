package data

import (
	"testing"
	"time"
)

func TestFindBestWorkflowRunMatch(t *testing.T) {
	baseTime := time.Date(2024, 1, 15, 12, 0, 0, 0, time.UTC)

	tests := []struct {
		name                  string
		runs                  []WorkflowRun
		notificationUpdatedAt time.Time
		expectedId            int64
		expectedNil           bool
	}{
		{
			name:                  "empty runs returns nil",
			runs:                  []WorkflowRun{},
			notificationUpdatedAt: baseTime,
			expectedNil:           true,
		},
		{
			name: "single run within time window is selected",
			runs: []WorkflowRun{
				{
					Id:        1,
					Name:      "CI",
					HtmlUrl:   "https://github.com/owner/repo/actions/runs/1",
					UpdatedAt: baseTime.Add(-5 * time.Minute),
				},
			},
			notificationUpdatedAt: baseTime,
			expectedId:            1,
		},
		{
			name: "closest run within time window is selected",
			runs: []WorkflowRun{
				{
					Id:        1,
					Name:      "CI",
					HtmlUrl:   "https://github.com/owner/repo/actions/runs/1",
					UpdatedAt: baseTime.Add(-30 * time.Minute),
				},
				{
					Id:        2,
					Name:      "CI",
					HtmlUrl:   "https://github.com/owner/repo/actions/runs/2",
					UpdatedAt: baseTime.Add(-5 * time.Minute),
				},
				{
					Id:        3,
					Name:      "CI",
					HtmlUrl:   "https://github.com/owner/repo/actions/runs/3",
					UpdatedAt: baseTime.Add(-15 * time.Minute),
				},
			},
			notificationUpdatedAt: baseTime,
			expectedId:            2, // 5 minutes is closest
		},
		{
			name: "run slightly after notification time is selected",
			runs: []WorkflowRun{
				{
					Id:        1,
					Name:      "CI",
					HtmlUrl:   "https://github.com/owner/repo/actions/runs/1",
					UpdatedAt: baseTime.Add(2 * time.Minute),
				},
				{
					Id:        2,
					Name:      "CI",
					HtmlUrl:   "https://github.com/owner/repo/actions/runs/2",
					UpdatedAt: baseTime.Add(-10 * time.Minute),
				},
			},
			notificationUpdatedAt: baseTime,
			expectedId:            1, // 2 minutes after is closer than 10 minutes before
		},
		{
			name: "no runs within time window falls back to first run",
			runs: []WorkflowRun{
				{
					Id:        1,
					Name:      "CI",
					HtmlUrl:   "https://github.com/owner/repo/actions/runs/1",
					UpdatedAt: baseTime.Add(-2 * time.Hour),
				},
				{
					Id:        2,
					Name:      "CI",
					HtmlUrl:   "https://github.com/owner/repo/actions/runs/2",
					UpdatedAt: baseTime.Add(-3 * time.Hour),
				},
			},
			notificationUpdatedAt: baseTime,
			expectedId:            1, // Falls back to first (most recent) run
		},
		{
			name: "exact time match is selected",
			runs: []WorkflowRun{
				{
					Id:        1,
					Name:      "CI",
					HtmlUrl:   "https://github.com/owner/repo/actions/runs/1",
					UpdatedAt: baseTime.Add(-10 * time.Minute),
				},
				{
					Id:        2,
					Name:      "CI",
					HtmlUrl:   "https://github.com/owner/repo/actions/runs/2",
					UpdatedAt: baseTime,
				},
				{
					Id:        3,
					Name:      "CI",
					HtmlUrl:   "https://github.com/owner/repo/actions/runs/3",
					UpdatedAt: baseTime.Add(-5 * time.Minute),
				},
			},
			notificationUpdatedAt: baseTime,
			expectedId:            2, // Exact match
		},
		{
			name: "run at edge of time window (59 minutes) is selected",
			runs: []WorkflowRun{
				{
					Id:        1,
					Name:      "CI",
					HtmlUrl:   "https://github.com/owner/repo/actions/runs/1",
					UpdatedAt: baseTime.Add(-59 * time.Minute),
				},
				{
					Id:        2,
					Name:      "CI",
					HtmlUrl:   "https://github.com/owner/repo/actions/runs/2",
					UpdatedAt: baseTime.Add(-61 * time.Minute),
				},
			},
			notificationUpdatedAt: baseTime,
			expectedId:            1, // 59 minutes is within the 1 hour window
		},
		{
			name: "notification time before all runs still finds closest",
			runs: []WorkflowRun{
				{
					Id:        1,
					Name:      "CI",
					HtmlUrl:   "https://github.com/owner/repo/actions/runs/1",
					UpdatedAt: baseTime.Add(30 * time.Minute),
				},
				{
					Id:        2,
					Name:      "CI",
					HtmlUrl:   "https://github.com/owner/repo/actions/runs/2",
					UpdatedAt: baseTime.Add(10 * time.Minute),
				},
			},
			notificationUpdatedAt: baseTime,
			expectedId:            2, // 10 minutes after is closer
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := FindBestWorkflowRunMatch(tt.runs, tt.notificationUpdatedAt)

			if tt.expectedNil {
				if result != nil {
					t.Errorf("FindBestWorkflowRunMatch() = %v, want nil", result)
				}
				return
			}

			if result == nil {
				t.Errorf("FindBestWorkflowRunMatch() = nil, want run with id %d", tt.expectedId)
				return
			}

			if result.Id != tt.expectedId {
				t.Errorf(
					"FindBestWorkflowRunMatch() returned run id %d, want %d",
					result.Id,
					tt.expectedId,
				)
			}
		})
	}
}

func TestNotificationDataGetUrl(t *testing.T) {
	tests := []struct {
		name     string
		data     NotificationData
		expected string
	}{
		{
			name: "uses HtmlUrl from repository",
			data: NotificationData{
				Repository: NotificationRepository{
					FullName: "owner/repo",
					HtmlUrl:  "https://github.com/owner/repo",
				},
			},
			expected: "https://github.com/owner/repo",
		},
		{
			name: "uses GHE host from HtmlUrl",
			data: NotificationData{
				Repository: NotificationRepository{
					FullName: "org/repo",
					HtmlUrl:  "https://ghe.company.com/org/repo",
				},
			},
			expected: "https://ghe.company.com/org/repo",
		},
		{
			name: "trims trailing slash from HtmlUrl",
			data: NotificationData{
				Repository: NotificationRepository{
					FullName: "org/repo",
					HtmlUrl:  "https://ghe.company.com/org/repo/",
				},
			},
			expected: "https://ghe.company.com/org/repo",
		},
		{
			name: "falls back to github.com when HtmlUrl is empty",
			data: NotificationData{
				Repository: NotificationRepository{
					FullName: "owner/repo",
					HtmlUrl:  "",
				},
			},
			expected: "https://github.com/owner/repo",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.data.GetUrl()
			if result != tt.expected {
				t.Errorf("GetUrl() = %q, want %q", result, tt.expected)
			}
		})
	}
}

func TestNotificationsQuery(t *testing.T) {
	tests := []struct {
		name      string
		readState NotificationReadState
		done      bool
		expected  string
	}{
		{
			name:      "unread inbox leaves out done notifications",
			readState: NotificationStateUnread,
			expected:  "per_page=20&page=2&is_done=false",
		},
		{
			name:      "read inbox includes read notifications, but not done ones",
			readState: NotificationStateRead,
			expected:  "per_page=20&page=2&all=true&is_done=false",
		},
		{
			name:      "whole inbox includes read notifications, but not done ones",
			readState: NotificationStateAll,
			expected:  "per_page=20&page=2&all=true&is_done=false",
		},
		{
			name:      "done notifications need all=true",
			readState: NotificationStateUnread,
			done:      true,
			expected:  "per_page=20&page=2&all=true&is_done=true",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := notificationsQuery(20, 2, tt.readState, tt.done); got != tt.expected {
				t.Errorf("notificationsQuery() = %q, want %q", got, tt.expected)
			}
		})
	}
}
