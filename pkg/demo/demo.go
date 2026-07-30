package demo

import (
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"gotweet/pkg/store"
	"strings"
)

const Username = "demo_analyst"

var ErrNotFound = errors.New("demo profile not found")

//go:embed fixtures/*.json
var fixtures embed.FS

type Source struct {
	profile   store.User
	tweets    []store.Tweet
	followers []store.User
	following []store.User
}

func New() (*Source, error) {
	value := &Source{}
	if err := load("fixtures/profile.json", &value.profile); err != nil {
		return nil, err
	}
	if err := load("fixtures/posts.json", &value.tweets); err != nil {
		return nil, err
	}
	if err := load("fixtures/followers.json", &value.followers); err != nil {
		return nil, err
	}
	if err := load("fixtures/following.json", &value.following); err != nil {
		return nil, err
	}
	return value, nil
}

func load(name string, target any) error {
	data, err := fixtures.ReadFile(name)
	if err != nil {
		return fmt.Errorf("read demo fixture %s: %w", name, err)
	}
	if err := json.Unmarshal(data, target); err != nil {
		return fmt.Errorf("decode demo fixture %s: %w", name, err)
	}
	return nil
}

func matches(username string) bool {
	return strings.EqualFold(strings.TrimPrefix(strings.TrimSpace(username), "@"), Username)
}

func (s *Source) LookupUserByUsername(username string) (*store.User, error) {
	if !matches(username) {
		return nil, ErrNotFound
	}
	value := s.profile
	return &value, nil
}

func (s *Source) ListTweets(username string) ([]store.Tweet, error) {
	if !matches(username) {
		return nil, ErrNotFound
	}
	return append([]store.Tweet(nil), s.tweets...), nil
}

func (s *Source) ListFollowers(username string) ([]store.User, error) {
	if !matches(username) {
		return nil, ErrNotFound
	}
	return append([]store.User(nil), s.followers...), nil
}

func (s *Source) ListFollowing(username string) ([]store.User, error) {
	if !matches(username) {
		return nil, ErrNotFound
	}
	return append([]store.User(nil), s.following...), nil
}
