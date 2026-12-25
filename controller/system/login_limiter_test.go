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
		if !app.allowLoginAttemptAt("10.0.0.1", "protected", now) {
			t.Fatal("early limit")
		}
	}
	for i := 1; i < maxLoginAttemptKeys; i++ {
		if !app.allowLoginAttemptAt(fmt.Sprintf("10.%d.%d.%d", (i>>16)&255, (i>>8)&255, i&255), fmt.Sprint(i), now) {
			t.Fatal("early capacity limit")
		}
	}
	for i := 0; i < 100; i++ {
		if app.allowLoginAttemptAt(fmt.Sprintf("198.51.100.%d", i), fmt.Sprintf("overflow-%d", i), now) {
			t.Fatal("capacity exceeded")
		}
	}
	if len(app.loginAttempts) != maxLoginAttemptKeys {
		t.Fatal("unexpected cache size")
	}
	if app.allowLoginAttemptAt("10.0.0.1", "protected", now) {
		t.Fatal("active limit evicted")
	}
	if !app.allowLoginAttemptAt("10.0.0.2", "fresh", now.Add(loginAttemptWindow)) {
		t.Fatal("expired entries not reclaimed")
	}
	if len(app.loginAttempts) != 1 {
		t.Fatal("stale keys retained")
	}
	if app.allowLoginAttemptAt("10.0.0.2", strings.Repeat("x", 65), now.Add(loginAttemptWindow)) {
		t.Fatal("oversized key accepted")
	}
}

func TestLoginLimiterPerIPDoesNotExhaustGlobalCapacity(t *testing.T) {
	app := &App{}
	now := time.Now()
	for i := 0; i < maxLoginAttemptsPerIP; i++ {
		if !app.allowLoginAttemptAt("192.0.2.99", fmt.Sprintf("spray-%d", i), now) {
			t.Fatalf("unexpected early per-IP block at attempt %d", i)
		}
	}
	if app.allowLoginAttemptAt("192.0.2.99", "spray-over-limit", now) {
		t.Fatal("single IP exceeded per-IP login cap")
	}
	if !app.allowLoginAttemptAt("192.0.2.100", "legit-user", now) {
		t.Fatal("single IP spray blocked unrelated IP")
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
