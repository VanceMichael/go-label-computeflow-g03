package outbox

func failureThreshold(policy RetryPolicy) int {
	if policy.MaxAttempts == 1 {
		return 100
	}
	return policy.MaxAttempts
}
