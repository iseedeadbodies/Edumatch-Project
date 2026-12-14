package domain

import (
	"testing"
	"time"
)

func TestCheckLinkToken(t *testing.T) {
	now := time.Now()
	if err := CheckLinkToken(now.Add(time.Minute), nil, now); err != nil {
		t.Fatalf("действующая ссылка отклонена: %v", err)
	}
	if CheckLinkToken(now.Add(-time.Second), nil, now) == nil {
		t.Error("просроченная ссылка должна отклоняться")
	}
	used := now.Add(-time.Minute)
	if CheckLinkToken(now.Add(time.Hour), &used, now) == nil {
		t.Error("ссылку нельзя использовать повторно")
	}
}

func TestRetryDelay_Exponential(t *testing.T) {
	base := 30 * time.Second
	for attempts, want := range map[int]time.Duration{1: 30 * time.Second, 2: time.Minute, 3: 2 * time.Minute} {
		got, ok := RetryDelay(attempts, 5, base)
		if !ok || got != want {
			t.Errorf("попытка %d: ожидали %v, получили %v (ok=%v)", attempts, want, got, ok)
		}
	}
	if _, ok := RetryDelay(5, 5, base); ok {
		t.Error("после последней попытки повторов быть не должно")
	}
}

func TestInvitationCallbackRoundTrip(t *testing.T) {
	data := InvitationCallback(ActionAccept, "abc")
	action, id, err := ParseInvitationCallback(data)
	if err != nil || action != ActionAccept || id != "abc" {
		t.Fatalf("разбор %q: %v %v %v", data, action, id, err)
	}
	for _, bad := range []string{"", "inv:accept", "x:accept:1", "inv:cancel:1", "inv:accept:"} {
		if _, _, err := ParseInvitationCallback(bad); err == nil {
			t.Errorf("%q должно отклоняться", bad)
		}
	}
}
