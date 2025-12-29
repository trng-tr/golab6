package services

import (
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/trng-tr/golab6/internal2/app/dtos/responses"
)

func generateUUID(str string) string {
	str1 := strings.ToUpper(str)[:3]
	str2 := uuid.NewString()[:5]
	return fmt.Sprintf("%s-%s", str1, str2)
}

func getDateTime() string {
	return time.Now().Format("2006-01-02 15:04:05")
}

func getReturnMessage(id, status, msg string) *responses.ReturnMsg {
	return &responses.ReturnMsg{
		Id:      generateUUID(id),
		Status:  status,
		Msg:     msg,
		CreatAt: getDateTime(),
	}
}
