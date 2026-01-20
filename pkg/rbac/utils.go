package rbac

import (
	"fmt"
	"log"

	"github.com/google/uuid"
)

func UUIDPad(n int) uuid.UUID {
	if n < 1 || n > 281474976710655 { // 12 digits max
		log.Fatal("UUIDPad: number out of range, must be between 1 and 281474976710655")
	}
	uuidStr := fmt.Sprintf("00000000-0000-0000-0000-%012x", n)
	return uuid.MustParse(uuidStr)
}
