package persistence

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"

	"github.com/elastic/go-elasticsearch/v8"
	"github.com/elastic/go-elasticsearch/v8/esapi"
	log "github.com/sirupsen/logrus"
	"storee.com/e-commerce/internal/domain/model/identity"
)

type UserSearchRepository struct {
	client    *elasticsearch.Client
	indexName string
}

func NewUserSearchRepository(client *elasticsearch.Client, indexName string) identity.UserSearchRepository {
	return &UserSearchRepository{
		client:    client,
		indexName: indexName,
	}
}

// UserDocument represents the Elasticsearch document structure for a user
type UserDocument struct {
	UserID      string `json:"user_id"`
	Username    string `json:"username"`
	Email       string `json:"email"`
	FirstName   string `json:"first_name"`
	LastName    string `json:"last_name"`
	PhoneNumber string `json:"phone_number"`
	Enabled     bool   `json:"enabled"`
}

func (usr *UserSearchRepository) UserExists(ctx context.Context, username string) (bool, error) {
	// Search for the user by username
	query := map[string]interface{}{
		"query": map[string]interface{}{
			"term": map[string]interface{}{
				"username.keyword": username,
			},
		},
	}

	var buf bytes.Buffer
	if err := json.NewEncoder(&buf).Encode(query); err != nil {
		log.Errorf("error encoding query: %v", err)
		return false, fmt.Errorf("error encoding query: %w", err)
	}

	res, err := usr.client.Search(
		usr.client.Search.WithContext(ctx),
		usr.client.Search.WithIndex(usr.indexName),
		usr.client.Search.WithBody(&buf),
	)
	if err != nil {
		log.Errorf("error searching for user: %v", err)
		return false, fmt.Errorf("error searching for user: %w", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		log.Errorf("elasticsearch error response: %s", res.String())
		return false, fmt.Errorf("elasticsearch error: %s", res.Status())
	}

	var result map[string]interface{}
	if err := json.NewDecoder(res.Body).Decode(&result); err != nil {
		log.Errorf("error parsing response body: %v", err)
		return false, fmt.Errorf("error parsing response body: %w", err)
	}

	// Check if any hits were found
	hits := result["hits"].(map[string]interface{})
	total := hits["total"].(map[string]interface{})
	count := int(total["value"].(float64))

	return count > 0, nil
}

func (usr *UserSearchRepository) IndexUser(ctx context.Context, userID string, user *identity.User) error {
	doc := UserDocument{
		UserID:      userID,
		Username:    user.Username,
		Email:       user.UserInfo.Email,
		FirstName:   user.UserInfo.Name.FirstName,
		LastName:    user.UserInfo.Name.LastName,
		PhoneNumber: user.UserInfo.PhoneNumber,
		Enabled:     user.Managed.Enabled,
	}

	var buf bytes.Buffer
	if err := json.NewEncoder(&buf).Encode(doc); err != nil {
		log.Errorf("error encoding document: %v", err)
		return fmt.Errorf("error encoding document: %w", err)
	}

	req := esapi.IndexRequest{
		Index:      usr.indexName,
		DocumentID: userID,
		Body:       &buf,
		Refresh:    "true",
	}

	res, err := req.Do(ctx, usr.client)
	if err != nil {
		log.Errorf("error indexing document: %v", err)
		return fmt.Errorf("error indexing document: %w", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		log.Errorf("elasticsearch error response: %s", res.String())
		return fmt.Errorf("elasticsearch error: %s", res.Status())
	}

	log.Infof("successfully indexed user: user_id=%s, username=%s", userID, user.Username)
	return nil
}

func (usr *UserSearchRepository) SearchUserByUsername(ctx context.Context, username string) (*identity.User, error) {
	query := map[string]interface{}{
		"query": map[string]interface{}{
			"term": map[string]interface{}{
				"username.keyword": username,
			},
		},
	}

	var buf bytes.Buffer
	if err := json.NewEncoder(&buf).Encode(query); err != nil {
		log.Errorf("error encoding query: %v", err)
		return nil, fmt.Errorf("error encoding query: %w", err)
	}

	res, err := usr.client.Search(
		usr.client.Search.WithContext(ctx),
		usr.client.Search.WithIndex(usr.indexName),
		usr.client.Search.WithBody(&buf),
	)
	if err != nil {
		log.Errorf("error searching for user: %v", err)
		return nil, fmt.Errorf("error searching for user: %w", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		log.Errorf("elasticsearch error response: %s", res.String())
		return nil, fmt.Errorf("elasticsearch error: %s", res.Status())
	}

	var result map[string]interface{}
	if err := json.NewDecoder(res.Body).Decode(&result); err != nil {
		log.Errorf("error parsing response body: %v", err)
		return nil, fmt.Errorf("error parsing response body: %w", err)
	}

	// Check if any hits were found
	hits := result["hits"].(map[string]interface{})
	hitsArray := hits["hits"].([]interface{})

	if len(hitsArray) == 0 {
		return nil, nil // User not found
	}

	// Get the first hit
	firstHit := hitsArray[0].(map[string]interface{})
	source := firstHit["_source"].(map[string]interface{})

	// Map to domain User entity
	user := &identity.User{
		Username: source["username"].(string),
		UserInfo: identity.UserInfo{
			Email: source["email"].(string),
			Name: identity.FullName{
				FirstName: source["first_name"].(string),
				LastName:  source["last_name"].(string),
			},
			PhoneNumber: source["phone_number"].(string),
		},
		Managed: identity.NewManaged(source["enabled"].(bool), nil, nil),
	}

	return user, nil
}

func (usr *UserSearchRepository) DeleteUser(ctx context.Context, userID string) error {
	req := esapi.DeleteRequest{
		Index:      usr.indexName,
		DocumentID: userID,
		Refresh:    "true",
	}

	res, err := req.Do(ctx, usr.client)
	if err != nil {
		log.Errorf("error deleting document: %v", err)
		return fmt.Errorf("error deleting document: %w", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		log.Errorf("elasticsearch error response: %s", res.String())
		return fmt.Errorf("elasticsearch error: %s", res.Status())
	}

	log.Infof("successfully deleted user from ES: user_id=%s", userID)
	return nil
}
