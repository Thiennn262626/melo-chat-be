package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Gender string

const (
	Male        Gender = "male"
	Female      Gender = "female"
	Transgender Gender = "transgender"
	Cisgender   Gender = "cisgender"
)

type UserModel struct {
	ID           primitive.ObjectID `bson:"_id,omitempty"`
	Username     string             `bson:"username"`
	Email        string             `bson:"email"`
	PasswordHash string             `bson:"passwordHash"`
	AvatarURL    string             `bson:"avatarUrl"`
	Status       string             `bson:"status"`
	Bio          string             `bson:"bio"`
	Gender       Gender             `bson:"gender"`
	DOB          *time.Time         `bson:"dob,omitempty"`
	LastLogin    time.Time          `bson:"lastLogin,omitempty"`
	CreatedAt    time.Time          `bson:"createdAt"`
	// for search
	UsernameNorm string `bson:"username_norm"`
	EmailNorm    string `bson:"email_norm"`
}

// Index gợi ý:
// users: { email: 1 } unique, { username: 1 }
