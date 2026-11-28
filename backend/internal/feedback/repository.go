package feedback

import "context"

// FeedbackRepository adalah interface untuk menyimpan feedback ke database.
type FeedbackRepository interface {
	Save(ctx context.Context, f Feedback) error
}