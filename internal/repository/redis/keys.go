package redis

import "strconv"

const (
	// UserAppPresencePrefix is prepended to a user id for app-presence keys.
	UserAppPresencePrefix = "user:app-presence:"
	// UserConnectionServerPrefix is prepended to a user id for connection-owner keys.
	UserConnectionServerPrefix = "user:connection:server:"
	// ServerPubSubChannelPrefix is prepended to a server id for its Redis message channel.
	ServerPubSubChannelPrefix = "server:pubsub:"
	// ChatMembersPrefix is prepended to a chat id for its member set.
	ChatMembersPrefix = "chat:members:"
)

// UserAppPresenceKey returns the Redis key for a user's app-presence heartbeat.
func UserAppPresenceKey(userID int64) string {
	return UserAppPresencePrefix + strconv.FormatInt(userID, 10)
}

// UserConnectionServerKey returns the Redis key for a user's TCP connection owner.
func UserConnectionServerKey(userID int64) string {
	return UserConnectionServerPrefix + strconv.FormatInt(userID, 10)
}

// ServerPubSubChannel returns the Redis Pub/Sub channel assigned to a server.
func ServerPubSubChannel(serverID string) string {
	return ServerPubSubChannelPrefix + serverID
}

// ChatMembersKey returns the Redis key for a chat's authorized member IDs.
func ChatMembersKey(chatID int64) string {
	return ChatMembersPrefix + strconv.FormatInt(chatID, 10)
}
