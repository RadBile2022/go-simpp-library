package entity

type ProxyRequestInfo struct {
	Authorization string `json:"-"`
	UserAgent     string `json:"user_agent"`
	RemoteIP      string `json:"remote_ip"`
	Endpoint      string `json:"endpoint"`
}
