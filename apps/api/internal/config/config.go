// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.1

package config

import "github.com/zeromicro/go-zero/rest"

type Config struct {
	rest.RestConf
	Database DatabaseConf `json:",optional"`
	Auth     AuthConf     `json:",optional"`
	Adapters AdapterConf  `json:",optional"`
}

type DatabaseConf struct {
	DataSource string `json:",optional"`
}

type AuthConf struct {
	Enabled            bool     `json:",optional"`
	AllowedDomain      string   `json:",default=clare.ai"`
	SessionCookieName  string   `json:",default=cc_session"`
	SessionTTLHours    int      `json:",default=24"`
	CookieSecure       bool     `json:",default=true"`
	RedirectURL        string   `json:",optional"`
	AppRedirectURL     string   `json:",optional"`
	GoogleClientID     string   `json:",optional"`
	GoogleClientSecret string   `json:",optional"`
	GoogleScopes       []string `json:",optional"`
}

type AdapterConf struct {
	Enabled bool   `json:",optional"`
	NFSRoot string `json:",optional"`
}
