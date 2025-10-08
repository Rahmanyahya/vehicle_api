package web 

type WebResponse struct {
	Message string     `json:"message"`
	Success bool      `json:"status"`
	Data   interface{} `json:"data"`
}