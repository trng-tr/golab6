package services

import (
	"fmt"
	"strings"

	"github.com/google/uuid"
)

func generateUUID(str string) string {
	str1 := strings.ToUpper(str)[:3]
	str2 := uuid.NewString()[:5]
	return fmt.Sprintf("%s-%s", str1, str2)
}
