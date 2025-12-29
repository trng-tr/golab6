package responses

import (
	"fmt"
)

type ReturnMsg struct {
	Id      string
	Status  string
	Msg     string
	CreatAt string
}

const (
	Success    string = "SUCCESS"
	FAIL       string = "FAIL"
	SuccessMsg string = "Operation successful"
	FailMsg    string = "Operation failed"
)

func (r ReturnMsg) String() string {
	return fmt.Sprintf(`Message : {
Id : %s,
Status : %s,
Msg : %s,
CreatAt : %s
}`, r.Id, r.Status, r.Msg, r.CreatAt)
}
