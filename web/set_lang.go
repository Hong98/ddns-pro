package web

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/Hong98/ddns-pro/config"
	"github.com/Hong98/ddns-pro/util"
)

func SetLang(writer http.ResponseWriter, request *http.Request) {
	conf, _ := config.GetConfigCached()

	var data struct {
		Lang string `json:"Lang"`
	}

	if err := json.NewDecoder(request.Body).Decode(&data); err != nil {
		returnError(writer, util.LogStr("数据解析失败, 请刷新页面重试"))
		return
	}

	lang := strings.TrimSpace(data.Lang)
	if lang == "" {
		lang = conf.Lang
	}

	conf.Lang = util.InitLogLang(lang)
	if err := conf.SaveConfig(); err != nil {
		returnError(writer, err.Error())
		return
	}

	writer.Header().Set("Content-Type", "application/json; charset=utf-8")
	byt, _ := json.Marshal(map[string]string{"result": "ok", "lang": conf.Lang})
	writer.Write(byt)
}
