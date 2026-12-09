# DDNS-PRO

[![Go version](https://img.shields.io/github/go-mod/go-version/Hong98/ddns-pro)](https://github.com/Hong98/ddns-pro/blob/main/go.mod) [![](https://img.shields.io/docker/image-size/hong9x/ddns-pro)](https://hub.docker.com/r/hong9x/ddns-pro) [![](https://img.shields.io/docker/pulls/hong9x/ddns-pro)](https://hub.docker.com/r/hong9x/ddns-pro)

Tiếng Việt | [English](https://github.com/Hong98/ddns-pro/blob/main/README_EN.md)

Công cụ tự động thu thập địa chỉ IPv4 hoặc IPv6 công khai và cập nhật bản ghi phân giải tên miền tới các nhà cung cấp dịch vụ DNS tương ứng.

- [DDNS-PRO](#ddns-pro)
    - [Tính năng](#tính-năng)
    - [Sử dụng trên hệ thống](#sử-dụng-trên-hệ-thống)
    - [Sử dụng với Docker](#sử-dụng-với-docker)
    - [Sử dụng IPv6](#sử-dụng-ipv6)
    - [Webhook](#webhook)
    - [Callback](#callback)
    - [Giao diện](#giao-diện)
    - [Phát triển và biên dịch từ mã nguồn](#phát-triển-và-biên-dịch-từ-mã-nguồn)
    - [Changelog](#changelog)

## Tính năng

- Hỗ trợ các hệ điều hành Mac, Windows, Linux trên nhiều kiến trúc ARM, x86, RISC-V
- Hỗ trợ các nhà cung cấp tên miền: `Aliyun` `Alibaba Cloud ESA` `Tencent Cloud` `Dnspod` `Cloudflare` `Huawei Cloud` `Callback` `Baidu Cloud` `Porkbun` `GoDaddy` `Namecheap` `NameSilo` `Dynadot` `DNSLA` `Nowcn` `Eranet` `Tnethk` `Gcore` `EdgeOne` `IBM NS1 Connect` `Rainyun` `deSEC` `Spaceship` `Vercel` `HiPMDnsMgr` `ClouDNS` `TrafficRoute` `Name.com`
- Hỗ trợ lấy IP qua API công khai, card mạng hoặc [lệnh hệ thống](https://github.com/jeessy2/ddns-go/wiki/通过命令获取IP参考)
- Hỗ trợ cài đặt và chạy dưới dạng dịch vụ hệ thống (Service/Daemon)
- Chu kỳ đồng bộ mặc định mỗi 5 phút một lần
- Hỗ trợ cấu hình đồng thời nhiều nhà cung cấp DNS và nhiều tên miền, nhiều cấp tên miền phụ
- Tự động xóa bản ghi DNS `A`/`AAAA` trên Cloudflare khi xóa tên miền khỏi danh sách và lưu cấu hình
- Quản lý trực quan qua giao diện web, mặc định bật tùy chọn `Chặn truy cập WAN`
- Hỗ trợ xem nhanh 50 dòng nhật ký hoạt động gần nhất trên giao diện web
- Hỗ trợ thông báo qua Webhook và tùy chỉnh TTL
- Hỗ trợ truyền [tham số tùy chỉnh](https://github.com/jeessy2/ddns-go/wiki/传递自定义参数) cho một số nhà cung cấp DNS (phân giải theo vùng, proxy Cloudflare từng tên miền, đa IP...)

> [!NOTE]
> Khi bật truy cập từ mạng công cộng (WAN), nên triển khai qua Nginx hoặc reverse proxy hỗ trợ HTTPS để đảm bảo an toàn kết nối. Tham khảo [FAQ](https://github.com/jeessy2/ddns-go/wiki/FAQ).

## Sử dụng trên hệ thống

- Tải và giải nén gói phát hành mới nhất từ [Releases](https://github.com/Hong98/ddns-pro/releases)
- Cài đặt dịch vụ hệ thống:
  - Mac/Linux: `sudo ./ddns-pro -s install`
  - Windows (mở CMD/PowerShell với quyền Administrator): `.\ddns-pro.exe -s install`
- Cấu hình ban đầu:
  - Mở trình duyệt và truy cập `http://localhost:9876` để thiết lập tài khoản và cấu hình DNS
- [Tùy chọn] Gỡ cài đặt dịch vụ:
  - Mac/Linux: `sudo ./ddns-pro -s uninstall`
  - Windows (với quyền Administrator): `.\ddns-pro.exe -s uninstall`
- [Tùy chọn] Các tham số dòng lệnh hỗ trợ:
  - `-l` Địa chỉ và cổng lắng nghe (mặc định `:9876`)
  - `-f` Chu kỳ đồng bộ tính bằng giây (mặc định `300`)
  - `-cacheTimes` Số chu kỳ chờ trước khi đối chiếu lại với nhà cung cấp DNS (mặc định `5`)
  - `-c` Đường dẫn tệp cấu hình tùy chỉnh
  - `-noweb` Không khởi chạy giao diện web
  - `-skipVerify` Bỏ qua xác minh chứng chỉ TLS
  - `-disableCmd` Vô hiệu hóa tính năng lấy IP qua lệnh hệ thống (hoặc đặt biến môi trường `DDNS_DISABLE_CMD=1`)
  - `-dns` Máy chủ DNS tùy chỉnh (ví dụ: `8.8.8.8`)
  - `-resetPassword` Đặt lại mật khẩu quản trị
- [Tùy chọn] Ví dụ tham khảo:
  - Đồng bộ mỗi 10 phút và chỉ định đường dẫn tệp cấu hình:
    ```bash
    ./ddns-pro -s install -f 600 -c /Users/name/.ddns_pro_config.yaml
    ```
  - Kiểm tra IP cục bộ mỗi 10 giây, đối chiếu với nhà cung cấp mỗi 30 phút để phản ứng nhanh khi IP thay đổi mà không bị giới hạn tần suất API:
    ```bash
    ./ddns-pro -s install -f 10 -cacheTimes 180
    ```
  - Đặt lại mật khẩu:
    ```bash
    ./ddns-pro -resetPassword NewStrongPassword123!
    ./ddns-pro -resetPassword NewStrongPassword123! -c /Users/name/.ddns_pro_config.yaml
    ```

## Sử dụng với Docker

- Gắn thư mục lưu cấu hình từ máy chủ vào `/root` và chạy ở chế độ `host` (có thể thay `/opt/ddns-pro` bằng thư mục bất kỳ trên máy chủ; tệp cấu hình là `.ddns_pro_config.yaml` và tệp khóa mã hóa là `.ddns_pro_key`). Runtime image sử dụng `gcr.io/distroless/static-debian12:latest` (không chứa shell hay trình quản lý gói, mặc định `DDNS_DISABLE_CMD=1`, chạy dưới quyền `root` để tương thích trực tiếp khi gắn `/root` mà không cần đổi mount hay `chown`):

  ```bash
  docker run -d --name ddns-pro --restart=always --net=host -v /opt/ddns-pro:/root hong9x/ddns-pro
  ```

- [Tùy chọn] Khóa mã hóa cấu hình tại chỗ (`AES-256-GCM`) có thể truyền qua biến môi trường `-e DDNS_CONFIG_KEY=<chuỗi_bí_mật_hoặc_64_hex>` (nếu không truyền, ứng dụng tự sinh tệp `/root/.ddns_pro_key` với quyền `0600`).

- Mở trình duyệt và truy cập `http://<IP-máy-chủ-Docker>:9876` để thiết lập cấu hình ban đầu.

- [Tùy chọn] Sử dụng image từ `ghcr.io`:

  ```bash
  docker run -d --name ddns-pro --restart=always --net=host -v /opt/ddns-pro:/root ghcr.io/hong98/ddns-pro
  ```

- [Tùy chọn] Khởi chạy kèm tham số `-l` (địa chỉ lắng nghe) và `-f` (chu kỳ kiểm tra):

  ```bash
  docker run -d --name ddns-pro --restart=always --net=host -v /opt/ddns-pro:/root hong9x/ddns-pro -l :9877 -f 600
  ```

- [Tùy chọn] Chạy ở chế độ `bridge` (không dùng `--net=host`):

  ```bash
  docker run -d --name ddns-pro --restart=always -p 9876:9876 -v /opt/ddns-pro:/root hong9x/ddns-pro
  ```

- [Tùy chọn] Đặt lại mật khẩu hoặc tắt 2FA (TOTP) trong container:

  ```bash
  docker exec ddns-pro ./ddns-pro -resetPassword NewStrongPassword123!
  docker exec ddns-pro ./ddns-pro -reset2FA
  docker restart ddns-pro
  ```

## Sử dụng IPv6

- Điều kiện: thiết bị hoặc máy chủ chạy ứng dụng phải nhận được địa chỉ IPv6 hợp lệ và có kết nối IPv6 ra ngoài
- Windows/Mac: khuyến nghị cài đặt trực tiếp theo mục [Sử dụng trên hệ thống](#sử-dụng-trên-hệ-thống) do Docker Desktop trên Windows/Mac không hỗ trợ đầy đủ `--net=host` cho IPv6
- NAS Synology:
  - Tải Container Manager / Docker từ Package Center
  - Tìm và tải image `hong9x/ddns-pro` (hoặc `ghcr.io/hong98/ddns-pro`)
  - Tạo container -> Cài đặt nâng cao -> Mạng: chọn `Sử dụng cùng mạng với Docker Host` và bật tự động khởi động lại
  - Truy cập `http://<IP-NAS>:9876` trên trình duyệt để cấu hình
- Linux (x86_64 hoặc ARM): khuyến nghị chạy Docker ở chế độ `--net=host` như hướng dẫn tại mục [Sử dụng với Docker](#sử-dụng-với-docker)
- Lưu ý: môi trường máy ảo đôi khi cấp phát được IPv6 nội bộ nhưng chưa thông tuyến IPv6 ra Internet

## Webhook

- Hỗ trợ gọi Webhook tới URL đã cấu hình khi quá trình cập nhật tên miền thành công hoặc thất bại (lỗi liên tiếp đến lần thứ 3 sẽ kích hoạt cảnh báo)
- Các biến hỗ trợ:

  | Tên biến | Mô tả |
  | -------------- | ---------------------------------------- |
  | #{ipv4Addr} | Địa chỉ IPv4 mới |
  | #{ipv4Result} | Kết quả cập nhật IPv4: `không thay đổi` / `thất bại` / `thành công` |
  | #{ipv4Domains} | Danh sách tên miền IPv4, phân tách bằng dấu `,` |
  | #{ipv6Addr} | Địa chỉ IPv6 mới |
  | #{ipv6Result} | Kết quả cập nhật IPv6: `không thay đổi` / `thất bại` / `thành công` |
  | #{ipv6Domains} | Danh sách tên miền IPv6, phân tách bằng dấu `,` |
  | #{timestamp} | Dấu thời gian UTC+0 hiện tại (giây) |

- Nếu `RequestBody` để trống, hệ thống gửi yêu cầu `GET`; ngược lại sẽ gửi yêu cầu `POST`.
- <details><summary>ServerChan (Server酱)</summary>

  ```
  https://sctapi.ftqq.com/[SendKey].send?title=IP_thay_doi&desp=IPv4:#{ipv4Addr},Ket_qua:#{ipv4Result}
  ```
  </details>
- <details><summary>Bark</summary>

  ```
  https://api.day.app/[YOUR_KEY]/IPv4:#{ipv4Addr},Ket_qua:#{ipv4Result}
  ```
  </details>
- <details><summary>DingTalk</summary>

  - Mở DingTalk -> Cài đặt nhóm -> Trợ lý nhóm -> Thêm bot -> Tùy chỉnh
  - Chọn `Từ khóa tùy chỉnh` và đảm bảo từ khóa xuất hiện trong nội dung `RequestBody`
  - Nhập `Webhook URL` do DingTalk cung cấp vào trường URL
  - Nhập nội dung vào `RequestBody`:
    ```json
    {
        "msgtype": "markdown",
        "markdown": {
            "title": "Thông báo thay đổi IP công khai",
            "text": "#### Thông báo thay đổi IP công khai \n - Địa chỉ IPv4: #{ipv4Addr} \n - Kết quả cập nhật: #{ipv4Result} \n"
        }
    }
    ```
  </details>
- <details><summary>Lark / Feishu</summary>

  - Mở Lark/Feishu -> Cài đặt nhóm -> Thêm bot -> Custom Bot
  - Bật `Từ khóa tùy chỉnh` trong phần bảo mật và đảm bảo từ khóa có trong `RequestBody`
  - Nhập `Webhook URL` vào trường URL
  - Nhập nội dung vào `RequestBody`:
    ```json
    {
        "msg_type": "post",
        "content": {
            "post": {
                "zh_cn": {
                    "title": "Thông báo thay đổi IP công khai",
                    "content": [
                        [
                            {
                                "tag": "text",
                                "text": "Địa chỉ IPv4: #{ipv4Addr}"
                            }
                        ],
                        [
                            {
                                "tag": "text",
                                "text": "Kết quả cập nhật: #{ipv4Result}"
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
- <details><summary>PushPlus</summary>

  - Lấy token tại [PushPlus](https://www.pushplus.plus/push1.html)
  - Nhập `https://www.pushplus.plus/send` vào trường URL
  - Nhập nội dung vào `RequestBody`:
    ```json
    {
        "token": "your token",
        "title": "Thông báo thay đổi IP công khai",
        "content": "Thông báo thay đổi IP công khai \n - Địa chỉ IPv4: #{ipv4Addr} \n - Kết quả cập nhật: #{ipv4Result} \n"
    }
    ```
  </details>
- <details><summary>Discord</summary>

  - Mở Discord -> Máy chủ -> Cài đặt kênh -> Tích hợp -> Webhook -> Webhook mới -> Sao chép URL Webhook
  - Dán URL vào trường URL
  - Nhập nội dung vào `RequestBody`:
    ```json
    {
        "content": "Tên miền #{ipv4Domains} cập nhật DDNS #{ipv4Result}.",
        "embeds": [
            {
                "description": "Cập nhật DDNS cho #{ipv4Domains}: #{ipv4Result}, IP: #{ipv4Addr}",
                "color": 15258703,
                "author": {
                    "name": "DDNS-PRO"
                },
                "footer": {
                    "text": "DDNS #{ipv4Result}"
                }
            }
        ]
    }
    ```
  </details>
- <details><summary>WeChat (ClawBot)</summary>

  - Gửi thông báo qua giao thức [WeChat ClawBot](https://www.npmjs.com/package/@tencent-weixin/openclaw-weixin)
  - Tham khảo cách lấy `$your_bot_token` và `$your_user_id` tại [weixin-bot-api.md](https://github.com/hao-ji-xing/openclaw-weixin/blob/main/weixin-bot-api.md)
  - Nhập `https://ilinkai.weixin.qq.com/ilink/bot/sendmessage` vào trường URL
  - Nhập nội dung vào `RequestBody`:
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
                        "text": "IPv4: #{ipv4Result}\nĐịa chỉ mới: #{ipv4Addr}\nTên miền: #{ipv4Domains}\n\nIPv6: #{ipv6Result}\nĐịa chỉ mới: #{ipv6Addr}\nTên miền: #{ipv6Domains}"
                    }
                }
            ]
        },
        "base_info": {
            "channel_version": "2.1.7"
        }
    }
    ```
  - Nhập nội dung vào `Headers`:
    ```
    Content-Type: application/json
    AuthorizationType: ilink_bot_token
    Authorization: Bearer $your_bot_token
    iLink-App-Id: bot
    iLink-App-ClientVersion: 131335
    ```
  </details>

- [Xem thêm các mẫu cấu hình Webhook khác](https://github.com/jeessy2/ddns-go/issues/327)

## Callback

- Cho phép tích hợp thêm các nhà cung cấp DNS bên thứ ba thông qua URL callback tùy chỉnh
- Mỗi dòng tên miền được cấu hình sẽ kích hoạt một yêu cầu callback tương ứng
- Các biến hỗ trợ:

  | Tên biến | Mô tả |
  | ------------- | --------------------- |
  | #{ip} | Địa chỉ IPv4/IPv6 mới |
  | #{domain} | Tên miền hiện tại |
  | #{recordType} | Loại bản ghi `A` hoặc `AAAA` |
  | #{ttl} | Giá trị TTL |
- Nếu `RequestBody` để trống, hệ thống gửi yêu cầu `GET`; ngược lại sẽ gửi yêu cầu `POST`
- [Tham khảo cấu hình Callback](https://github.com/jeessy2/ddns-go/wiki/Callback配置参考)

## Giao diện

![screenshots](https://raw.githubusercontent.com/jeessy2/ddns-go/master/ddns-web.png)

## Phát triển và biên dịch từ mã nguồn

- Có thể tự biên dịch từ mã nguồn bằng `Makefile` đi kèm trong dự án
- Chạy `make build` để tạo tệp thực thi `ddns-pro` cục bộ
- Chạy `make build_docker_image` để tự đóng gói Docker image

## Changelog

### v1.6.1 — 2026-12-09
- Chuyển runtime Docker image trong `Dockerfile` sang `gcr.io/distroless/static-debian12:latest` (chạy quyền `root`, `WORKDIR /app`, `ENV HOME=/root`, giữ `DDNS_DISABLE_CMD=1` và loại bỏ shell/trình quản lý gói) để tương thích trực tiếp với điểm gắn `-v /opt/ddns-pro:/root` mà không cần đổi đường dẫn mount hoặc `chown` khi cài mới và nâng cấp

### v1.6.0 — 2026-12-09
- Bổ sung xác thực 2 yếu tố (2FA / TOTP chuẩn RFC 6238, 6 chữ số) cho trang đăng nhập, luồng thiết lập/bật/tắt tại mục Cài đặt hệ thống, chống dùng lại mã trong cùng chu kỳ và tham số CLI `-reset2FA`
- Áp dụng Content-Security-Policy (CSP) nghiêm ngặt (`script-src 'self'`, loại bỏ `'unsafe-inline'`), tách toàn bộ mã JavaScript khỏi `web/login.html` và `web/writing.html` sang `static/login.js` và `static/app.js`
- Chuyển runtime Docker image trong `Dockerfile` sang `gcr.io/distroless/static-debian12:nonroot` (UID `65532`, thư mục dữ liệu `/data`, mặc định `DDNS_DISABLE_CMD=1`)
- Mã hóa thông tin nhạy cảm khi lưu trữ trên đĩa (`AES-256-GCM` với tiền tố `enc:v1:`) cho DNS `ID`, `Secret`, `ExtParam`, `WebhookURL`, `WebhookRequestBody`, `WebhookHeaders` và `TOTPSecret`, hỗ trợ `DDNS_CONFIG_KEY` hoặc tự sinh `.ddns_pro_key` (`0600`) và tự động chuyển đổi cấu hình cũ
- Bổ sung unit test cho TOTP, mã hóa cấu hình và luồng CSP / 2FA (`util/totp_test.go`, `config/crypto_test.go`, `web/security_test.go`)

### v1.5.17 — 2026-12-09
- Khôi phục đầy đủ nội dung `web/writing.html` từ `v1.5.15` (giữ nguyên toàn bộ tính năng giữ tab khi reload, cập nhật `csrfToken`, nút đăng xuất `POST` và sửa lỗi khai báo trùng biến `$option` làm gián đoạn tải cấu hình trên giao diện) kèm logo và favicon mới

### v1.5.16 — 2026-12-09
- Thiết kế mới logo vector `static/logo.svg` và biểu tượng `favicon.ico` đa kích thước (`16x16`, `32x32`, `48x48`) đồng bộ nhận diện DDNS-PRO
- Gắn thẻ `<link rel="icon">` và cập nhật logo thương hiệu trên trang đăng nhập (`login.html`) và trang quản trị (`writing.html`), đồng thời bổ sung `Cache-Control: no-cache, must-revalidate` cho `/favicon.ico`

### v1.5.15 — 2026-12-09
- Bổ sung `cache: 'no-store'` cho các yêu cầu `fetch` (`request.get`, `request.post`) tại `static/utils.js` để trình duyệt không lưu cache trang HTML tạm dừng của reverse proxy (AcePanel/Nginx) cho API `./logs`
- Rút gọn thông báo lỗi khi máy chủ trả về HTML hoặc văn bản dài thay vì hiển thị nguyên mã nguồn HTML, đồng thời giới hạn `max-height: 36vh` và cho phép chạm/click để đóng nhanh popup thông báo trong `static/common.css`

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
