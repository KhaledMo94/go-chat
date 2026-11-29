package redis

import "strconv"

const (
	// UserHeartbeatPrefix is prepended to a user id for heartbeat keys.
	UserHeartbeatPrefix = "user:heartbeat:"
)

// UserHeartbeatKey returns the Redis key for a user's heartbeat.
func UserHeartbeatKey(userID int64) string {
	return UserHeartbeatPrefix + strconv.FormatInt(userID, 10)
}
