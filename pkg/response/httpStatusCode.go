package response

const (
	ErrorCodeSuccess      = 20001 // success
	ErrorCodeParamInvalid = 20003
)

var msg = map[int]string{
	ErrorCodeSuccess:      "success",
	ErrorCodeParamInvalid: "Email is invalid",
}
