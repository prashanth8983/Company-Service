package common

type StatusResponse struct {
	Msg   string `json:"msg"`
	Error bool   `json:"error"`
}

type HttpResponse struct {
	Payload interface{}    `json:"payload"`
	Status  StatusResponse `json:"status"`
}

type HttpErrorResponse struct {
	Error  string         `json:"error"`
	Status StatusResponse `json:"status"`
}

type ResponseError struct {
	Exception     error
	ExceptionName string
	SessionId     string
	UpdateStatus  bool
}

type Pagination struct {
	Page int64 `form:"page" binding:"required,min=1"`
	Size int64 `form:"size" binding:"required,min=1,max=100"`
}

type PaginationResponse struct {
	Page       int64 `json:"page"`
	Size       int64 `json:"size"`
	TotalPages int64 `json:"totalPages"`
	TotalItems int64 `json:"totalItems"`
}

func CalcPagination(page, size, total int64) *PaginationResponse {
	totalPages := total / size
	if total%size != 0 {
		totalPages++
	}

	return &PaginationResponse{
		Page:       page,
		Size:       size,
		TotalPages: totalPages,
		TotalItems: total,
	}
}
