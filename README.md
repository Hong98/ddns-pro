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

### v1.9.3 — 2026-12-11
- Khắc phục khóa dịch `statusOff` ở thẻ IP công khai thanh bên trái và tự động cập nhật lại danh sách phiên đăng nhập khi phiên được xoay vòng sau khi lưu cấu hình bảo mật.

### v1.9.2 — 2026-12-11
- Chuyển popup thông báo lên góc trên bên phải, tự động căn ngay phía dưới header đầu trang trên cả PC lẫn thiết bị di động để không che khuất thanh công cụ.

### v1.9.1 — 2026-12-11
- Loại bỏ khối quản lý phiên và sao lưu cấu hình bị lặp ở tab Webhook để chỉ hiển thị trong mục Hệ thống & Bảo mật; sửa lỗi khởi tạo JS và tự động điền thông tin phiên hiện tại để luôn hiển thị đầy đủ phiên đang đăng nhập.

### v1.9.0 — 2026-12-11
- Nâng cấp xác thực đa phiên mã hóa AES-256-GCM kèm trang quản lý/thu hồi phiên theo từng thiết bị, bổ sung 8 mã dự phòng 2FA dùng một lần và che khóa bí mật trên Webhook/Headers khi hiển thị.
- Bổ sung nút **Đồng bộ ngay**, bộ lọc/tìm kiếm/tải xuống nhật ký (tăng lên `300` dòng), cảnh báo cập nhật DDNS qua email và sao lưu/khôi phục cấu hình `.json`.

### v1.8.6 — 2026-12-11
- Bổ sung chỉ báo trạng thái trực tiếp (chấm xanh hoạt động, chấm đỏ lỗi/không kết nối) cho từng API kiểm tra IP công khai kèm nút **Kiểm tra tất cả** đồng thời và tự động đồng bộ qua polling.

### v1.8.5 — 2026-12-11
- Nâng thời hạn phiên đăng nhập qua WAN lên `7` ngày (`30` ngày khi bật 2FA hoặc chỉ cho phép LAN), bổ sung tự động gia hạn trượt (`sliding renewal`) và ghi nhật ký nếu tệp phiên `.ddns_pro_session` gặp lỗi.

### v1.8.4 — 2026-12-11
- Đặt khung cấu hình **Máy chủ gửi email (SMTP)** mặc định ở trạng thái thu gọn kèm nhãn trạng thái ngắn gọn, bấm để mở rộng khi cần chỉnh sửa.

### v1.8.3 — 2026-12-11
- Thu gọn danh sách API kiểm tra IP công khai mặc định chỉ hiển thị các API đang bật kèm bộ đếm số lượng và nút mở rộng **Chọn API** khi cần thay đổi.

### v1.8.2 — 2026-12-10
- Thu gọn bộ chọn trạng thái Proxy Cloudflare trên di động thành nút icon đám mây (`Mặc định`, `Bật Proxy` cam, `Chỉ DNS` xám) đặt gọn cạnh nút `×` trên cùng một hàng với tên miền.

### v1.8.1 — 2026-12-10
- Chuyển trạng thái ghi nhớ tab đang mở sang `sessionStorage` kết hợp kiểm tra loại điều hướng (`reload`), giúp giữ nguyên tab khi tải lại trang nhưng luôn mở tab đầu tiên khi mới đăng nhập hoặc mở phiên mới.

### v1.8.0 — 2026-12-10
- Bổ sung thẻ hiển thị địa chỉ IP công khai (IPv4/IPv6) ở menu trượt bên trái, tự động cập nhật theo chu kỳ và khi IP thay đổi kèm nút làm mới và sao chép nhanh.

### v1.7.6 — 2026-12-10
- Lưu phiên đăng nhập mã hóa `AES-256-GCM` vào `.ddns_pro_session` (`0600`) để không bị đăng xuất khi pull image và khởi động lại container bằng Docker Compose (vẫn xóa ngay khi đăng xuất, đổi mật khẩu hoặc đặt lại 2FA).

### v1.7.5 — 2026-12-10
- Tối ưu bố cục danh sách tên miền và nút thao tác Cloudflare trên di động thành lưới nút 2×2 và thẻ tách biệt từng tên miền.

### v1.7.4 — 2026-12-10
- Gỡ bỏ `autofocus` và các lệnh tự động `.focus()` vào ô nhập liệu để tránh tự bật bàn phím ảo trên thiết bị di động.

### v1.7.3 — 2026-12-10
- Nâng cấp mẫu email khôi phục 2FA và email thử nghiệm sang HTML đa phần (`multipart/alternative`) thiết kế trực quan; bổ sung hiệu ứng trượt, chuyển tab, đóng/mở mục mượt mà và trạng thái spinner loading cho các nút thao tác.

### v1.7.2 — 2026-12-10
- Bổ sung cơ chế xác thực SMTP `AUTH LOGIN` (cùng `PLAIN` và `CRAM-MD5`), khắc phục lỗi `504 5.7.4 Unrecognized authentication type` khi gửi mail qua Outlook / Office 365.

### v1.7.1 — 2026-12-10
- Khắc phục điều hướng phím `Enter` trong biểu mẫu khôi phục 2FA trên trang đăng nhập, hỗ trợ kiểm tra host SMTP IPv6 (`IsValidSMTPHost`) và bổ sung kiểm thử tích hợp HTTP end-to-end.

### v1.7.0 — 2026-12-10
- Hiển thị mã QR (`data:image/png;base64`) khi thiết lập xác thực 2 yếu tố (2FA / TOTP) tương thích CSP nghiêm ngặt.
- Bổ sung gán email tài khoản cùng cấu hình máy chủ SMTP (mã hóa `AES-256-GCM`) cho phép gửi mã xác minh 8 chữ số để khôi phục QR 2FA mới hoặc tắt 2FA qua email.

### v1.6.4 — 2026-12-10
- Bổ sung chặn thiết lập đè khóa 2FA khi 2FA đang bật, loại bỏ fallback token theo thời gian và thêm header `Permissions-Policy`.

### v1.6.3 — 2026-12-10
- Căn giữa dọc và khóa cuộn trang đăng nhập trên di động (`100dvh`, `overflow: hidden`); siết chặt fail-closed `NotAllowWanAccess`, escape `teamId` ở `vercel` và xóa `pendingTOTPSecret` khi đăng xuất.

### v1.6.2 — 2026-12-09
- Khắc phục lỗi trình duyệt hiển thị mã nguồn HTML thô sau khi đăng nhập (loại bỏ UTF-8 BOM và gắn tường minh `Content-Type: text/html; charset=utf-8`).

### v1.6.1 — 2026-12-09
- Chuyển runtime `distroless` sang quyền `root` (`HOME=/root`, `WORKDIR /app`) để tương thích trực tiếp với mount `-v /opt/ddns-pro:/root` không cần `chown`.

### v1.6.0 — 2026-12-09
- Bổ sung xác thực 2 yếu tố (2FA / TOTP), tham số `-reset2FA` và áp dụng CSP nghiêm ngặt (`script-src 'self'`).
- Mã hóa thông tin nhạy cảm khi lưu trữ bằng `AES-256-GCM` (`DDNS_CONFIG_KEY` hoặc `.ddns_pro_key`) và chuyển runtime sang `distroless` (không shell, `DDNS_DISABLE_CMD=1`).

### v1.5.17 — 2026-12-09
- Khôi phục giao diện cấu hình từ `v1.5.15`, sửa lỗi khai báo trùng biến `$option` và đồng bộ logo/favicon mới.

### v1.5.16 — 2026-12-09
- Thêm logo vector `static/logo.svg`, `favicon.ico` đa kích thước và `Cache-Control` cho biểu tượng trang.

### v1.5.15 — 2026-12-09
- Bổ sung `cache: 'no-store'` cho `fetch` để tránh dính cache trang tạm dừng reverse proxy; rút gọn và cho phép đóng nhanh thông báo lỗi HTML.

### v1.5.14 — 2026-12-09
- Tự động xóa bản ghi `A`/`AAAA` trên Cloudflare khi xóa tên miền khỏi danh sách và lưu cấu hình.

### v1.5.13 — 2026-12-08
- Tự xóa cookie phiên không hợp lệ (`302 Found`), chuẩn hóa label Docker và hỗ trợ đẩy song song Docker Hub / GHCR.

### v1.5.12 — 2026-12-08
- Gỡ HSTS khỏi backend Go để tránh kẹt HTTPS khi dừng reverse proxy, hỗ trợ `X-Forwarded-Host` và báo rõ lỗi `403` khi chặn WAN.

### v1.5.11 — 2026-12-08
- Chuyển `dnsla` sang HTTPS, escape tham số URL cho các provider, khóa đăng nhập 2 lớp chống giả mạo IP, mặc định TLS 1.2+ và thêm `-disableCmd`.

### v1.5.10 — 2026-12-08
- Nâng cấp Go `1.27.4`, các thư viện `x/crypto`, `x/net` và base image `alpine:3.25` tối giản để vá các lỗ hổng CVE.

### v1.5.8 – v1.5.9 — 2026-12-08
- Chuyển thông báo xuống góc dưới (hỗ trợ di động), chống cache CSS/JS qua `?v=` và ghi nhớ tab/cấu hình đang chọn khi reload.

### v1.5.5 – v1.5.7 — 2026-12-07 – 2026-12-08
- Vá bảo mật web và mạng: chống CSRF, Stored XSS, SSRF / DNS rebinding (`SafeDialControl`), khóa đăng nhập sai theo IP, timeout chống DoS, ẩn bí mật trong log và xác minh SHA-256 khi tự cập nhật.

### v1.5.0 – v1.5.4 — 2026-12-07
- Thêm bộ chọn nhanh API kiểm tra IP công khai (`cdn-cgi/trace`, `dns://`) và chỉ đồng bộ IP khi cấu hình DNS hoặc tên miền thay đổi.

### v1.4.0 — 2026-12-07
- Thiết kế lại giao diện quản trị và đăng nhập hiện đại (Sáng/Tối, sidebar điều hướng, tối ưu thiết bị di động).

### v1.3.0 – v1.3.1 — 2026-12-07
- Đổi tên dự án sang `ddns-pro` (tương thích ngược `.ddns_go_config.yaml`) và đặt Tiếng Việt làm ngôn ngữ mặc định.

### v1.1.0 – v1.2.2 — 2026-12-07
- Hỗ trợ quản lý trạng thái Proxy (`Proxied`) từng tên miền cho Cloudflare và đồng nhất giao diện thêm/xóa tên miền từng dòng.

### v1.0.0 — 2026-12-07
- Khởi tạo nhánh `ddns-pro` từ `jeessy2/ddns-go` (`v6.18.0`) kèm Dockerfile multi-stage và workflow build đa kiến trúc (`amd64`, `arm64`).
