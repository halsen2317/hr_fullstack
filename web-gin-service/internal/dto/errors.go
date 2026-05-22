package dto

const (
	CodeSuccess     = 0
	CodeParamError  = 401
	CodeNotLogin    = 402
	CodeNoPerm      = 403
	CodeSystemError = 500
)

var CodeMsg = map[int]string{
	CodeSuccess:     "success",
	CodeParamError:  "参数错误",
	CodeNotLogin:    "未登录",
	CodeNoPerm:      "无权限",
	CodeSystemError: "系统错误",
}
