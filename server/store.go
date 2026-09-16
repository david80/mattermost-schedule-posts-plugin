package main

import (
	"encoding/json"
	"fmt"
	"sync"

	"github.com/pkg/errors"
)

const (
	kvPrefixPost = "sched_post_"
	kvIndexKey   = "sched_posts_index"
)

// Store handles persistence of scheduled posts via Mattermost KV Store.
type Store struct {
	plugin *Plugin
	mu     sync.Mutex
}

func NewStore(p *Plugin) *Store {
	return &Store{
		plugin: p,
	}
}

// getIndex retrieves the list of active scheduled post IDs.
func (s *Store) getIndex() ([]string, error) {
	data, appErr := s.plugin.API.KVGet(kvIndexKey)
	if appErr != nil {
		return nil, errors.Wrap(appErr, "failed to get scheduled post index")
	}
	if len(data) == 0 {
		return []string{}, nil
	}

	var ids []string
	if err := json.Unmarshal(data, &ids); err != nil {
		return nil, errors.Wrap(err, "failed to unmarshal scheduled post index")
	}
	return ids, nil
}

// saveIndex saves the list of active scheduled post IDs.
func (s *Store) saveIndex(ids []string) error {
	data, err := json.Marshal(ids)
	if err != nil {
		return errors.Wrap(err, "failed to marshal index")
	}
	if appErr := s.plugin.API.KVSet(kvIndexKey, data); appErr != nil {
		return errors.Wrap(appErr, "failed to save index to KV store")
	}
	return nil
}

// SavePost stores a new scheduled post and adds its ID to the index.
func (s *Store) SavePost(post *ScheduledPost) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	data, err := json.Marshal(post)
	if err != nil {
		return errors.Wrap(err, "failed to marshal post")
	}

	key := kvPrefixPost + post.ID
	if appErr := s.plugin.API.KVSet(key, data); appErr != nil {
		return errors.Wrap(appErr, "failed to save post to KV store")
	}

	ids, err := s.getIndex()
	if err != nil {
		return err
	}

	// Add ID if not already present
	exists := false
	for _, id := range ids {
		if id == post.ID {
			exists = true
			break
		}
	}
	if !exists {
		ids = append(ids, post.ID)
		if err := s.saveIndex(ids); err != nil {
			return err
		}
	}

	return nil
}

// GetPost retrieves a single scheduled post by its ID.
func (s *Store) GetPost(id string) (*ScheduledPost, error) {
	key := kvPrefixPost + id
	data, appErr := s.plugin.API.KVGet(key)
	if appErr != nil {
		return nil, errors.Wrap(appErr, "failed to get post from KV store")
	}
	if len(data) == 0 {
		return nil, nil
	}

	var post ScheduledPost
	if err := json.Unmarshal(data, &post); err != nil {
		return nil, errors.Wrap(err, "failed to unmarshal post")
	}
	return &post, nil
}

// DeletePost removes a post and its ID from the index.
func (s *Store) DeletePost(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	key := kvPrefixPost + id
	if appErr := s.plugin.API.KVDelete(key); appErr != nil {
		return errors.Wrap(appErr, "failed to delete post from KV store")
	}

	ids, err := s.getIndex()
	if err != nil {
		return err
	}

	newIDs := make([]string, 0, len(ids))
	for _, curID := range ids {
		if curID != id {
			newIDs = append(newIDs, curID)
		}
	}

	return s.saveIndex(newIDs)
}

// GetAllActivePosts retrieves all active scheduled posts.
func (s *Store) GetAllActivePosts() ([]*ScheduledPost, error) {
	ids, err := s.getIndex()
	if err != nil {
		return nil, err
	}

	var posts []*ScheduledPost
	for _, id := range ids {
		post, err := s.GetPost(id)
		if err != nil {
			s.plugin.API.LogWarn(fmt.Sprintf("Failed to get post %s: %v", id, err))
			continue
		}
		if post != nil {
			posts = append(posts, post)
		}
	}
	return posts, nil
}

// GetPostsByUser retrieves all active scheduled posts created by a specific user.
func (s *Store) GetPostsByUser(userID string) ([]*ScheduledPost, error) {
	allPosts, err := s.GetAllActivePosts()
	if err != nil {
		return nil, err
	}

	var userPosts []*ScheduledPost
	for _, p := range allPosts {
		if p.CreatorID == userID {
			userPosts = append(userPosts, p)
		}
	}
	return userPosts, nil
}
