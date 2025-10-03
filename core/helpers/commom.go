package helpers

import (
	"errors"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// =========== Helpers ===========

func Oid(hex string) (primitive.ObjectID, error) {
	if hex == "" {
		return primitive.NilObjectID, errors.New("empty id")
	}
	return primitive.ObjectIDFromHex(hex)
}

func Now() time.Time { return time.Now().UTC() }

func SnippetFrom(text string, isFile bool) string {
	if isFile {
		return "[file]"
	}
	t := strings.TrimSpace(text)
	if len(t) > 100 {
		t = t[:100]
	}
	return t
}

func DMKeyOf(a, b primitive.ObjectID) string {
	aa := a.Hex()
	bb := b.Hex()
	if aa < bb {
		return aa + "|" + bb
	}
	return bb + "|" + aa
}
