# DDNS-PRO

[![Go version](https://img.shields.io/github/go-mod/go-version/Hong98/ddns-pro)](https://github.com/Hong98/ddns-pro/blob/main/go.mod) [![](https://img.shields.io/docker/image-size/hong9x/ddns-pro)](https://hub.docker.com/r/hong9x/ddns-pro) [![](https://img.shields.io/docker/pulls/hong9x/ddns-pro)](https://hub.docker.com/r/hong9x/ddns-pro)

Tiếng Việt / 中文 | [English](https://github.com/Hong98/ddns-pro/blob/main/README_EN.md)

自动获得你的公网 IPv4 或 IPv6 地址，并解析到对应的域名服务。

- [DDNS-PRO](#ddns-pro)
    - [特性](#特性)
    - [系统中使用](#系统中使用)
    - [Docker中使用](#docker中使用)
    - [使用IPv6](#使用ipv6)
    - [Webhook](#webhook)
    - [Callback](#callback)
    - [界面](#界面)
    - [开发\&自行编译](#开发自行编译)

## 特性

- 支持Mac、Windows、Linux系统，支持ARM、x86、RISC-V架构
- 支持的域名服务商 `阿里云` `阿里云 ESA` `腾讯云` `Dnspod` `Cloudflare` `华为云` `Callback` `百度云` `Porkbun` `GoDaddy` `Namecheap` `NameSilo` `Dynadot` `DNSLA` `时代互联` `Eranet` `Tnethk` `Gcore` `EdgeOne` `IBM NS1 Connect` `雨云` `deSEC`
- 支持接口/网卡/[命令](https://github.com/jeessy2/ddns-go/wiki/通过命令获取IP参考)获取IP
- 支持以服务的方式运行
- 默认间隔5分钟同步一次
- 支持同时配置多个DNS服务商
- 支持多个域名同时解析
- 支持多级域名
- 网页中配置，简单又方便，默认勾选`禁止从公网访问`
- 网页中方便快速查看最近50条日志
- 支持Webhook通知
- 支持TTL
- 支持部分DNS服务商[传递自定义参数](https://github.com/jeessy2/ddns-go/wiki/传递自定义参数)，实现地域解析/多IP等功能

> [!NOTE]
> 建议在启用公网访问时，使用 Nginx 等反向代理软件启用 HTTPS 访问，以保证安全性。[FAQ](https://github.com/jeessy2/ddns-go/wiki/FAQ)

## 系统中使用

- 从 [Releases](https://github.com/Hong98/ddns-pro/releases) 下载并解压 ddns-pro
- 安装服务
  - Mac/Linux: `sudo ./ddns-pro -s install`
  - Win(以管理员打开cmd): `.\ddns-pro.exe -s install`
- 配置
  - 打开浏览器并访问`http://localhost:9876`进行初始化配置
- [可选] 服务卸载
  - Mac/Linux: `sudo ./ddns-pro -s uninstall`
  - Win(以管理员打开cmd): `.\ddns-pro.exe -s uninstall`
- [可选] 支持安装带参数
  - `-l` 监听地址
  - `-f` 同步间隔时间(秒)
  - `-cacheTimes` 间隔N次与服务商比对
  - `-c` 自定义配置文件路径
  - `-noweb` 不启动web服务
  - `-skipVerify` 跳过证书验证
  - `-dns` 自定义 DNS 服务器
  - `-resetPassword` 重置密码
- [可选] 参考示例
  - 10分钟同步一次, 并指定了配置文件地址
    ```bash
    ./ddns-pro -s install -f 600 -c /Users/name/.ddns_pro_config.yaml
    ```
  - 每 10 秒检查一次本地 IP 变化, 每 30 分钟对比一下 IP 变化, 实现 IP 变化即时触发更新且不会被服务商限流, 如果使用接口获取IP, 需要注意接口限流
    ```bash
    ./ddns-pro -s install -f 10 -cacheTimes 180
    ```
  - 重置密码
    ```bash
    ./ddns-pro -resetPassword 123456
    ./ddns-pro -resetPassword 123456 -c /Users/name/.ddns_pro_config.yaml
    ```

## Docker中使用

- 挂载主机目录, 使用docker host模式。可把 `/opt/ddns-pro` 替换为你主机任意目录, 配置文件为隐藏文件

  ```bash
  docker run -d --name ddns-pro --restart=always --net=host -v /opt/ddns-pro:/root hong9x/ddns-pro
  ```

- 打开浏览器并访问`http://Docker主机IP:9876`进行初始化配置

- [可选] 使用 `ghcr.io` 镜像

  ```bash
  docker run -d --name ddns-pro --restart=always --net=host -v /opt/ddns-pro:/root ghcr.io/hong98/ddns-pro
  ```

- [可选] 支持启动带参数 `-l`监听地址 `-f`间隔时间(秒)

  ```bash
  docker run -d --name ddns-pro --restart=always --net=host -v /opt/ddns-pro:/root hong9x/ddns-pro -l :9877 -f 600
  ```

- [可选] 不使用docker host模式

  ```bash
  docker run -d --name ddns-pro --restart=always -p 9876:9876 -v /opt/ddns-pro:/root hong9x/ddns-pro
  ```

- [可选] 重置密码

  ```bash
  docker exec ddns-pro ./ddns-pro -resetPassword 123456
  docker restart ddns-pro
  ```

## 使用IPv6

- 前提：你的电脑或终端能正常获取IPv6，并能正常访问IPv6
- Windows/Mac：推荐 [系统中使用](#系统中使用)，Windows/Mac桌面版的docker不支持`--net=host`
- 群晖：
  - 套件中心下载docker并打开
  - 注册表中搜索`hong9x/ddns-pro`并下载
  - 映像 -> 选择`hong9x/ddns-pro` -> 启动 -> 高级设置 -> 网络中勾选`使用与 Docker Host 相同的网络`，高级设置中勾选`启动自动重新启动`
  - 在浏览器中打开`http://群晖IP:9876`，修改你的配置，成功
- Linux的x86或arm架构，推荐使用Docker的`--net=host`模式。参考 [Docker中使用](#Docker中使用)
- 虚拟机中使用有可能正常获取IPv6，但不能正常访问IPv6

## Webhook

- 支持webhook, 域名更新成功或不成功时, 会回调填写的URL
- 支持的变量

  | 变量名         | 说明                                     |
  | -------------- | ---------------------------------------- |
  | #{ipv4Addr}    | 新的IPv4地址                             |
  | #{ipv4Result}  | IPv4地址更新结果: `未改变` `失败` `成功` |
  | #{ipv4Domains} | IPv4的域名，多个以`,`分割                |
  | #{ipv6Addr}    | 新的IPv6地址                             |
  | #{ipv6Result}  | IPv6地址更新结果: `未改变` `失败` `成功` |
  | #{ipv6Domains} | IPv6的域名，多个以`,`分割                |
  | #{timestamp}   | 当前 UTC+0 时间戳（秒）                  |

- 如 RequestBody 为空则为 GET 请求，否则为 POST 请求
- <details><summary>Server酱</summary>

  ```
  https://sctapi.ftqq.com/[SendKey].send?title=你的公网IP变了&desp=主人IPv4变了#{ipv4Addr},域名更新结果:#{ipv4Result}
  ```
- <details><summary>Bark</summary>

  ```
  https://api.day.app/[YOUR_KEY]/主人IPv4变了#{ipv4Addr},域名更新结果:#{ipv4Result}
  ```
  </details>
- <details><summary>钉钉</summary>

  - 钉钉电脑端 -> 群设置 -> 智能群助手 -> 添加机器人 -> 自定义
  - 只勾选 `自定义关键词`, 输入的关键字必须包含在RequestBody的content中, 如：`你的公网IP变了`
  - URL中输入钉钉给你的 `Webhook地址`
  - RequestBody中输入
    ```json
    {
        "msgtype": "markdown",
        "markdown": {
            "title": "你的公网IP变了",
            "text": "#### 你的公网IP变了 \n - IPv4地址：#{ipv4Addr} \n - 域名更新结果：#{ipv4Result} \n"
        }
    }
    ```
  </details>
- <details><summary>飞书</summary>

  - 飞书电脑端 -> 群设置 -> 添加机器人 -> 自定义机器人
  - 安全设置只勾选 `自定义关键词`, 输入的关键字必须包含在RequestBody的content中, 如：`你的公网IP变了`
  - URL中输入飞书给你的 `Webhook地址`
  - RequestBody中输入
    ```json
    {
        "msg_type": "post",
        "content": {
            "post": {
                "zh_cn": {
                    "title": "你的公网IP变了",
                    "content": [
                        [
                            {
                                "tag": "text",
                                "text": "IPv4地址：#{ipv4Addr}"
                            }
                        ],
                        [
                            {
                                "tag": "text",
                                "text": "域名更新结果：#{ipv4Result}"
                            }
                        ]
                    ]
                }
            }
        }
    }
    ```
  </details>
- <details><summary>Telegram</summary>

  [ddns-telegram-bot](https://github.com/WingLim/ddns-telegram-bot)
  </details>
- <details><summary>plusplus 推送加</summary>

  - [获取token](https://www.pushplus.plus/push1.html)
  - URL中输入 `https://www.pushplus.plus/send`
  - RequestBody中输入
    ```json
    {
        "token": "your token",
        "title": "你的公网IP变了",
        "content": "你的公网IP变了 \n - IPv4地址：#{ipv4Addr} \n - 域名更新结果：#{ipv4Result} \n"
    }
    ```
  </details>
- <details><summary>Discord</summary>

  - Discord任意客户端 -> 伺服器 -> 频道设置 -> 整合 -> 查看Webhook -> 新Webhook -> 复制Webhook网址
  - URL中输入Discord复制的 `Webhook网址`
  - RequestBody中输入
    ```json
    {
        "content": "域名 #{ipv4Domains} 动态解析 #{ipv4Result}.",
        "embeds": [
            {
                "description": "#{ipv4Domains} 的动态解析 #{ipv4Result}, IP: #{ipv4Addr}",
                "color": 15258703,
                "author": {
                    "name": "DDNS"
                },
                "footer": {
                    "text": "DDNS #{ipv4Result}"
                }
            }
        ]
    }
    ```
  </details>
- <details><summary>微信</summary>

  - 通过 [微信 ClawBot 协议](https://www.npmjs.com/package/@tencent-weixin/openclaw-weixin) 推送消息到微信
  - 需要先通过协议获取 $your_bot_token 和 $your_user_id，可参考 [1](https://github.com/hao-ji-xing/openclaw-weixin/blob/main/weixin-bot-api.md)
  - URL 中输入 `https://ilinkai.weixin.qq.com/ilink/bot/sendmessage`
  - RequestBody 中输入
    ```json
    {
        "msg": {
            "from_user_id": "",
            "to_user_id": "$your_user_id@im.wechat",
            "client_id": "ddns-#{timestamp}",
            "message_type": 2,
            "message_state": 2,
            "item_list": [
                {
                    "type": 1,
                    "text_item": {
                        "text": "📡 IPv4: #{ipv4Result}\n   新地址: #{ipv4Addr}\n   已绑定域名: #{ipv4Domains}\n\n📡 IPv6: #{ipv6Result}\n   新地址: #{ipv6Addr}\n   已绑定域名: #{ipv6Domains}"
                    }
                }
            ]
        },
        "base_info": {
            "channel_version": "2.1.7"
        }
    }
    ```
  - Headers 中输入
    ```
    Content-Type: application/json
    AuthorizationType: ilink_bot_token
    Authorization: Bearer $your_bot_token
    iLink-App-Id: bot
    iLink-App-ClientVersion: 131335
    ```
  </details>

- [查看更多Webhook配置参考](https://github.com/jeessy2/ddns-go/issues/327)

## Callback

- 通过自定义回调可支持更多的第三方DNS服务商
- 配置的域名有几行, 就会回调几次
- 支持的变量

  | 变量名        | 说明                 |
  | ------------- | -------------------- |
  | #{ip}         | 新的IPv4/IPv6地址    |
  | #{domain}     | 当前域名             |
  | #{recordType} | 记录类型 `A`或`AAAA` |
  | #{ttl}        | TTL                  |
- 如 RequestBody 为空则为 GET 请求，否则为 POST 请求
- [Callback配置参考](https://github.com/jeessy2/ddns-go/wiki/Callback配置参考)

## 界面

![screenshots](https://raw.githubusercontent.com/jeessy2/ddns-go/master/ddns-web.png)

## 开发&自行编译

- 如果喜欢从源代码编译自己的版本，可以使用本项目提供的 Makefile 构建
- 使用 `make build` 生成本地编译后的 `ddns-pro` 可执行文件
- 使用 `make build_docker_image` 自行编译 Docker 镜像

## Changelog

### v1.5.14 — 2026-12-09
- Tự động gọi API Cloudflare (`DELETE /zones/{zone_id}/dns_records/{record_id}`) để xóa bản ghi `A` (IPv4) hoặc `AAAA` (IPv6) của tên miền/subdomain khi người dùng xóa khỏi danh sách và bấm lưu cấu hình
- Bổ sung unit test cho `Cloudflare.deleteDomainRecord` và `findRemovedCloudflareRecords`

### v1.5.13 — 2026-12-08
- Tự động xóa cookie `token` cũ/không hợp lệ trên trình duyệt (`MaxAge: -1` qua `clearClientCookie`, giữ nguyên phiên hợp lệ của máy khách khác) tại `Auth` và `Login`, đồng thời chuyển hướng bằng mã `302 Found` để tránh kẹt trạng thái cookie sau khi khởi động lại container hoặc reverse proxy
- Chuẩn hóa label `org.opencontainers.image.source` trong `Dockerfile` và cấu hình fallback secret Docker Hub (`DOCKER_PASSWORD` / `DOCKERHUB_TOKEN` / `DOCKER_TOKEN`) khi đẩy song song sang Docker Hub (`hong9x/ddns-pro`) và GHCR (`ghcr.io/hong98/ddns-pro`)

### v1.5.12 — 2026-12-08
- Gỡ header `Strict-Transport-Security` (HSTS) khỏi backend Go để tránh trình duyệt bị kẹt HTTPS khi người dùng dừng hoặc cấu hình lại reverse proxy
- Hỗ trợ đối chiếu `Origin` với `X-Forwarded-Host` tại `verifySameOrigin` khi kết nối đến từ reverse proxy nội bộ không giữ nguyên header `Host`
- Bổ sung thông báo lỗi rõ ràng trên mã HTTP `403` khi truy cập bị chặn bởi `NotAllowWanAccess`

### v1.5.11 — 2026-12-08
- Chuyển endpoint `dnsla` từ `http://` sang `https://api.dns.la` để bảo vệ thông tin xác thực HTTP Basic Auth trên đường truyền
- Áp dụng `url.PathEscape` / `url.QueryEscape` cho các tham số đường dẫn và truy vấn trên các DNS provider (`huawei`, `cloudflare`, `porkbun`, `desec`, `gcore`, `godaddy`, `nsone`, `hipmdnsmgr`, `spaceship`) để ngăn ngừa path traversal
- Bổ sung cơ chế khóa chống dò mật khẩu hai lớp (`clientIP` + `remote:` IP) chống vượt qua khóa bằng giả mạo `X-Forwarded-For`, từ chối request `Sec-Fetch-Site: same-site` thiếu `Origin` và tự động gắn `Strict-Transport-Security` (HSTS) khi phục vụ qua HTTPS
- Thiết lập mặc định `MinVersion: tls.VersionTLS12` cho các `http.Transport`, lọc ký tự điều khiển trong `GetRequestIPStr`, chuẩn hóa regex chỉ mục IPv6 (`^@\d+$`) và bổ sung tùy chọn `-disableCmd` / biến môi trường `DDNS_DISABLE_CMD=1` để vô hiệu hóa hoàn toàn việc chạy lệnh hệ thống

### v1.5.10 — 2026-12-08
- Nâng cấp toolchain Go lên `1.27.4` (`go.mod` và `golang:1.27.4-alpine` trong `Dockerfile`) cùng `golang.org/x/crypto v0.60.0`, `golang.org/x/net v0.63.0` để vá các CVE từ Go stdlib và thư viện phụ thuộc
- Nâng cấp base image runtime lên `alpine:3.25` kèm `apk upgrade --no-cache`, loại bỏ `curl`/`grep` (giữ `ca-certificates` và `tzdata`, vẫn giữ shell BusyBox) để giảm tối đa lỗ hổng hệ điều hành trong Docker Scout
- Bật `pull: true` trong workflow `docker.yml` để luôn kéo base image mới nhất khi build

### v1.5.9 — 2026-12-08
- Bổ sung tham số phiên bản `?v={{.Version}}` cho các tệp CSS/JS tĩnh trong `writing.html`, `login.html` và header `Cache-Control: no-cache, must-revalidate` tại `/static/` để tránh trình duyệt trên PC và di động dùng cache CSS cũ
- Bổ sung `top: auto` và `env(safe-area-inset-bottom, 0px)` cho `#msg-container` trong `static/common.css` để popup thông báo luôn neo ổn định ở góc dưới trên cả PC và thiết bị di động

### v1.5.8 — 2026-12-08
- Chuyển vị trí popup thông báo (`#msg-container`) xuống góc dưới bên phải trên desktop (và sát cạnh dưới trên màn hình nhỏ) với hiệu ứng trượt mượt mà từ dưới lên
- Lưu và khôi phục trạng thái mục điều hướng sidebar (`ddns_pro_active_section`) cùng chỉ số cấu hình đang chọn (`ddns_pro_active_config_index`) trong `localStorage` để giữ nguyên tab/menu sau khi tải lại trang

### v1.5.7 — 2026-12-08
- Bổ sung `IsRequestFromPrivateNetwork` kiểm tra các header chuyển tiếp (`CF-Connecting-IP`, `True-Client-IP`, `X-Real-IP`, `X-Forwarded-For`, `Forwarded`) khi chạy sau Docker bridge hoặc reverse proxy để tránh vượt qua chế độ chặn truy cập WAN; siết chặt `shouldAllowWanOnInit` không nhận `Referer` giả mạo khi truy cập qua IP nội bộ
- Bổ sung `SanitizeURLForLog` và `SanitizeError` để ẩn mật khẩu, khóa API, chữ ký và token trong URL khi ghi log lỗi tại `GetHTTPResponseOrg`, `Tnethk`, `Nowcn`, `NameCheap`, `NameSilo`, `Dynadot`, `Callback`, `Webhook` và bước tra cứu IP công khai
- Chặn vượt qua kiểm tra SSRF qua biến môi trường `HTTP_PROXY`/`HTTPS_PROXY` (`safeProxyFromEnvironment`), tên miền có dấu chấm cuối, các dạng IP phi chuẩn (thập phân/hex/bát phân) và chuyển hướng hạ cấp `HTTPS -> HTTP` trong `SafeCheckRedirect`; bổ sung timeout và `SafeDialControl` cho tùy chọn `-dns`
- Cấu hình `http.Server` với `ServeMux` riêng và các ngưỡng timeout chống DoS (`ReadHeaderTimeout`, `ReadTimeout`, `WriteTimeout`, `IdleTimeout`); thêm giới hạn timeout `30` giây cho lệnh lấy IP (`By command`)
- Chuyển bộ đếm khóa đăng nhập sai sang theo từng IP (`loginDetect`), khóa đồng bộ khi khởi tạo tài khoản lần đầu, xoay vòng session/CSRF token khi đổi mật khẩu hoặc bật chặn WAN, nâng ngưỡng entropy mật khẩu tối thiểu (`40`/`50` bit) và đảm bảo quyền `0600` cho tệp cấu hình
- Giới hạn kích thước phản hồi (`1 MB` qua `ReadLimitedBody`) trên toàn bộ DNS provider còn lại, sửa data race ở `InitLogLang` và `ExecWebhook`, bổ sung header `Content-Security-Policy`, xác minh SHA-256 `checksums.txt` khi tự cập nhật (`-u`) và ghim phiên bản `alpine:3.21` trong `Dockerfile`

### v1.5.6 — 2026-12-07
- Giới hạn kích thước payload JSON (`1 MB` qua `http.MaxBytesReader`) trên toàn bộ các API `POST` và ẩn thông báo lỗi giải mã JSON thô tại `LoginFunc`
- Bổ sung `SafeDialControl` ở tầng `net.Dialer` để chặn kết nối sau phân giải DNS tới dải địa chỉ siêu dữ liệu đám mây và link-local (`169.254.0.0/16`, `100.100.100.200`, `fd00:ec2::254`, `fe80::/10`, chống DNS rebinding trên cả Windows và Linux)
- Hợp nhất kiểm tra URL/chuyển hướng (`ValidateOutboundURL`, `SafeCheckRedirect`) và áp dụng cho `Callback` cùng `HiPMDnsMgr`, đồng thời giới hạn kích thước phản hồi và mã hóa tham số truy vấn tại `HiPMDnsMgr`

### v1.5.5 — 2026-12-07
- Vá bảo mật xác thực và phiên đăng nhập: tạo session/CSRF token bằng `crypto/rand`, loại bỏ lộ token khỏi JSON phản hồi, dùng so sánh hằng thời gian (`subtle.ConstantTimeCompare`), bổ sung `SameSite=Lax` và `Secure` tự động khi chạy qua HTTPS
- Vá lỗi logic `shouldAllowWanOnInit` vô tình tắt `NotAllowWanAccess` khi thiếu header `Referer` ở lần thiết lập đầu tiên; sửa race condition và rò rỉ goroutine ở bộ đếm khóa đăng nhập sai
- Bổ sung cơ chế chống CSRF (`X-CSRF-Token`, kiểm tra `POST`, `Origin` và `Sec-Fetch-Site`) cho `/save`, `/setLang`, `/clearLog`, `/webhookTest`, `/testIp`, `/logout`; thêm các HTTP security header (`X-Content-Type-Options`, `X-Frame-Options`, `Referrer-Policy`, `Cache-Control: no-store`)
- Khắc phục nguy cơ Stored XSS tại `appendConfigToIndex`, bảo vệ đồng bộ `MemoryLogs` bằng `sync.RWMutex`, chặn chuyển hướng/truy vấn tới URL siêu dữ liệu đám mây (SSRF IMDS) và trích dẫn an toàn đường dẫn xóa tệp khi tự cập nhật trên Windows

### v1.5.4 — 2026-12-07
- Tinh chỉnh cơ chế kích hoạt cập nhật IP khi lưu cấu hình: bỏ qua cập nhật IP khi chỉ thay đổi các mục không liên quan (Hệ thống & Bảo mật, Webhook, đổi tên hiển thị cấu hình hoặc ngôn ngữ); chỉ đồng bộ IP đối với cấu hình nhà cung cấp DNS, tham số lấy IP hoặc danh sách tên miền được thêm mới / thay đổi
- Bảo vệ luồng cập nhật `Ipcache` bằng mutex (`runMu`) và bổ sung unit test cho `dns` và `web/save`

### v1.5.3 — 2026-12-07
- Chuẩn hóa tên hiển thị mặc định của cấu hình (`1 - Cloudflare`, `2 - Aliyun`...) với chữ cái đầu sau dấu gạch ngang được viết hoa theo tên nhà cung cấp

### v1.5.2 — 2026-12-07
- Bổ sung loạt API kiểm tra IP công khai quốc tế cho IPv4 & IPv6 (`Cloudflare 1.1.1.1`, `Cloudflare`, `OpenDNS`, `Akamai`, `ifconfig.co`, `ifconfig.io`, `ipinfo.io`, `ipecho.net`, `wtfismyip`)
- Hỗ trợ phân giải chuẩn xác định dạng `cdn-cgi/trace` (lấy đúng dòng `ip=` thay vì nhầm `1.1.1.1`) và giao thức tra cứu IP qua DNS `dns://resolver/domain`
- Bổ sung unit test cho `cdn-cgi/trace` và `dns://`

### v1.5.1 — 2026-12-07
- Tách riêng phần chọn nhanh các API kiểm tra IP công khai có sẵn (kèm nút `Mặc định` và `Kiểm tra IP`) với ô nhập API thủ công chỉ dùng cho các đường dẫn tùy chỉnh bổ sung

### v1.5.0 — 2026-12-07
- Thu gọn danh sách chọn nhà cung cấp DNS thành menu xổ xuống (`<select>`)
- Bổ sung bộ chọn nhanh API kiểm tra IPv4/IPv6 công khai kèm nút `Kiểm tra IP` trực tiếp từ máy chủ và tự động chuyển sang API dự phòng khi API trước trả về nội dung không hợp lệ

### v1.4.0 — 2026-12-07
- Thiết kế lại toàn bộ giao diện quản trị và trang đăng nhập theo phong cách hiện đại với chế độ Sáng/Tối đồng bộ
- Bổ sung thanh điều hướng slider bên trái cho các mục (`Nhà cung cấp DNS`, `Cấu hình IPv4`, `Cấu hình IPv6`, `Hệ thống & Bảo mật`, `Webhook`, `Nhật ký hoạt động`) kèm trạng thái Bật/Tắt và cảnh báo nhật ký mới
- Tối ưu responsive cho thiết bị di động với ngăn kéo trượt bên trái, khóa cuộn nền, đóng bằng phím `Esc` hoặc nhấp vùng mờ bên ngoài
- Nâng cấp lưới chọn nhà cung cấp DNS và công tắc gạt trạng thái hiện đại

### v1.3.1 — 2026-12-07
- Chuyển đổi toàn bộ tên dự án, module Go (`github.com/Hong98/ddns-pro`), binary (`ddns-pro`), tiêu đề giao diện web (`DDNS-PRO`), dịch vụ hệ thống và tài liệu sang `ddns-pro`
- Bổ sung cơ chế tương thích ngược tự động nhận diện tệp cấu hình `.ddns_go_config.yaml` cũ nếu `.ddns_pro_config.yaml` chưa tồn tại

### v1.3.0 — 2026-12-07
- Bổ sung ngôn ngữ **Tiếng Việt** làm ngôn ngữ mặc định và giữ nguyên Tiếng Anh (`English`), Tiếng Trung (`中文`)
- Việt hóa toàn bộ giao diện quản trị, hướng dẫn các nhà cung cấp DNS, thông báo hệ thống và nhật ký hoạt động theo văn phong kỹ thuật chuẩn xác

### v1.2.2 — 2026-12-07
- Áp dụng giao diện thêm, sửa, xóa tên miền từng dòng đồng nhất cho tất cả nhà cung cấp DNS (tự động ẩn các nút/tùy chọn `Proxied` ở những nhà cung cấp không hỗ trợ)

### v1.2.1 — 2026-12-07
- Ẩn khung nhập tên miền lớn mặc định khi chọn Cloudflare (có nút `Raw` để mở lại khi cần nhập hàng loạt), giữ giao diện gọn với trình quản lý từng dòng
- Chuẩn hóa hướng dẫn và bổ sung unit test định dạng subdomain chuẩn (`sub.example.com`, `app.example.com`) bên cạnh khả năng tương thích ngược với dạng `sub:root` cũ

### v1.2.0 — 2026-12-07
- Bổ sung giao diện quản lý và chỉnh sửa `Proxied` riêng cho từng domain và subdomain (IPv4 & IPv6) khi chọn Cloudflare, đồng bộ 2 chiều với khung danh sách tên miền và hỗ trợ thao tác hàng loạt
- Tự động đặt `TTL = Auto (1)` cho các bản ghi Cloudflare đang bật `Proxied` và giữ nguyên `TTL` cấu hình cho các tên miền `DNS Only`

### v1.1.0 — 2026-12-07
- Thêm tùy chọn bật/tắt trạng thái Proxy (`Proxied`) cho nhà cung cấp Cloudflare trực tiếp trên giao diện web (hỗ trợ giữ nguyên mặc định, bật toàn bộ hoặc tắt toàn bộ, vẫn cho phép ghi đè từng tên miền bằng `?proxied=true`/`false`)
- Bổ sung unit test cho `Cloudflare.create` và `Cloudflare.modify` với cấu hình `Proxied`

### v1.0.0 — 2026-12-07
- Chuẩn hóa hiển thị số phiên bản `v1.0.0` từ tệp `VERSION` cho giao diện web và Docker image tag
- Khắc phục cú pháp kiểm tra `secrets` trong các workflow GitHub Actions (`release.yml`, `dockerhub-description.yml`)
- Khởi tạo nhánh tùy biến `ddns-pro` từ `jeessy2/ddns-go` (`v6.18.0`)
- Chuyển `Dockerfile` sang cấu trúc multi-stage (Go 1.26 Alpine) với múi giờ mặc định `Asia/Ho_Chi_Minh`
- Bổ sung workflow tự động build và đẩy Docker image đa kiến trúc (`linux/amd64`, `linux/arm64`) lên `ghcr.io/hong98/ddns-pro` và Docker Hub `hong9x/ddns-pro`
