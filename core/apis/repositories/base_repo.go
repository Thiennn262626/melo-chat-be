// repositories/base_repo.go
package repositories

import "go.mongodb.org/mongo-driver/mongo"

const (
	collRooms       = "rooms"
	collMemberships = "memberships"
	collMessages    = "messages"
	collUsers       = "users"
)

type BaseMongoRepo struct {
	db *mongo.Database
}

func NewBaseMongoRepo(db *mongo.Database) BaseMongoRepo {
	return BaseMongoRepo{db: db}
}

func (r *BaseMongoRepo) rooms() *mongo.Collection       { return r.db.Collection(collRooms) }
func (r *BaseMongoRepo) memberships() *mongo.Collection { return r.db.Collection(collMemberships) }
func (r *BaseMongoRepo) messages() *mongo.Collection    { return r.db.Collection(collMessages) }
func (r *BaseMongoRepo) users() *mongo.Collection       { return r.db.Collection(collUsers) }
