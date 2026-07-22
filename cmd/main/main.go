package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"gotweet/pkg/conf"
	"gotweet/pkg/sdk"
	"io/fs"
	"log"
	"net/http"
	"path/filepath"

	"github.com/gorilla/mux"
	"github.com/spf13/viper"
)

var errStopConfigWalk = errors.New("stop config walk")

func main() {
	conf.SetDefaults()
	if err := loadLocalConfig(); err != nil {
		log.Printf("Unable to load twitterbot.env: %v", err)
	}

	router := mux.NewRouter()
	router.Use(corsMiddleware)
	router.HandleFunc("/tweets/{username}", listTweetsHandler).Methods(http.MethodGet)
	router.HandleFunc("/following/{username}", listFollowingHandler).Methods(http.MethodGet)
	router.HandleFunc("/followers/{username}", listFollowersHandler).Methods(http.MethodGet)
	router.HandleFunc("/user/{username}", lookupUserHandler).Methods(http.MethodGet)

	port := viper.GetString("PORT")
	log.Println("Server listening on port " + port)
	err := http.ListenAndServe(port, router)
	if err != nil {
		panic(err)
	}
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

func listTweetsHandler(w http.ResponseWriter, r *http.Request) {
	username := mux.Vars(r)["username"]
	tweets, err := sdk.ListTweets(username)
	if err != nil {
		writeError(w, http.StatusBadGateway, fmt.Sprintf("Unable to lookup tweets for username %s", username), err)
		return
	}

	writeJSON(w, tweets)
}

func listFollowingHandler(w http.ResponseWriter, r *http.Request) {
	username := mux.Vars(r)["username"]
	user, err := sdk.LookupUserByUsername(username)
	if err != nil {
		writeError(w, http.StatusBadGateway, fmt.Sprintf("Unable to lookup user by username %s", username), err)
		return
	}

	following, err := sdk.ListFollowing(user.ID)
	if err != nil {
		writeError(w, http.StatusBadGateway, fmt.Sprintf("Unable to lookup following for user ID %s", user.ID), err)
		return
	}

	writeJSON(w, following)
}

func listFollowersHandler(w http.ResponseWriter, r *http.Request) {
	username := mux.Vars(r)["username"]
	user, err := sdk.LookupUserByUsername(username)
	if err != nil {
		writeError(w, http.StatusBadGateway, fmt.Sprintf("Unable to lookup user by username %s", username), err)
		return
	}

	followers, err := sdk.ListFollowers(user.ID)
	if err != nil {
		writeError(w, http.StatusBadGateway, fmt.Sprintf("Unable to lookup followers for user ID %s", user.ID), err)
		return
	}

	writeJSON(w, followers)
}

func lookupUserHandler(w http.ResponseWriter, r *http.Request) {
	username := mux.Vars(r)["username"]
	user, err := sdk.LookupUserByUsername(username)
	if err != nil {
		writeError(w, http.StatusBadGateway, fmt.Sprintf("Unable to lookup user by username %s", username), err)
		return
	}

	writeJSON(w, user)
}

func writeJSON(w http.ResponseWriter, payload any) {
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		log.Printf("Unable to write JSON response: %v", err)
	}
}

func writeError(w http.ResponseWriter, status int, message string, err error) {
	errMsg := fmt.Sprintf("%s. Error: %v", message, err)
	log.Println(errMsg)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]string{"error": errMsg})
}
