package ope_log

type ListReq struct {
	Page        int    `json:"page" form:"page" binding:"required"`
	PageSize    int    `json:"page_size" form:"page_size" binding:"required"`
	RelativeUri string `json:"relative_uri" form:"relative_uri" binding:"required"`
	FieldKey    string `json:"field_key" form:"field_key" binding:"required"`
	FiledValue  string `json:"filed_value" form:"filed_value" binding:"required"`
	System      string `json:"system" form:"system" binding:"required"`
}

type ViewReq struct {
	InfoId string `json:"info_id" form:"info_id" binding:"required"`
	System string `json:"system" form:"system" binding:"required"`
}

type AdminReq struct {
	Page         int    `json:"page" form:"page" binding:"required"`
	Limit        int    `json:"limit" form:"limit" binding:"required"`
	StartTimeStr string `json:"startTime" form:"startTime" `
	EndTimeStr   string `json:"endTime" form:"endTime" `
}
