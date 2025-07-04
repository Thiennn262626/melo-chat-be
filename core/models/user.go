package models

import "time"

// type User struct {
// 	ID       primitive.ObjectID `bson:"_id,omitempty" json:"id,omitempty"`
// 	Username string             `bson:"username" json:"username" binding:"required"`
// 	Password string             `bson:"password" json:"password,omitempty"`
// }

type UserModel struct {
	ID           string    `bson:"_id,omitempty"`
	Username     string    `bson:"username"`
	Email        string    `bson:"email"`
	PasswordHash string    `bson:"password_hash"`
	AvatarURL    string    `bson:"avatar_url"`
	Status       string    `bson:"status"`
	Bio          string    `bson:"bio"`
	Gender       string    `bson:"gender"`
	DOB          string    `bson:"dob"`
	LastLogin    time.Time `bson:"last_login"`
	CreatedAt    time.Time `bson:"created_at"`
}
