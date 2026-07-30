package demo

import (
	"errors"
	"testing"
)

func TestSourceLoadsAllFixtureTypes(t *testing.T) {
	source, err := New()
	if err != nil {
		t.Fatal(err)
	}

	profile, err := source.LookupUserByUsername("@DEMO_ANALYST")
	if err != nil {
		t.Fatal(err)
	}
	if profile.Username != Username {
		t.Fatalf("unexpected fixture username %q", profile.Username)
	}

	tweets, err := source.ListTweets(Username)
	if err != nil || len(tweets) == 0 {
		t.Fatalf("expected post fixtures, got %d: %v", len(tweets), err)
	}
	followers, err := source.ListFollowers(Username)
	if err != nil || len(followers) == 0 {
		t.Fatalf("expected follower fixtures, got %d: %v", len(followers), err)
	}
	following, err := source.ListFollowing(Username)
	if err != nil || len(following) == 0 {
		t.Fatalf("expected following fixtures, got %d: %v", len(following), err)
	}
}

func TestSourceRejectsUnknownDemoUsername(t *testing.T) {
	source, err := New()
	if err != nil {
		t.Fatal(err)
	}
	_, err = source.LookupUserByUsername("someone_else")
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}
