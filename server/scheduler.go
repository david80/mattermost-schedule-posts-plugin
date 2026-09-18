package main

import (
	"fmt"
	"time"

	"github.com/mattermost/mattermost/server/public/model"
)

const schedulerInterval = 10 * time.Second

// Scheduler runs periodically to check and send due scheduled posts.
type Scheduler struct {
	plugin   *Plugin
	stopChan chan struct{}
}

func NewScheduler(p *Plugin) *Scheduler {
	return &Scheduler{
		plugin:   p,
		stopChan: make(chan struct{}),
	}
}

// Start launches the background ticker goroutine.
func (s *Scheduler) Start() {
	go func() {
		ticker := time.NewTicker(schedulerInterval)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				s.checkAndSendPosts()
			case <-s.stopChan:
				return
			}
		}
	}()
}

// Stop terminates the background ticker.
func (s *Scheduler) Stop() {
	close(s.stopChan)
}

// checkAndSendPosts retrieves posts whose scheduled time has passed and sends them.
func (s *Scheduler) checkAndSendPosts() {
	posts, err := s.plugin.store.GetAllActivePosts()
	if err != nil {
		s.plugin.API.LogError(fmt.Sprintf("Scheduler: failed to get active posts: %v", err))
		return
	}

	now := time.Now().Unix()

	for _, post := range posts {
		if post.ScheduledAt <= now {
			s.sendPost(post)
		}
	}
}

// sendPost delivers the scheduled post to its target channel or direct message.
func (s *Scheduler) sendPost(post *ScheduledPost) {
	var targetChannelID string

	switch post.TargetType {
	case TargetTypeChannel:
		targetChannelID = post.TargetID

	case TargetTypeDM:
		// TargetID is the recipient user ID.
		// Get or create DM channel between the creator and the target user.
		dmChannel, appErr := s.plugin.API.GetDirectChannel(post.CreatorID, post.TargetID)
		if appErr != nil {
			s.plugin.API.LogError(fmt.Sprintf("Failed to get DM channel between %s and %s: %v", post.CreatorID, post.TargetID, appErr))
			// If failed with creator, try getting DM channel between bot and target
			if s.plugin.botUserID != "" {
				dmChannel, appErr = s.plugin.API.GetDirectChannel(s.plugin.botUserID, post.TargetID)
				if appErr != nil {
					s.plugin.API.LogError(fmt.Sprintf("Failed to get Bot DM channel for target %s: %v", post.TargetID, appErr))
					return
				}
			} else {
				return
			}
		}
		targetChannelID = dmChannel.Id

	default:
		s.plugin.API.LogError(fmt.Sprintf("Unknown target type: %s for post %s", post.TargetType, post.ID))
		_ = s.plugin.store.DeletePost(post.ID)
		return
	}

	// Prepare the post message
	i18n := s.plugin.getI18n(post.CreatorID)
	// Prefix with indicator that this is a scheduled post (separated by double newline for markdown rendering)
	formattedMessage := fmt.Sprintf("%s\n\n%s", i18n.ScheduledPostHeader(""), post.Message)

	msgPost := &model.Post{
		ChannelId: targetChannelID,
		UserId:    post.CreatorID,
		Message:   formattedMessage,
	}

	createdPost, appErr := s.plugin.API.CreatePost(msgPost)
	if appErr != nil {
		s.plugin.API.LogWarn(fmt.Sprintf("Failed to create post with creator ID %s, falling back to bot user: %v", post.CreatorID, appErr))
		// Fallback: send as Bot user if creator lacks direct posting permission
		if s.plugin.botUserID != "" {
			msgPost.UserId = s.plugin.botUserID
			msgPost.Message = fmt.Sprintf("%s\n\n%s", i18n.ScheduledPostHeader(post.CreatorUsername), post.Message)
			createdPost, appErr = s.plugin.API.CreatePost(msgPost)
		}
	}

	if appErr != nil {
		s.plugin.API.LogError(fmt.Sprintf("Failed to send scheduled post %s: %v", post.ID, appErr))
		return
	}

	if createdPost != nil {
		s.plugin.API.LogInfo(fmt.Sprintf("Successfully sent scheduled post %s to channel %s", post.ID, targetChannelID))
	}

	// Remove from store after successful dispatch
	if err := s.plugin.store.DeletePost(post.ID); err != nil {
		s.plugin.API.LogError(fmt.Sprintf("Failed to delete sent post %s from store: %v", post.ID, err))
	}
}
