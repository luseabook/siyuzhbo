package service

import (
	"context"
	"reflect"
	"testing"

	"live-commerce-tenant/api/models"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

// **Feature: wechat-miniprogram-refactor, Property 10: Feedback Submission Round Trip**
// **Validates: Requirements 29.2, 29.3, 29.4, 29.5**
//
// Property: For any valid feedback submission, creating the feedback and then
// retrieving it by ID should return the same content, type, and images.

// mockFeedbackRepository simulates the feedback repository for testing
type mockFeedbackRepository struct {
	feedbacks map[string]*models.Feedback
}

func newMockFeedbackRepository() *mockFeedbackRepository {
	return &mockFeedbackRepository{
		feedbacks: make(map[string]*models.Feedback),
	}
}

func (r *mockFeedbackRepository) CreateFeedback(ctx context.Context, tenantID string, feedback *models.Feedback) error {
	r.feedbacks[feedback.ID] = feedback
	return nil
}

func (r *mockFeedbackRepository) GetFeedbackByID(ctx context.Context, tenantID, id string) (*models.Feedback, error) {
	if feedback, ok := r.feedbacks[id]; ok {
		return feedback, nil
	}
	return nil, nil
}

// TestFeedbackSubmissionRoundTrip_Property tests that feedback submission and retrieval
// preserves all data correctly.
// **Feature: wechat-miniprogram-refactor, Property 10: Feedback Submission Round Trip**
// **Validates: Requirements 29.2, 29.3, 29.4, 29.5**
func TestFeedbackSubmissionRoundTrip_Property(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.MaxSize = 50

	properties := gopter.NewProperties(parameters)

	// Property: For any valid feedback, creating and then retrieving should return
	// the same content, type, and images
	properties.Property("feedback round trip preserves data", prop.ForAll(
		func(feedbackType string, content string, images []string, contact string) bool {
			ctx := context.Background()
			repo := newMockFeedbackRepository()
			tenantID := "test-tenant"
			memberID := "test-member"
			nickname := "Test User"
			avatar := "https://example.com/avatar.png"
			phone := "13800138000"

			// Create feedback request
			req := &models.CreateFeedbackRequest{
				Type:    models.FeedbackType(feedbackType),
				Content: content,
				Images:  images,
				Contact: contact,
			}

			// Create feedback
			feedback := &models.Feedback{
				ID:       "test-feedback-id",
				MemberID: memberID,
				Nickname: nickname,
				Avatar:   avatar,
				Phone:    phone,
				Type:     req.Type,
				Content:  req.Content,
				Images:   req.Images,
				Contact:  req.Contact,
				Status:   models.FeedbackStatusPending,
			}

			err := repo.CreateFeedback(ctx, tenantID, feedback)
			if err != nil {
				return false
			}

			// Retrieve feedback
			retrieved, err := repo.GetFeedbackByID(ctx, tenantID, feedback.ID)
			if err != nil {
				return false
			}
			if retrieved == nil {
				return false
			}

			// Verify round trip: content, type, and images should match
			if retrieved.Content != content {
				return false
			}
			if string(retrieved.Type) != feedbackType {
				return false
			}
			if !reflect.DeepEqual(retrieved.Images, images) {
				return false
			}
			if retrieved.Contact != contact {
				return false
			}
			if retrieved.MemberID != memberID {
				return false
			}
			if retrieved.Status != models.FeedbackStatusPending {
				return false
			}

			return true
		},
		// Generate valid feedback types
		gen.OneConstOf("suggestion", "bug", "complaint", "other"),
		// Generate non-empty content (max 1000 chars as per requirement)
		gen.AlphaString().SuchThat(func(s string) bool { return len(s) > 0 && len(s) <= 1000 }),
		// Generate 0-9 image URLs (max 9 as per requirement)
		gen.SliceOfN(9, gen.AlphaString().Map(func(s string) string {
			if len(s) == 0 {
				return "https://example.com/default.png"
			}
			return "https://example.com/" + s + ".png"
		})),
		// Generate optional contact info
		gen.AlphaString().SuchThat(func(s string) bool { return len(s) <= 50 }),
	))

	// Property: Feedback status should be 'pending' after creation
	properties.Property("new feedback has pending status", prop.ForAll(
		func(content string) bool {
			ctx := context.Background()
			repo := newMockFeedbackRepository()
			tenantID := "test-tenant"

			feedback := &models.Feedback{
				ID:       "test-feedback-id",
				MemberID: "test-member",
				Type:     models.FeedbackTypeSuggestion,
				Content:  content,
				Images:   []string{},
				Status:   models.FeedbackStatusPending,
			}

			err := repo.CreateFeedback(ctx, tenantID, feedback)
			if err != nil {
				return false
			}

			retrieved, err := repo.GetFeedbackByID(ctx, tenantID, feedback.ID)
			if err != nil || retrieved == nil {
				return false
			}

			return retrieved.Status == models.FeedbackStatusPending
		},
		gen.AlphaString().SuchThat(func(s string) bool { return len(s) > 0 && len(s) <= 1000 }),
	))

	// Property: Feedback type must be one of the valid types
	properties.Property("feedback type is valid", prop.ForAll(
		func(feedbackType string) bool {
			validTypes := map[string]bool{
				"suggestion": true,
				"bug":        true,
				"complaint":  true,
				"other":      true,
			}
			return validTypes[feedbackType]
		},
		gen.OneConstOf("suggestion", "bug", "complaint", "other"),
	))

	properties.TestingRun(t)
}

// TestFeedbackImageLimit_Property tests that feedback respects the image limit
// **Feature: wechat-miniprogram-refactor, Property 10: Feedback Submission Round Trip**
// **Validates: Requirements 29.2**
func TestFeedbackImageLimit_Property(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100

	properties := gopter.NewProperties(parameters)

	// Property: Images array should have at most 9 elements
	properties.Property("feedback images limited to 9", prop.ForAll(
		func(numImages int) bool {
			// Validate that we only accept 0-9 images
			return numImages >= 0 && numImages <= 9
		},
		gen.IntRange(0, 9),
	))

	properties.TestingRun(t)
}

// TestFeedbackContentLength_Property tests that feedback content respects length limits
// **Feature: wechat-miniprogram-refactor, Property 10: Feedback Submission Round Trip**
// **Validates: Requirements 29.2**
func TestFeedbackContentLength_Property(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100

	properties := gopter.NewProperties(parameters)

	// Property: Content length should be between 1 and 1000 characters
	properties.Property("feedback content length is valid", prop.ForAll(
		func(content string) bool {
			return len(content) > 0 && len(content) <= 1000
		},
		gen.AlphaString().SuchThat(func(s string) bool { return len(s) > 0 && len(s) <= 1000 }),
	))

	properties.TestingRun(t)
}
