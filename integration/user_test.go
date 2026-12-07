//go:build integration

package integration

import (
	"errors"
	"fmt"
	"reflect"
	"sync"
	"testing"

	"feedflow/constants"
	"feedflow/model"
	"feedflow/service"
)

// TestSaveToES_OverwritesSameID documents the Elasticsearch behavior behind the
// sign-up race: a plain index call with an existing id replaces the document
// without any error. This is why sign-up must not use SaveToES.
func TestSaveToES_OverwritesSameID(t *testing.T) {
	username := "overwrite-demo"

	if err := es.SaveToES(model.User{Username: username, Gender: "first"}, constants.USER_INDEX, username); err != nil {
		t.Fatalf("first save: %v", err)
	}
	if err := es.SaveToES(model.User{Username: username, Gender: "second"}, constants.USER_INDEX, username); err != nil {
		t.Fatalf("second save returned an error, want a silent overwrite: %v", err)
	}

	item, found, err := es.GetInto(constants.USER_INDEX, username, reflect.TypeOf(model.User{}))
	if err != nil || !found {
		t.Fatalf("get: found=%v err=%v", found, err)
	}
	if got := item.(model.User).Gender; got != "second" {
		t.Fatalf("stored gender = %q, want %q (the second write should win)", got, "second")
	}
}

// TestAddUser_ConcurrentSameUsername is the regression test for the sign-up
// race: many sign-ups for one username at once must create exactly one
// account, and that account must keep the winner's password.
func TestAddUser_ConcurrentSameUsername(t *testing.T) {
	const attempts = 20
	username := "race-user"

	var (
		wg      sync.WaitGroup
		start   = make(chan struct{})
		results = make([]error, attempts)
	)
	for i := 0; i < attempts; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			user := &model.User{Username: username, Password: fmt.Sprintf("password-%02d", i)}
			<-start
			results[i] = service.AddUser(user)
		}(i)
	}
	close(start)
	wg.Wait()

	winner := -1
	for i, err := range results {
		switch {
		case err == nil:
			if winner != -1 {
				t.Fatalf("attempts %d and %d both succeeded; want exactly one", winner, i)
			}
			winner = i
		case errors.Is(err, service.ErrUserExists):
		default:
			t.Fatalf("attempt %d: unexpected error: %v", i, err)
		}
	}
	if winner == -1 {
		t.Fatal("no attempt succeeded; want exactly one")
	}

	// Only the winner's password may sign in; any other would mean a later
	// write overwrote the account.
	for i := 0; i < attempts; i++ {
		ok, err := service.CheckUser(username, fmt.Sprintf("password-%02d", i))
		if err != nil {
			t.Fatalf("CheckUser with password %d: %v", i, err)
		}
		if ok != (i == winner) {
			t.Errorf("password %d signs in = %v, want %v (winner is %d)", i, ok, i == winner, winner)
		}
	}
}

// TestSignInImmediatelyAfterSignUp checks that sign-in does not depend on the
// index refresh: CheckUser reads by id (real-time get), not by search.
func TestSignInImmediatelyAfterSignUp(t *testing.T) {
	username := "fresh-user"
	password := "fresh-password"

	if err := service.AddUser(&model.User{Username: username, Password: password}); err != nil {
		t.Fatalf("AddUser: %v", err)
	}

	ok, err := service.CheckUser(username, password)
	if err != nil {
		t.Fatalf("CheckUser: %v", err)
	}
	if !ok {
		t.Fatal("sign-in right after sign-up failed; want success without waiting for refresh")
	}
}
