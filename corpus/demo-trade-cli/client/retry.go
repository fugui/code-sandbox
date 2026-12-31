package client

import "time"

// BackoffDuration 计算第 attempt 次重试退避时间。
func BackoffDuration(attempt int) time.Duration {
	if attempt <= 0 {
		return 100 * time.Millisecond
	}
	return time.Duration(attempt) * 200 * time.Millisecond
}
