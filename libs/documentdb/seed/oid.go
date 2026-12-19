package seed

import (
	"crypto/sha1"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// objectIDFromKey returns a stable 12-byte ObjectId from a logical key (for idempotent seeding).
func objectIDFromKey(parts ...string) primitive.ObjectID {
	h := sha1.New()
	for _, p := range parts {
		h.Write([]byte{0})
		h.Write([]byte(p))
	}
	sum := h.Sum(nil)
	var id [12]byte
	copy(id[:], sum[:12])
	return primitive.ObjectID(id)
}