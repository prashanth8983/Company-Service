package exception

import (
	"company-service/pkg/dto/common"
)

func Throw(err error) (interface{}, *common.ResponseError) {
	return nil, &common.ResponseError{
		Exception:     err,
		ExceptionName: "DefaultServerException",
		SessionId:     "",
		UpdateStatus:  false,
	}
}

func ThrowCustom(exceptionName string, err error, sessionId string, updateStatus bool) (interface{}, *common.ResponseError) {
	return nil, &common.ResponseError{
		Exception:     err,
		ExceptionName: exceptionName,
		SessionId:     sessionId,
		UpdateStatus:  updateStatus,
	}
}
