package sdk

import (
	"bytes"
	"encoding/json"
	"fmt"
	"gotweet/pkg/store"
	"io"
	"net/http"
	neturl "net/url"
	"strings"

	"github.com/spf13/viper"
)

var (
	// additional fields used in requests for each object type
	userFields  = []string{"created_at", "description", "location", "profile_image_url", "url", "verified"}
	tweetFields = []string{"created_at", "source", "text", "geo"}
)

// SendGroupDm sends a single message to multiple users using the IDs given.
func SendGroupDm(text string, ids []string) error {
	// create JSON payload
	payload := struct {
		Message struct {
			Text string `json:"text"`
		} `json:"message"`
		ParticipantIDs   []string `json:"participant_ids"`
		ConversationType string   `json:"conversation_type"`
	}{
		ParticipantIDs:   ids,
		ConversationType: "Group",
	}
	payload.Message.Text = text

	jsonStr, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	req, err := http.NewRequest("POST", "https://api.twitter.com/2/dm_conversations", bytes.NewBuffer(jsonStr))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	// set access token, required for non-public operations
	req.Header.Add("Authorization", "Bearer "+viper.GetString("AccessToken"))

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	return validateResponse(resp)
}

// ListTweets returns 100 of the most recent tweets for the given user in the past seven days
func ListTweets(username string) ([]store.Tweet, error) {
	requestURL := fmt.Sprintf(
		`%s/tweets/search/recent?query=%s&tweet.fields=%s`,
		viper.GetString("BASE_URL"),
		neturl.QueryEscape("from:"+username),
		strings.Join(tweetFields, ","),
	)

	result := struct {
		Data []store.Tweet `json:"data"`
	}{}
	if err := getJSON(requestURL, &result); err != nil {
		return nil, err
	}
	return result.Data, nil
}

func getJSON(requestURL string, result any) error {
	req, err := http.NewRequest(http.MethodGet, requestURL, nil)
	if err != nil {
		return err
	}
	req.Header.Add("Authorization", "Bearer "+viper.GetString("API_TOKEN"))
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if err := validateResponse(resp); err != nil {
		return err
	}

	return json.NewDecoder(resp.Body).Decode(result)
}

func validateResponse(resp *http.Response) error {
	if resp.StatusCode >= http.StatusOK && resp.StatusCode < http.StatusMultipleChoices {
		return nil
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, 1024))
	if err != nil {
		return fmt.Errorf("twitter API returned %s", resp.Status)
	}

	message := strings.TrimSpace(string(body))
	if message == "" {
		message = resp.Status
	}
	return fmt.Errorf("twitter API returned %s: %s", resp.Status, message)
}

// ListFollowing returns a list of following for the user with the given ID.
func ListFollowing(id string) ([]store.User, error) {
	requestURL := fmt.Sprintf("%s/users/%s/following?user.fields=%s", viper.GetString("BASE_URL"), neturl.PathEscape(id), strings.Join(userFields, ","))

	result := struct {
		Data []store.User `json:"data"`
	}{}
	if err := getJSON(requestURL, &result); err != nil {
		return nil, err
	}
	return result.Data, nil
}

// ListFollowers returns a list of followers for the user with the given ID.
func ListFollowers(id string) ([]store.User, error) {
	requestURL := fmt.Sprintf("%s/users/%s/followers?user.fields=%s", viper.GetString("BASE_URL"), neturl.PathEscape(id), strings.Join(userFields, ","))

	result := struct {
		Data []store.User `json:"data"`
	}{}
	if err := getJSON(requestURL, &result); err != nil {
		return nil, err
	}
	return result.Data, nil
}

// LookupUserByUsername returns the user with the given username
func LookupUserByUsername(username string) (*store.User, error) {
	// additional information added to the results
	requestURL := fmt.Sprintf("%s/users/by/username/%s?user.fields=%s", viper.GetString("BASE_URL"), neturl.PathEscape(username), strings.Join(userFields, ","))

	result := struct {
		Data store.User `json:"data"`
	}{}
	if err := getJSON(requestURL, &result); err != nil {
		return nil, err
	}
	return &result.Data, nil
}
