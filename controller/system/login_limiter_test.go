package system

import (
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestLoginLimiterCapacityAndExpiry(t *testing.T) {
	app := &App{}
	now := time.Now()
	for i := 0; i < 10; i++ {
		if !app.allowLoginAttemptAt("ip", "protected", now) {
			t.Fatal("early limit")
		}
	}
	for i := 1; i < maxLoginAttemptKeys; i++ {
		if !app.allowLoginAttemptAt("ip", fmt.Sprint(i), now) {
			t.Fatal("early capacity limit")
		}
	}
	for i := 0; i < 100; i++ {
		if app.allowLoginAttemptAt("ip", fmt.Sprintf("overflow-%d", i), now) {
			t.Fatal("capacity exceeded")
		}
	}
	if len(app.loginAttempts) != maxLoginAttemptKeys {
		t.Fatal("unexpected cache size")
	}
	if app.allowLoginAttemptAt("ip", "protected", now) {
		t.Fatal("active limit evicted")
	}
	if !app.allowLoginAttemptAt("ip", "fresh", now.Add(loginAttemptWindow)) {
		t.Fatal("expired entries not reclaimed")
	}
	if len(app.loginAttempts) != 1 {
		t.Fatal("stale keys retained")
	}
	if app.allowLoginAttemptAt("ip", strings.Repeat("x", 65), now.Add(loginAttemptWindow)) {
		t.Fatal("oversized key accepted")
	}
}

func TestLoginLimiterWindowAndSuccess(t *testing.T) {
	app := &App{}
	now := time.Now()
	for i := 0; i < 10; i++ {
		app.allowLoginAttemptAt("ip", "user", now)
	}
	if app.allowLoginAttemptAt("ip", "user", now.Add(loginAttemptWindow-time.Nanosecond)) {
		t.Fatal("window ended early")
	}
	if !app.allowLoginAttemptAt("ip", "user", now.Add(loginAttemptWindow)) {
		t.Fatal("window did not expire")
	}
	app.clearLoginAttempts("ip", "user")
	if len(app.loginAttempts) != 0 {
		t.Fatal("successful login did not clear state")
	}
}

func TestLoginLimiterConcurrentAccess(t *testing.T) {
	app := &App{}
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 100; j++ {
				app.allowLoginAttempt("ip", "user")
				app.clearLoginAttempts("ip", "user")
			}
		}()
	}
	wg.Wait()
}
