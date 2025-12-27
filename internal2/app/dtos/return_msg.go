package dtos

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
