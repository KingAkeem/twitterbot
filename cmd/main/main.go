package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"gotweet/pkg/conf"
	"gotweet/pkg/demo"
	"gotweet/pkg/sdk"
	"gotweet/pkg/store"
	"io/fs"
	"log"
	"net/http"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/gorilla/mux"
	"github.com/spf13/viper"
)

var (
	errStopConfigWalk = errors.New("stop config walk")
	validUsername     = regexp.MustCompile(`^[A-Za-z0-9_]{1,50}$`)
)

type dataSource interface {
	LookupUserByUsername(username string) (*store.User, error)
	ListTweets(username string) ([]store.Tweet, error)
	ListFollowers(username string) ([]store.User, error)
	ListFollowing(username string) ([]store.User, error)
}

type apiSource struct{}

func (apiSource) LookupUserByUsername(username string) (*store.User, error) {
	return sdk.LookupUserByUsername(username)
}

func (apiSource) ListTweets(username string) ([]store.Tweet, error) {
	return sdk.ListTweets(username)
}

func (apiSource) ListFollowers(username string) ([]store.User, error) {
	user, err := sdk.LookupUserByUsername(username)
	if err != nil {
		return nil, err
	}
	return sdk.ListFollowers(user.ID)
}

func (apiSource) ListFollowing(username string) ([]store.User, error) {
	user, err := sdk.LookupUserByUsername(username)
	if err != nil {
		return nil, err
	}
	return sdk.ListFollowing(user.ID)
}

type server struct {
	source       dataSource
	mode         string
	demoUsername string
}

func main() {
	conf.SetDefaults()
	if err := loadLocalConfig(); err != nil {
		log.Printf("Unable to load twitterbot.env: %v", err)
	}

	appServer, err := configuredServer()
	if err != nil {
		log.Fatal(err)
	}

	port := viper.GetString("PORT")
	log.Printf("Server listening on port %s in %s mode", port, appServer.mode)
	if err := http.ListenAndServe(port, appServer.router()); err != nil {
		log.Fatal(err)
	}
}

func configuredServer() (*server, error) {
	mode := strings.ToLower(strings.TrimSpace(viper.GetString("TWITTERBOT_MODE")))
	switch mode {
	case "demo":
		source, err := demo.New()
		if err != nil {
			return nil, fmt.Errorf("load demo data: %w", err)
		}
		return &server{source: source, mode: mode, demoUsername: demo.Username}, nil
	case "api":
		if strings.TrimSpace(viper.GetString("API_TOKEN")) == "" {
			return nil, errors.New("API_TOKEN is required in api mode; use TWITTERBOT_MODE=demo for local fixtures")
		}
		return &server{source: apiSource{}, mode: mode}, nil
	default:
		return nil, fmt.Errorf("unsupported TWITTERBOT_MODE %q; use api or demo", mode)
	}
}

func (s *server) router() http.Handler {
	router := mux.NewRouter()
	router.Use(corsMiddleware)
	router.HandleFunc("/meta", s.metaHandler).Methods(http.MethodGet)
	router.HandleFunc("/tweets/{username}", s.listTweetsHandler).Methods(http.MethodGet)
	router.HandleFunc("/following/{username}", s.listFollowingHandler).Methods(http.MethodGet)
	router.HandleFunc("/followers/{username}", s.listFollowersHandler).Methods(http.MethodGet)
	router.HandleFunc("/user/{username}", s.lookupUserHandler).Methods(http.MethodGet)
	return router
}

func loadLocalConfig() error {
	var configDir string
	err := filepath.WalkDir(".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry == nil {
			return nil
		}
		if entry.IsDir() && shouldSkipConfigDir(entry.Name()) {
			return filepath.SkipDir
		}
		if entry.IsDir() || entry.Name() != "twitterbot.env" {
			return nil
		}

		configDir = filepath.Dir(path)
		return errStopConfigWalk
	})
	if errors.Is(err, errStopConfigWalk) {
		err = nil
	}
	if err != nil {
		return err
	}
	if configDir == "" {
		return nil
	}
	return conf.LoadConfig(configDir)
}

func shouldSkipConfigDir(name string) bool {
	switch name {
	case ".git", "build", "node_modules":
		return true
	default:
		return false
	}
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		next.ServeHTTP(w, r)
	})
}

func usernameFromRequest(r *http.Request) (string, error) {
	username := strings.TrimPrefix(strings.TrimSpace(mux.Vars(r)["username"]), "@")
	if !validUsername.MatchString(username) {
		return "", errors.New("username must contain only letters, numbers, or underscores")
	}
	return username, nil
}

func (s *server) metaHandler(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{
		"mode":          s.mode,
		"demo_username": s.demoUsername,
	})
}

func (s *server) listTweetsHandler(w http.ResponseWriter, r *http.Request) {
	username, err := usernameFromRequest(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}
	tweets, err := s.source.ListTweets(username)
	if err != nil {
		s.writeLookupError(w, fmt.Sprintf("Unable to lookup posts for username %s", username), err)
		return
	}
	writeJSON(w, http.StatusOK, tweets)
}

func (s *server) listFollowingHandler(w http.ResponseWriter, r *http.Request) {
	username, err := usernameFromRequest(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}
	following, err := s.source.ListFollowing(username)
	if err != nil {
		s.writeLookupError(w, fmt.Sprintf("Unable to lookup following for username %s", username), err)
		return
	}
	writeJSON(w, http.StatusOK, following)
}

func (s *server) listFollowersHandler(w http.ResponseWriter, r *http.Request) {
	username, err := usernameFromRequest(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}
	followers, err := s.source.ListFollowers(username)
	if err != nil {
		s.writeLookupError(w, fmt.Sprintf("Unable to lookup followers for username %s", username), err)
		return
	}
	writeJSON(w, http.StatusOK, followers)
}

func (s *server) lookupUserHandler(w http.ResponseWriter, r *http.Request) {
	username, err := usernameFromRequest(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}
	user, err := s.source.LookupUserByUsername(username)
	if err != nil {
		s.writeLookupError(w, fmt.Sprintf("Unable to lookup user by username %s", username), err)
		return
	}
	writeJSON(w, http.StatusOK, user)
}

func (s *server) writeLookupError(w http.ResponseWriter, message string, err error) {
	if errors.Is(err, demo.ErrNotFound) {
		writeError(w, http.StatusNotFound, message, err)
		return
	}
	writeError(w, http.StatusBadGateway, message, err)
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		log.Printf("Unable to write JSON response: %v", err)
	}
}

func writeError(w http.ResponseWriter, status int, message string, err error) {
	errMsg := message
	if err != nil {
		errMsg = fmt.Sprintf("%s. Error: %v", message, err)
	}
	log.Println(errMsg)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if encodeErr := json.NewEncoder(w).Encode(map[string]string{"error": errMsg}); encodeErr != nil {
		log.Printf("Unable to write JSON error response: %v", encodeErr)
	}
}
