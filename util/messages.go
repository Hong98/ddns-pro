package util

import (
	"log"
	"strings"
	"sync"

	"golang.org/x/text/language"
	"golang.org/x/text/message"
)

var (
	logMu      sync.RWMutex
	logLang    = language.Vietnamese
	logPrinter = message.NewPrinter(logLang)
)

func init() {

	message.SetString(language.English, "可使用 .\\ddns-pro.exe -s install 安装服务运行", "You can use '.\\ddns-pro.exe -s install' to install service")
	message.SetString(language.English, "可使用 sudo ./ddns-pro -s install 安装服务运行", "You can use 'sudo ./ddns-pro -s install' to install service")
	message.SetString(language.English, "监听 %s", "Listening on %s")
	message.SetString(language.English, "配置文件已保存在: %s", "Config file has been saved to: %s")

	message.SetString(language.English, "你的IP %s 没有变化, 域名 %s", "Your IP %s has not changed! Domain: %s")
	message.SetString(language.English, "DNS 记录没有变化, 域名 %s", "DNS record has not changed! Domain: %s")
	message.SetString(language.English, "Cloudflare 代理状态发生变化: %v -> %v! 域名 %s", "Cloudflare proxy status changed: %v -> %v! Domain: %s")
	message.SetString(language.English, "新增域名解析 %s 成功! IP: %s", "Added domain %s successfully! IP: %s")
	message.SetString(language.English, "新增域名解析 %s 失败! 异常信息: %s", "Failed to add domain %s! Result: %s")

	message.SetString(language.English, "更新域名解析 %s 成功! IP: %s", "Updated domain %s successfully! IP: %s")
	message.SetString(language.English, "更新域名解析 %s 失败! 异常信息: %s", "Failed to update domain %s! Result: %s")
	message.SetString(language.English, "删除域名解析 %s (%s) 成功", "Deleted DNS record %s (%s) successfully")
	message.SetString(language.English, "删除域名解析 %s (%s) 失败! 异常信息: %s", "Failed to delete DNS record %s (%s)! Result: %s")

	message.SetString(language.English, "你的IPv4未变化, 未触发 %s 请求", "Your IPv4 has not changed, %s request has not been triggered")
	message.SetString(language.English, "你的IPv6未变化, 未触发 %s 请求", "Your IPv6 has not changed, %s request has not been triggered")
	message.SetString(language.English, "Namecheap 不支持更新 IPv6", "Namecheap does not support IPv6")

	message.SetString(language.English, "dynadot仅支持单域名配置, 多个域名请添加更多配置", "dynadot only supports single domain configuration, please add more configurations")

	// http_util
	message.SetString(language.English, "异常信息: %s", "Exception: %s")
	message.SetString(language.English, "查询域名信息发生异常! %s", "Failed to query domain info! %s")
	message.SetString(language.English, "返回内容: %s ,返回状态码: %d", "Response body: %s, Response status code: %d")
	message.SetString(language.English, "通过接口获取IPv4失败! 接口地址: %s", "Failed to get IPv4 from %s")
	message.SetString(language.English, "通过接口获取IPv6失败! 接口地址: %s", "Failed to get IPv6 from %s")
	message.SetString(language.English, "将不会触发Webhook, 仅在第 3 次失败时触发一次Webhook, 当前失败次数：%d", "Webhook will not be triggered, only trigger once when the third failure, current failure times: %d")
	message.SetString(language.English, "在DNS服务商中未找到根域名: %s", "Root domain not found in DNS provider: %s")

	// webhook
	message.SetString(language.English, "Webhook配置中的URL不正确", "Webhook URL is incorrect")
	message.SetString(language.English, "Webhook中的 RequestBody JSON 无效", "Webhook RequestBody JSON is invalid")
	message.SetString(language.English, "Webhook调用成功! 返回数据：%s", "Successfully called Webhook! Response body: %s")
	message.SetString(language.English, "Webhook调用失败! 异常信息：%s", "Failed to call Webhook! Exception: %s")
	message.SetString(language.English, "Webhook Header不正确: %s", "Webhook header is invalid: %s")
	message.SetString(language.English, "请输入Webhook的URL", "Please enter the Webhook URL")

	// callback
	message.SetString(language.English, "Callback的URL不正确", "Callback URL is incorrect")
	message.SetString(language.English, "Callback调用成功, 域名: %s, IP: %s, 返回数据: %s", "Successfully called Callback! Domain: %s, IP: %s, Response body: %s")
	message.SetString(language.English, "Callback调用失败, 异常信息: %s", "Failed to call Callback! Exception: %s")

	// save
	message.SetString(language.English, "必须输入用户名/密码", "Username/Password is required")
	message.SetString(language.English, "密码不安全！尝试使用更复杂的密码", "Password is not secure! Try using a more complex password")
	message.SetString(language.English, "数据解析失败, 请刷新页面重试", "Data parsing failed, please refresh the page and try again")
	message.SetString(language.English, "第 %s 个配置未填写域名", "The %s config does not fill in the domain")

	// config
	message.SetString(language.English, "从网卡获得IPv4失败", "Failed to get IPv4 from network card")
	message.SetString(language.English, "从网卡中获得IPv4失败! 网卡名: %s", "Failed to get IPv4 from network card! Network card name: %s")
	message.SetString(language.English, "获取IPv4结果失败! 接口: %s ,返回值: %s", "Failed to get IPv4 result! Interface: %s ,Result: %s")
	message.SetString(language.English, "获取%s结果失败! 未能成功执行命令：%s, 错误：%q, 退出状态码：%s", "Failed to get %s result! Command: %s, Error: %q, Exit status code: %s")
	message.SetString(language.English, "获取%s结果失败! 命令: %s, 标准输出: %q", "Failed to get %s result! Command: %s, Stdout: %q")
	message.SetString(language.English, "从网卡获得IPv6失败", "Failed to get IPv6 from network card")
	message.SetString(language.English, "从网卡中获得IPv6失败! 网卡名: %s", "Failed to get IPv6 from network card! Network card name: %s")
	message.SetString(language.English, "获取IPv6结果失败! 接口: %s ,返回值: %s", "Failed to get IPv6 result! Interface: %s ,Result: %s")
	message.SetString(language.English, "未找到第 %d 个IPv6地址! 将使用第一个IPv6地址", "%dth IPv6 address not found! Will use the first IPv6 address")
	message.SetString(language.English, "IPv6匹配表达式 %s 不正确! 最小从1开始", "IPv6 match expression %s is incorrect! Minimum start from 1")
	message.SetString(language.English, "IPv6将使用正则表达式 %s 进行匹配", "IPv6 will use regular expression %s for matching")
	message.SetString(language.English, "匹配成功! 匹配到地址: %s", "Matched successfully! Matched address: %s")
	message.SetString(language.English, "没有匹配到任何一个IPv6地址, 将使用第一个地址", "No IPv6 address matched, will use the first address")
	message.SetString(language.English, "未能获取IPv4地址, 将不会更新", "Failed to get IPv4 address, will not update")
	message.SetString(language.English, "未能获取IPv6地址, 将不会更新", "Failed to get IPv6 address, will not update")
	message.SetString(language.English, "已禁用通过系统命令获取IP", "Executing system commands to get IP is disabled")
	message.SetString(language.English, "请输入两步验证码", "Please enter the two-factor authentication code")
	message.SetString(language.English, "两步验证码无效或已使用", "Invalid or already used two-factor authentication code")
	message.SetString(language.English, "已重置两步验证! 请重启ddns-pro", "Two-factor authentication has been reset! Please restart ddns-pro")
	message.SetString(language.English, "两步验证已开启, 请先禁用后再重新设置", "Two-factor authentication is already enabled; disable it first before re-enrolling")
	message.SetString(language.English, "邮箱格式不正确", "Invalid email address format")
	message.SetString(language.English, "SMTP 服务器或端口配置不正确", "Invalid SMTP server host or port")
	message.SetString(language.English, "未配置恢复邮箱或 SMTP 服务", "Recovery email or SMTP server is not configured")
	message.SetString(language.English, "请等待 %d 秒后再重新发送恢复验证码", "Please wait %d seconds before requesting another recovery code")
	message.SetString(language.English, "恢复验证码已发送至 %s", "Recovery verification code sent to %s")
	message.SetString(language.English, "恢复验证码无效或已过期", "Recovery code is invalid or expired")
	message.SetString(language.English, "测试邮件发送成功", "Test email sent successfully")
	message.SetString(language.English, "发送邮件失败: %s", "Failed to send email: %s")
	message.SetString(language.English, "未找到当前会话", "Current session not found")
	message.SetString(language.English, "两步验证未启用", "Two-factor authentication is not enabled")
	message.SetString(language.English, "配置数量超出限制", "Configuration count limit exceeded")
	message.SetString(language.English, "未找到配置文件", "Configuration file not found")

	// domains
	message.SetString(language.English, "域名: %s 不正确", "The domain %s is incorrect")
	message.SetString(language.English, "域名: %s 解析失败", "The domain %s resolution failed")
	message.SetString(language.English, "域名 %s 解析未找到，且因添加了参数 %s=%s 导致无法创建。本次更新已被忽略", "DNS resolution for domain %s was not found, and the creation failed due to the added parameter %s=%s. This update has been ignored.")
	message.SetString(language.English, "IPv6未改变, 将等待 %d 次后与DNS服务商进行比对", "IPv6 has not changed, will wait %d times to compare with DNS provider")
	message.SetString(language.English, "IPv4未改变, 将等待 %d 次后与DNS服务商进行比对", "IPv4 has not changed, will wait %d times to compare with DNS provider")

	message.SetString(language.English, "本机DNS异常! 将默认使用 %s, 可参考文档通过 -dns 自定义 DNS 服务器", "Local DNS exception! Will use %s by default, you can use -dns to customize DNS server")
	message.SetString(language.English, "等待网络连接: %s", "Waiting for network connection: %s")
	message.SetString(language.English, "%s 后重试...", "Retry after %s")
	message.SetString(language.English, "网络已连接", "The network is connected")

	// main
	message.SetString(language.English, "监听端口发生异常, 请检查端口是否被占用! %s", "Port listening failed, please check if the port is occupied! %s")
	message.SetString(language.English, "ddns-pro 服务卸载成功", "ddns-pro service uninstalled successfully")
	message.SetString(language.English, "ddns-pro 服务卸载失败, 异常信息: %s", "ddns-pro service uninstallation failed, Exception: %s")
	message.SetString(language.English, "安装 ddns-pro 服务成功! 请打开浏览器并进行配置", "Installed ddns-pro service successfully! Please open the browser and configure it")
	message.SetString(language.English, "安装 ddns-pro 服务失败, 异常信息: %s", "Failed to install ddns-pro service, Exception: %s")
	message.SetString(language.English, "ddns-pro 服务已安装, 无需再次安装", "ddns-pro service has been installed, no need to install again")
	message.SetString(language.English, "重启 ddns-pro 服务成功", "Restarted ddns-pro service successfully")
	message.SetString(language.English, "启动 ddns-pro 服务成功", "Started ddns-pro service successfully")
	message.SetString(language.English, "ddns-pro 服务未安装, 请先安装服务", "ddns-pro service is not installed, please install the service first")

	// webhook通知
	message.SetString(language.English, "未改变", "unchanged")
	message.SetString(language.English, "失败", "failed")
	message.SetString(language.English, "成功", "success")

	// Login
	message.SetString(language.English, "%q 配置文件为空, 超过3小时禁止从公网访问", "%q configuration file is empty, public network access is prohibited for more than 3 hours")
	message.SetString(language.English, "%q 被禁止从公网访问", "%q is prohibited from accessing the public network")
	message.SetString(language.English, "%q 帐号密码不正确", "%q username or password is incorrect")
	message.SetString(language.English, "%q 登录成功", "%q logged in successfully")
	message.SetString(language.English, "用户名或密码错误", "Username or password is incorrect")
	message.SetString(language.English, "登录失败次数过多，请稍后再试", "Too many login failures, please try again later")
	message.SetString(language.English, "用户名 %s 的密码已重置成功! 请重启ddns-pro", "The password of username %s has been reset successfully! Please restart ddns-pro")
	message.SetString(language.English, "需在 %s 之前完成用户名密码设置,请重启ddns-pro", "Need to complete the username and password setting before %s, please restart ddns-pro")
	message.SetString(language.English, "配置文件 %s 不存在, 可通过-c指定配置文件", "Config file %s does not exist, you can specify the configuration file through -c")

	// 新增 DNS 提供商相关日志
	message.SetString(language.English, "查询域名 %s 信息发生异常! %v", "Failed to query domain %s info! %v")
	message.SetString(language.English, "在DNS服务商中未找到域名: %s", "Domain not found in DNS provider: %s")
	message.SetString(language.English, "IP %s 没有变化，域名 %s", "IP %s has not changed, domain %s")
	message.SetString(language.English, "登录成功", "Logged in successfully")

	// Vietnamese translations
	message.SetString(language.Vietnamese, "可使用 .\\ddns-pro.exe -s install 安装服务运行", "Có thể chạy '.\\ddns-pro.exe -s install' để cài đặt dịch vụ hệ thống")
	message.SetString(language.Vietnamese, "可使用 sudo ./ddns-pro -s install 安装服务运行", "Có thể chạy 'sudo ./ddns-pro -s install' để cài đặt dịch vụ hệ thống")
	message.SetString(language.Vietnamese, "监听 %s", "Đang lắng nghe tại %s")
	message.SetString(language.Vietnamese, "配置文件已保存在: %s", "Tệp cấu hình đã được lưu tại: %s")

	message.SetString(language.Vietnamese, "你的IP %s 没有变化, 域名 %s", "Địa chỉ IP %s không thay đổi, tên miền %s")
	message.SetString(language.Vietnamese, "DNS 记录没有变化, 域名 %s", "Bản ghi DNS không thay đổi, tên miền %s")
	message.SetString(language.Vietnamese, "Cloudflare 代理状态发生变化: %v -> %v! 域名 %s", "Trạng thái Proxy Cloudflare thay đổi: %v -> %v! Tên miền %s")
	message.SetString(language.Vietnamese, "新增域名解析 %s 成功! IP: %s", "Thêm bản ghi DNS %s thành công! IP: %s")
	message.SetString(language.Vietnamese, "新增域名解析 %s 失败! 异常信息: %s", "Thêm bản ghi DNS %s thất bại! Chi tiết: %s")

	message.SetString(language.Vietnamese, "更新域名解析 %s 成功! IP: %s", "Cập nhật bản ghi DNS %s thành công! IP: %s")
	message.SetString(language.Vietnamese, "更新域名解析 %s 失败! 异常信息: %s", "Cập nhật bản ghi DNS %s thất bại! Chi tiết: %s")
	message.SetString(language.Vietnamese, "删除域名解析 %s (%s) 成功", "Đã xóa bản ghi DNS %s (%s) thành công")
	message.SetString(language.Vietnamese, "删除域名解析 %s (%s) 失败! 异常信息: %s", "Xóa bản ghi DNS %s (%s) thất bại! Chi tiết: %s")

	message.SetString(language.Vietnamese, "你的IPv4未变化, 未触发 %s 请求", "Địa chỉ IPv4 không thay đổi, không gửi yêu cầu %s")
	message.SetString(language.Vietnamese, "你的IPv6未变化, 未触发 %s 请求", "Địa chỉ IPv6 không thay đổi, không gửi yêu cầu %s")
	message.SetString(language.Vietnamese, "Namecheap 不支持更新 IPv6", "Namecheap không hỗ trợ cập nhật IPv6")

	message.SetString(language.Vietnamese, "dynadot仅支持单域名配置, 多个域名请添加更多配置", "Dynadot chỉ hỗ trợ cấu hình đơn tên miền, vui lòng thêm cấu hình riêng cho các tên miền khác")

	// http_util
	message.SetString(language.Vietnamese, "异常信息: %s", "Lỗi hệ thống: %s")
	message.SetString(language.Vietnamese, "查询域名信息发生异常! %s", "Truy vấn thông tin tên miền thất bại! %s")
	message.SetString(language.Vietnamese, "返回内容: %s ,返回状态码: %d", "Nội dung phản hồi: %s, mã trạng thái HTTP: %d")
	message.SetString(language.Vietnamese, "通过接口获取IPv4失败! 接口地址: %s", "Lấy IPv4 qua API thất bại! Địa chỉ API: %s")
	message.SetString(language.Vietnamese, "通过接口获取IPv6失败! 接口地址: %s", "Lấy IPv6 qua API thất bại! Địa chỉ API: %s")
	message.SetString(language.Vietnamese, "将不会触发Webhook, 仅在第 3 次失败时触发一次Webhook, 当前失败次数：%d", "Không kích hoạt Webhook, chỉ gửi cảnh báo 1 lần khi thất bại lần thứ 3. Số lần thất bại hiện tại: %d")
	message.SetString(language.Vietnamese, "在DNS服务商中未找到根域名: %s", "Không tìm thấy tên miền gốc trên nhà cung cấp DNS: %s")

	// webhook
	message.SetString(language.Vietnamese, "Webhook配置中的URL不正确", "URL trong cấu hình Webhook không hợp lệ")
	message.SetString(language.Vietnamese, "Webhook中的 RequestBody JSON 无效", "RequestBody JSON trong Webhook không hợp lệ")
	message.SetString(language.Vietnamese, "Webhook调用成功! 返回数据：%s", "Gửi Webhook thành công! Phản hồi: %s")
	message.SetString(language.Vietnamese, "Webhook调用失败! 异常信息：%s", "Gửi Webhook thất bại! Chi tiết: %s")
	message.SetString(language.Vietnamese, "Webhook Header不正确: %s", "Webhook Header không hợp lệ: %s")
	message.SetString(language.Vietnamese, "请输入Webhook的URL", "Vui lòng nhập URL của Webhook")

	// callback
	message.SetString(language.Vietnamese, "Callback的URL不正确", "URL của Callback không hợp lệ")
	message.SetString(language.Vietnamese, "Callback调用成功, 域名: %s, IP: %s, 返回数据: %s", "Gửi Callback thành công, tên miền: %s, IP: %s, phản hồi: %s")
	message.SetString(language.Vietnamese, "Callback调用失败, 异常信息: %s", "Gửi Callback thất bại, chi tiết: %s")

	// save
	message.SetString(language.Vietnamese, "必须输入用户名/密码", "Bắt buộc nhập tên đăng nhập và mật khẩu")
	message.SetString(language.Vietnamese, "密码不安全！尝试使用更复杂的密码", "Mật khẩu chưa đủ mạnh, vui lòng sử dụng mật khẩu phức tạp hơn")
	message.SetString(language.Vietnamese, "数据解析失败, 请刷新页面重试", "Phân tích dữ liệu thất bại, vui lòng tải lại trang và thử lại")
	message.SetString(language.Vietnamese, "第 %s 个配置未填写域名", "Cấu hình thứ %s chưa nhập tên miền")

	// config
	message.SetString(language.Vietnamese, "从网卡获得IPv4失败", "Không thể lấy địa chỉ IPv4 từ card mạng")
	message.SetString(language.Vietnamese, "从网卡中获得IPv4失败! 网卡名: %s", "Không thể lấy địa chỉ IPv4 từ card mạng! Tên card mạng: %s")
	message.SetString(language.Vietnamese, "获取IPv4结果失败! 接口: %s ,返回值: %s", "Lấy kết quả IPv4 thất bại! Interface: %s, giá trị trả về: %s")
	message.SetString(language.Vietnamese, "获取%s结果失败! 未能成功执行命令：%s, 错误：%q, 退出状态码：%s", "Lấy kết quả %s thất bại! Thực thi lệnh không thành công: %s, lỗi: %q, mã thoát: %s")
	message.SetString(language.Vietnamese, "获取%s结果失败! 命令: %s, 标准输出: %q", "Lấy kết quả %s thất bại! Lệnh: %s, đầu ra chuẩn: %q")
	message.SetString(language.Vietnamese, "从网卡获得IPv6失败", "Không thể lấy địa chỉ IPv6 từ card mạng")
	message.SetString(language.Vietnamese, "从网卡中获得IPv6失败! 网卡名: %s", "Không thể lấy địa chỉ IPv6 từ card mạng! Tên card mạng: %s")
	message.SetString(language.Vietnamese, "获取IPv6结果失败! 接口: %s ,返回值: %s", "Lấy kết quả IPv6 thất bại! Interface: %s, giá trị trả về: %s")
	message.SetString(language.Vietnamese, "未找到第 %d 个IPv6地址! 将使用第一个IPv6地址", "Không tìm thấy địa chỉ IPv6 thứ %d, hệ thống sẽ sử dụng địa chỉ IPv6 đầu tiên")
	message.SetString(language.Vietnamese, "IPv6匹配表达式 %s 不正确! 最小从1开始", "Biểu thức khớp IPv6 %s không hợp lệ, chỉ số tối thiểu bắt đầu từ 1")
	message.SetString(language.Vietnamese, "IPv6将使用正则表达式 %s 进行匹配", "IPv6 sẽ sử dụng biểu thức chính quy %s để đối chiếu")
	message.SetString(language.Vietnamese, "匹配成功! 匹配到地址: %s", "Đối chiếu thành công! Địa chỉ khớp: %s")
	message.SetString(language.Vietnamese, "没有匹配到任何一个IPv6地址, 将使用第一个地址", "Không có địa chỉ IPv6 nào khớp biểu thức, hệ thống sẽ sử dụng địa chỉ đầu tiên")
	message.SetString(language.Vietnamese, "未能获取IPv4地址, 将不会更新", "Không thể lấy địa chỉ IPv4, bỏ qua cập nhật")
	message.SetString(language.Vietnamese, "未能获取IPv6地址, 将不会更新", "Không thể lấy địa chỉ IPv6, bỏ qua cập nhật")
	message.SetString(language.Vietnamese, "已禁用通过系统命令获取IP", "Tính năng lấy IP qua lệnh hệ thống đã bị vô hiệu hóa")
	message.SetString(language.Vietnamese, "请输入两步验证码", "Vui lòng nhập mã xác thực 2 yếu tố (2FA)")
	message.SetString(language.Vietnamese, "两步验证码无效或已使用", "Mã xác thực 2 yếu tố không hợp lệ hoặc đã được sử dụng")
	message.SetString(language.Vietnamese, "已重置两步验证! 请重启ddns-pro", "Đã đặt lại xác thực 2 yếu tố thành công! Vui lòng khởi động lại ddns-pro")
	message.SetString(language.Vietnamese, "两步验证已开启, 请先禁用后再重新设置", "Xác thực 2 yếu tố đang được bật, vui lòng tắt trước khi thiết lập lại")
	message.SetString(language.Vietnamese, "邮箱格式不正确", "Định dạng địa chỉ email không hợp lệ")
	message.SetString(language.Vietnamese, "SMTP 服务器或端口配置不正确", "Địa chỉ máy chủ hoặc cổng SMTP không hợp lệ")
	message.SetString(language.Vietnamese, "未配置恢复邮箱或 SMTP 服务", "Chưa cấu hình email khôi phục hoặc máy chủ SMTP")
	message.SetString(language.Vietnamese, "请等待 %d 秒后再重新发送恢复验证码", "Vui lòng đợi %d giây trước khi gửi lại mã khôi phục")
	message.SetString(language.Vietnamese, "恢复验证码已发送至 %s", "Đã gửi mã xác minh khôi phục 2FA tới %s")
	message.SetString(language.Vietnamese, "恢复验证码无效或已过期", "Mã khôi phục không hợp lệ hoặc đã hết hạn")
	message.SetString(language.Vietnamese, "测试邮件发送成功", "Đã gửi email thử nghiệm thành công")
	message.SetString(language.Vietnamese, "发送邮件失败: %s", "Gửi email thất bại: %s")

	// domains
	message.SetString(language.Vietnamese, "域名: %s 不正确", "Tên miền không hợp lệ: %s")
	message.SetString(language.Vietnamese, "域名: %s 解析失败", "Phân tích tên miền thất bại: %s")
	message.SetString(language.Vietnamese, "域名 %s 解析未找到，且因添加了参数 %s=%s 导致无法创建。本次更新已被忽略", "Không tìm thấy bản ghi DNS cho tên miền %s và không thể tạo mới do có tham số %s=%s. Lần cập nhật này đã được bỏ qua")
	message.SetString(language.Vietnamese, "IPv6未改变, 将等待 %d 次后与DNS服务商进行比对", "IPv6 không thay đổi, sẽ đối chiếu lại với nhà cung cấp DNS sau %d chu kỳ")
	message.SetString(language.Vietnamese, "IPv4未改变, 将等待 %d 次后与DNS服务商进行比对", "IPv4 không thay đổi, sẽ đối chiếu lại với nhà cung cấp DNS sau %d chu kỳ")

	message.SetString(language.Vietnamese, "本机DNS异常! 将默认使用 %s, 可参考文档通过 -dns 自定义 DNS 服务器", "DNS cục bộ gặp sự cố! Hệ thống sẽ dùng mặc định %s, có thể dùng tham số -dns để tùy chỉnh máy chủ DNS")
	message.SetString(language.Vietnamese, "等待网络连接: %s", "Đang chờ kết nối mạng: %s")
	message.SetString(language.Vietnamese, "%s 后重试...", "Thử lại sau %s...")
	message.SetString(language.Vietnamese, "网络已连接", "Kết nối mạng đã sẵn sàng")

	// main
	message.SetString(language.Vietnamese, "监听端口发生异常, 请检查端口是否被占用! %s", "Khởi tạo cổng lắng nghe thất bại, vui lòng kiểm tra cổng đang bị chiếm dụng! %s")
	message.SetString(language.Vietnamese, "ddns-pro 服务卸载成功", "Gỡ cài đặt dịch vụ ddns-pro thành công")
	message.SetString(language.Vietnamese, "ddns-pro 服务卸载失败, 异常信息: %s", "Gỡ cài đặt dịch vụ ddns-pro thất bại, chi tiết: %s")
	message.SetString(language.Vietnamese, "安装 ddns-pro 服务成功! 请打开浏览器并进行配置", "Cài đặt dịch vụ ddns-pro thành công! Vui lòng mở trình duyệt để thiết lập cấu hình")
	message.SetString(language.Vietnamese, "安装 ddns-pro 服务失败, 异常信息: %s", "Cài đặt dịch vụ ddns-pro thất bại, chi tiết: %s")
	message.SetString(language.Vietnamese, "ddns-pro 服务已安装, 无需再次安装", "Dịch vụ ddns-pro đã được cài đặt trước đó")
	message.SetString(language.Vietnamese, "重启 ddns-pro 服务成功", "Khởi động lại dịch vụ ddns-pro thành công")
	message.SetString(language.Vietnamese, "启动 ddns-pro 服务成功", "Khởi chạy dịch vụ ddns-pro thành công")
	message.SetString(language.Vietnamese, "ddns-pro 服务未安装, 请先安装服务", "Dịch vụ ddns-pro chưa được cài đặt, vui lòng cài đặt dịch vụ trước")

	// webhook通知
	message.SetString(language.Vietnamese, "未改变", "không thay đổi")
	message.SetString(language.Vietnamese, "失败", "thất bại")
	message.SetString(language.Vietnamese, "成功", "thành công")

	// Login
	message.SetString(language.Vietnamese, "%q 配置文件为空, 超过3小时禁止从公网访问", "%q tệp cấu hình trống, quá 3 giờ không cho phép truy cập từ mạng công cộng")
	message.SetString(language.Vietnamese, "%q 被禁止从公网访问", "%q bị chặn truy cập từ mạng công cộng")
	message.SetString(language.Vietnamese, "%q 帐号密码不正确", "%q thông tin đăng nhập không chính xác")
	message.SetString(language.Vietnamese, "%q 登录成功", "%q đăng nhập thành công")
	message.SetString(language.Vietnamese, "登录成功", "Đăng nhập thành công")
	message.SetString(language.Vietnamese, "用户名或密码错误", "Tên đăng nhập hoặc mật khẩu không chính xác")
	message.SetString(language.Vietnamese, "登录失败次数过多，请稍后再试", "Đăng nhập sai quá nhiều lần, vui lòng thử lại sau")
	message.SetString(language.Vietnamese, "用户名 %s 的密码已重置成功! 请重启ddns-pro", "Đã đặt lại mật khẩu cho tài khoản %s thành công! Vui lòng khởi động lại ddns-pro")
	message.SetString(language.Vietnamese, "需在 %s 之前完成用户名密码设置,请重启ddns-pro", "Cần hoàn tất thiết lập tên đăng nhập và mật khẩu trước %s, vui lòng khởi động lại ddns-pro")
	message.SetString(language.Vietnamese, "配置文件 %s 不存在, 可通过-c指定配置文件", "Tệp cấu hình %s không tồn tại, có thể chỉ định tệp cấu hình qua tham số -c")

	// 新增 DNS 提供商相关日志
	message.SetString(language.Vietnamese, "查询域名 %s 信息发生异常! %v", "Truy vấn thông tin tên miền %s thất bại! %v")
	message.SetString(language.Vietnamese, "在DNS服务商中未找到域名: %s", "Không tìm thấy tên miền trên nhà cung cấp DNS: %s")
	message.SetString(language.Vietnamese, "IP %s 没有变化，域名 %s", "Địa chỉ IP %s không thay đổi, tên miền %s")
	message.SetString(language.Vietnamese, "未找到当前会话", "Không tìm thấy phiên đăng nhập hiện tại")
	message.SetString(language.Vietnamese, "两步验证未启用", "Xác thực 2 yếu tố chưa được bật")
	message.SetString(language.Vietnamese, "配置数量超出限制", "Số lượng cấu hình vượt quá giới hạn cho phép")
	message.SetString(language.Vietnamese, "未找到配置文件", "Không tìm thấy tệp cấu hình")

}

func Log(key string, args ...interface{}) {
	log.Println(LogStr(key, args...))
}

func LogStr(key string, args ...interface{}) string {
	logMu.RLock()
	printer := logPrinter
	logMu.RUnlock()
	return printer.Sprintf(key, args...)
}

// NormalizeLang returns the canonical supported language tag ("vi", "en", or "zh"),
// defaulting to Vietnamese ("vi") when empty or unrecognized.
func NormalizeLang(lang string) string {
	lower := strings.ToLower(strings.TrimSpace(lang))
	switch {
	case strings.HasPrefix(lower, "zh"):
		return language.Chinese.String()
	case strings.HasPrefix(lower, "en"):
		return language.English.String()
	default:
		return language.Vietnamese.String()
	}
}

func InitLogLang(lang string) string {
	var newLang language.Tag
	switch NormalizeLang(lang) {
	case language.Chinese.String():
		newLang = language.Chinese
	case language.English.String():
		newLang = language.English
	default:
		newLang = language.Vietnamese
	}
	logMu.Lock()
	defer logMu.Unlock()
	if newLang != logLang {
		logLang = newLang
		logPrinter = message.NewPrinter(logLang)
	}
	return logLang.String()
}
