package domain

type DeveloperSummary struct {
	DeveloperID            string  `json:"developer_id" dynamodbav:"developer_id"`
	TotalCommits           int64   `json:"total_commits" dynamodbav:"total_commits"`
	TotalPullRequests      int64   `json:"total_pull_requests" dynamodbav:"total_pull_requests"`
	TotalReviewTimeMinutes float64 `json:"-" dynamodbav:"total_review_time_minutes"`
	ReviewTimeCount        int64   `json:"-" dynamodbav:"review_time_count"`
	AvgReviewTimeMinutes   float64 `json:"avg_review_time_minutes" dynamodbav:"-"`
	EventsProcessed        int64   `json:"events_processed" dynamodbav:"events_processed"`
	LastActivity           string  `json:"last_activity" dynamodbav:"last_activity"`
}

func (s *DeveloperSummary) ComputeAvgReviewTime() {
	if s.ReviewTimeCount > 0 {
		s.AvgReviewTimeMinutes = s.TotalReviewTimeMinutes / float64(s.ReviewTimeCount)
	}
}
