package web

type ResultObj map[string]interface {
}

func NewResultObj(success bool) ResultObj {
	return ResultObj{}.Data("success", success)
}

func (r ResultObj) Message(message string) ResultObj {
	r["message"] = message
	return r
}

func (r ResultObj) Data(key string, val interface{}) ResultObj {
	r[key] = val
	return r
}

func (r ResultObj) GetMessage() string {
	if r["message"] == nil {
		return "no error"
	}
	return r["message"].(string)
}

func (r ResultObj) GetData(key string) interface{} {
	return r[key]
}

func (r ResultObj) Ptr() *ResultObj {
	return &r
}
