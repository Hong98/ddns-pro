package web

import "net/http"

func Logout(w http.ResponseWriter, r *http.Request) {
	clearSessionCookie(w, r)

	// 重定向用户到登录页面
	http.Redirect(w, r, "./login", http.StatusFound)
}
