package notificationssection

import (
	"errors"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/dlvhdr/gh-dash/v4/internal/config"
	"github.com/dlvhdr/gh-dash/v4/internal/data"
	"github.com/dlvhdr/gh-dash/v4/internal/tui/components/notificationrow"
	"github.com/dlvhdr/gh-dash/v4/internal/tui/constants"
	"github.com/dlvhdr/gh-dash/v4/internal/tui/context"
	"github.com/dlvhdr/gh-dash/v4/internal/tui/theme"
)

// noopStartTask is a stub that returns nil for testing
func noopStartTask(task context.Task) tea.Cmd {
	return nil
}

func TestCheckoutPR(t *testing.T) {
	tests := []struct {
		name      string
		prNumber  int
		repoName  string
		repoPaths map[string]string
		wantErr   bool
		wantNil   bool
	}{
		{
			name:      "returns error when repo path not configured",
			prNumber:  123,
			repoName:  "owner/repo",
			repoPaths: map[string]string{},
			wantErr:   true,
			wantNil:   true,
		},
		{
			name:     "returns command when repo path is configured",
			prNumber: 123,
			repoName: "owner/repo",
			repoPaths: map[string]string{
				"owner/repo": "/path/to/repo",
			},
			wantErr: false,
			wantNil: false,
		},
		{
			name:     "returns command with tilde path",
			prNumber: 456,
			repoName: "my-org/my-repo",
			repoPaths: map[string]string{
				"my-org/my-repo": "~/projects/my-repo",
			},
			wantErr: false,
			wantNil: false,
		},
		{
			name:      "returns error for unconfigured repo even with other repos configured",
			prNumber:  789,
			repoName:  "other/repo",
			repoPaths: map[string]string{"owner/repo": "/path/to/repo"},
			wantErr:   true,
			wantNil:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := &context.ProgramContext{
				Config: &config.Config{
					RepoPaths: tt.repoPaths,
				},
				StartTask: noopStartTask,
			}

			cmd, err := CheckoutPR(ctx, tt.prNumber, tt.repoName)

			if tt.wantErr && err == nil {
				t.Errorf("CheckoutPR() error = nil, want error")
			}
			if !tt.wantErr && err != nil {
				t.Errorf("CheckoutPR() error = %v, want nil", err)
			}
			if tt.wantNil && cmd != nil {
				t.Errorf("CheckoutPR() returned non-nil cmd, want nil")
			}
			if !tt.wantNil && cmd == nil {
				t.Errorf("CheckoutPR() returned nil cmd, want non-nil")
			}
		})
	}
}

func TestCheckoutPRErrorMessage(t *testing.T) {
	ctx := &context.ProgramContext{
		Config: &config.Config{
			RepoPaths: map[string]string{},
		},
		StartTask: noopStartTask,
	}

	_, err := CheckoutPR(ctx, 123, "owner/repo")

	if err == nil {
		t.Fatal("CheckoutPR() expected error, got nil")
	}

	expectedMsg := "local path to repo not specified, set one in your config.yml under repoPaths"
	if err.Error() != expectedMsg {
		t.Errorf("CheckoutPR() error = %q, want %q", err.Error(), expectedMsg)
	}
}

// TestMarkAsDoneUsesTheRightNotification is a regression test for a pointer-aliasing bug in markAsDone():
// GetCurrNotification() returns a pointer into the Notifications slice, so the command has to capture what it needs
// before the slice changes. The test removes the notification from the slice between creating the command and running
// it, and checks that the done mark and the bookmark removal still go to that notification, not the one shifted into
// its place.
func TestMarkAsDoneUsesTheRightNotification(t *testing.T) {
	var markedDone []string
	origFunc := markNotificationDoneFunc
	markNotificationDoneFunc = func(id string) error {
		markedDone = append(markedDone, id)
		return nil
	}
	defer func() { markNotificationDoneFunc = origFunc }()

	store := data.NewBookmarkStoreForTesting("")
	restoreStore := data.OverrideBookmarkStoreForTesting(store)
	defer restoreStore()
	store.Add("notif-A")
	store.Add("notif-B")

	// A zero-value Table has its cursor at index 0, so GetCurrNotification() returns &m.Notifications[0].
	m := Model{
		Notifications: []notificationrow.Data{
			{Notification: data.NotificationData{Id: "notif-A"}},
			{Notification: data.NotificationData{Id: "notif-B"}},
		},
		sessionMarkedDone: make(map[string]bool),
		sessionMarkedRead: make(map[string]bool),
	}
	m.Ctx = &context.ProgramContext{StartTask: noopStartTask}

	cmd := m.markAsDone()
	if cmd == nil {
		t.Fatal("markAsDone() returned nil cmd")
	}

	// Remove notif-A, which shifts notif-B into position 0.
	m.Notifications = append(m.Notifications[:0], m.Notifications[1:]...)

	if cmds, ok := cmd().(tea.BatchMsg); ok {
		for _, c := range cmds {
			if c != nil {
				c()
			}
		}
	}

	if len(markedDone) != 1 || markedDone[0] != "notif-A" {
		t.Errorf("marked done %v, want [notif-A]", markedDone)
	}
	if store.IsBookmarked("notif-A") {
		t.Error("notif-A should no longer be bookmarked once it's done")
	}
	if !store.IsBookmarked("notif-B") {
		t.Error("notif-B should still be bookmarked")
	}
}

func TestUpdateNotificationKeepsCursorOnNewLastItem(t *testing.T) {
	cfg, err := config.ParseConfig(config.Location{
		ConfigFlag:       "../../../config/testdata/test-config.yml",
		SkipGlobalConfig: true,
	})
	if err != nil {
		t.Fatalf("Failed to parse config: %v", err)
	}

	ctx := &context.ProgramContext{
		Config: &cfg,
	}
	ctx.Theme = theme.ParseTheme(ctx.Config)
	ctx.Styles = context.InitStyles(ctx.Theme)

	m := NewModel(0, ctx, config.NotificationsSectionConfig{}, time.Now())
	m.Notifications = []notificationrow.Data{
		{Notification: data.NotificationData{Id: "notif-A"}},
		{Notification: data.NotificationData{Id: "notif-B"}},
		{Notification: data.NotificationData{Id: "notif-C"}},
	}
	m.TotalCount = len(m.Notifications)
	m.Table.SetRows(m.BuildRows())

	m.LastItem()
	if got := m.CurrRow(); got != 2 {
		t.Fatalf("CurrRow() = %d, want 2 before removal", got)
	}

	m.Update(UpdateNotificationMsg{
		Id:        "notif-C",
		IsRemoved: true,
	})

	if got := m.CurrRow(); got != 1 {
		t.Fatalf("CurrRow() = %d, want 1 after removing the last notification", got)
	}

	current := m.GetCurrNotification()
	if current == nil {
		t.Fatal("GetCurrNotification() returned nil")
	}

	if got := current.GetId(); got != "notif-B" {
		t.Fatalf("GetCurrNotification().GetId() = %q, want %q", got, "notif-B")
	}
}

// After "mark all as done", a notification also marked read this session must not come back: Session-read IDs are
// refetched by thread ID, which is_done can't exclude. And a notification loaded since the command started, or one
// that failed, isn't done.
func TestClearAllNotificationsKeepsDoneNotificationsOut(t *testing.T) {
	cfg, err := config.ParseConfig(config.Location{
		ConfigFlag:       "../../../config/testdata/test-config.yml",
		SkipGlobalConfig: true,
	})
	if err != nil {
		t.Fatalf("Failed to parse config: %v", err)
	}
	ctx := &context.ProgramContext{Config: &cfg, StartTask: noopStartTask}
	ctx.Theme = theme.ParseTheme(ctx.Config)
	ctx.Styles = context.InitStyles(ctx.Theme)

	m := NewModel(0, ctx, config.NotificationsSectionConfig{}, time.Now())
	m.Notifications = []notificationrow.Data{
		{Notification: data.NotificationData{Id: "notif-A"}},
		{Notification: data.NotificationData{Id: "notif-B"}},
		{Notification: data.NotificationData{Id: "notif-C"}},
	}
	m.sessionMarkedRead["notif-A"] = true
	m.sessionMarkedRead["notif-C"] = true

	m.Update(ClearAllNotificationsMsg{Ids: []string{"notif-A", "notif-B"}})

	for _, id := range []string{"notif-A", "notif-B"} {
		if !m.sessionMarkedDone[id] {
			t.Errorf("%s should be tracked as done", id)
		}
	}
	if m.sessionMarkedDone["notif-C"] {
		t.Error("notif-C wasn't marked done, so it shouldn't be tracked as done")
	}
	if m.sessionMarkedRead["notif-A"] {
		t.Error("notif-A should no longer be tracked as read, so it isn't refetched")
	}
	if !m.sessionMarkedRead["notif-C"] {
		t.Error("notif-C should stay tracked as read")
	}
}

// When marking all as done partly fails, the section still has to learn which notifications are done now.
func TestMarkAllAsDoneReportsTheOnesThatSucceeded(t *testing.T) {
	origFunc := markNotificationDoneFunc
	markNotificationDoneFunc = func(id string) error {
		if id == "notif-B" {
			return errors.New("boom")
		}
		return nil
	}
	defer func() { markNotificationDoneFunc = origFunc }()

	restoreStore := data.OverrideBookmarkStoreForTesting(data.NewBookmarkStoreForTesting(""))
	defer restoreStore()

	m := Model{
		Notifications: []notificationrow.Data{
			{Notification: data.NotificationData{Id: "notif-A"}},
			{Notification: data.NotificationData{Id: "notif-B"}},
		},
		sessionMarkedDone: make(map[string]bool),
		sessionMarkedRead: make(map[string]bool),
	}
	m.Ctx = &context.ProgramContext{StartTask: noopStartTask}

	// tea.Batch drops the nil start command, so the result may be the task's own message rather than a batch.
	var finished *constants.TaskFinishedMsg
	switch msg := m.markAllAsDone()().(type) {
	case constants.TaskFinishedMsg:
		finished = &msg
	case tea.BatchMsg:
		for _, c := range msg {
			if c == nil {
				continue
			}
			if inner, ok := c().(constants.TaskFinishedMsg); ok {
				finished = &inner
			}
		}
	}
	if finished == nil {
		t.Fatal("markAllAsDone() sent no TaskFinishedMsg")
	}
	if finished.Err == nil {
		t.Error("the failure should be reported")
	}
	clear, ok := finished.Msg.(ClearAllNotificationsMsg)
	if !ok {
		t.Fatalf("Msg = %T, want ClearAllNotificationsMsg", finished.Msg)
	}
	if len(clear.Ids) != 1 || clear.Ids[0] != "notif-A" {
		t.Errorf("Ids = %v, want [notif-A]", clear.Ids)
	}
}
