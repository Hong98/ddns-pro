const I18N_MAP = {
  'Logs': {
    'en': 'Logs',
    'zh-cn': '日志',
    'vi': 'Nhật ký'
  },
  'Save': {
    'en': 'Save',
    'zh-cn': '保存',
    'vi': 'Lưu cấu hình'
  },
  'Config:': {
    'en': 'Config:',
    'zh-cn': '配置切换:',
    'vi': 'Cấu hình:'
  },
  'Add': {
    'en': 'Add',
    'zh-cn': '添加',
    'vi': 'Thêm'
  },
  'Rename': {
    'en': 'Rename',
    'zh-cn': '重命名',
    'vi': 'Đổi tên'
  },
  'RenameHelp': {
    'en': 'Enter a new name:',
    'zh-cn': '输入新名称：',
    'vi': 'Nhập tên cấu hình mới:'
  },
  'Delete': {
    'en': 'Delete',
    'zh-cn': '删除',
    'vi': 'Xóa'
  },
  'Deleted': {
    'en': 'Deleted',
    'zh-cn': '已删除',
    'vi': 'Đã xóa'
  },
  'DNS Provider': {
    'en': 'DNS Provider',
    'zh-cn': 'DNS服务商',
    'vi': 'Nhà cung cấp DNS'
  },
  'Create AccessKey': {
    'en': 'Create AccessKey',
    'zh-cn': '创建 AccessKey',
    'vi': 'Tạo AccessKey'
  },
  'Auto': {
    'en': 'Auto',
    'zh-cn': '自动',
    'vi': 'Tự động'
  },
  '1s': {
    'en': '1s',
    'zh-cn': '1秒',
    'vi': '1 giây'
  },
  '5s': {
    'en': '5s',
    'zh-cn': '5秒',
    'vi': '5 giây'
  },
  '10s': {
    'en': '10s',
    'zh-cn': '10秒',
    'vi': '10 giây'
  },
  '1m': {
    'en': '1m',
    'zh-cn': '1分钟',
    'vi': '1 phút'
  },
  '2m': {
    'en': '2m',
    'zh-cn': '2分钟',
    'vi': '2 phút'
  },
  '10m': {
    'en': '10m',
    'zh-cn': '10分钟',
    'vi': '10 phút'
  },
  '30m': {
    'en': '30m',
    'zh-cn': '30分钟',
    'vi': '30 phút'
  },
  '1h': {
    'en': '1h',
    'zh-cn': '1小时',
    'vi': '1 giờ'
  },
  'ttlHelp': {
    'en': 'You can modify it if the account supports a smaller TTL. The TTL will only be updated when the IP changes',
    'zh-cn': '如账号支持更小的 TTL, 可修改。IP 有变化时才会更新TTL',
    'vi': 'Có thể điều chỉnh nếu tài khoản hỗ trợ TTL thấp hơn. Giá trị TTL chỉ được cập nhật khi địa chỉ IP thay đổi'
  },
  'Enabled': {
    'en': 'Enabled',
    'zh-cn': '是否启用',
    'vi': 'Kích hoạt'
  },
  'Get IP method': {
    'en': 'Get IP method',
    'zh-cn': '获取 IP 方式',
    'vi': 'Phương thức lấy IP'
  },
  'By api': {
    'en': 'By api',
    'zh-cn': '通过接口获取',
    'vi': 'Qua API'
  },
  'By network card': {
    'en': 'By network card',
    'zh-cn': '通过网卡获取',
    'vi': 'Qua card mạng'
  },
  'By command': {
    'en': 'By command',
    'zh-cn': '通过命令获取',
    'vi': 'Qua lệnh hệ thống'
  },
  'Domains': {
    'en': 'Domains',
    'zh-cn': '域名',
    'vi': 'Tên miền'
  },
  'Expand': {
    'en': 'Expand',
    'zh-cn': '展开',
    'vi': 'Mở rộng'
  },
  'Collapse': {
    'en': 'Collapse',
    'zh-cn': '收起',
    'vi': 'Thu gọn'
  },
  'domainsHelp': {
    'en': `
      Enter standard domains or subdomains directly (e.g. <code>example.com</code>, <code>sub.example.com</code>).
      Colon format (<code>sub:domain.local</code>) is only needed for unregistrable private suffixes.<br />
      Support for <a target="blank" href="https://github.com/Hong98/ddns-pro">custom parameters</a>
    `,
    'zh-cn': `
      每行一个域名，支持直接填写标准域名或子域名（如 <code>example.com</code>、<code>sub.example.com</code>）。
      仅当域名后缀无法识别时才需使用冒号分隔，如 <code>www:domain.example.com</code><br />
      支持<a target="blank" href="https://github.com/Hong98/ddns-pro">自定义参数</a>
    `,
    'vi': `
      Nhập trực tiếp tên miền gốc hoặc tên miền phụ (ví dụ: <code>example.com</code>, <code>sub.example.com</code>).
      Định dạng dấu hai chấm (<code>sub:domain.local</code>) chỉ cần thiết cho tên miền nội bộ không thuộc hậu tố công khai.<br />
      Hỗ trợ <a target="blank" href="https://github.com/Hong98/ddns-pro">tham số tùy chỉnh</a>
    `
  },
  'Regular exp.': {
    'en': 'Regular exp.',
    'zh-cn': '匹配正则表达式',
    'vi': 'Biểu thức chính quy'
  },
  'regHelp': {
    'en': 'You can use @1 to specify the first IPv6 address, @2 to specify the second IPv6 address... You can also use regular expressions to match the specified IPv6 address, leave it blank to disable it',
    'zh-cn': '可使用 @1 指定第一个IPv6地址, @2 指定第二个IPv6地址... 也可使用正则表达式匹配指定的IPv6地址, 留空则不启用',
    'vi': 'Có thể dùng @1 để chọn địa chỉ IPv6 thứ nhất, @2 cho địa chỉ thứ hai... hoặc dùng biểu thức chính quy (Regex) để lọc địa chỉ IPv6; bỏ trống nếu không sử dụng'
  },
  'Others': {
    'en': 'Others',
    'zh-cn': '其他',
    'vi': 'Thiết lập khác'
  },
  'Deny from WAN': {
    'en': 'Deny from WAN',
    'zh-cn': '禁止公网访问',
    'vi': 'Chặn truy cập WAN'
  },
  'NotAllowWanAccessHelp': {
    'en': 'Enable to deny access from the public network',
    'zh-cn': '启用后禁止从公网访问此页面',
    'vi': 'Khi bật, hệ thống chặn truy cập trang quản trị từ mạng công cộng (Internet)'
  },
  'Username': {
    'en': 'Username',
    'zh-cn': '用户名',
    'vi': 'Tên đăng nhập'
  },
  'accountHelp': {
    'en': 'Username/Password is required',
    'zh-cn': '必须输入用户名/密码',
    'vi': 'Bắt buộc thiết lập tên đăng nhập và mật khẩu'
  },
  'passwordHelp': {
    'en': 'If you need to change the password, please enter it here',
    'zh-cn': '如需修改密码，请在此处输入新密码',
    'vi': 'Chỉ nhập vào đây khi cần thay đổi mật khẩu mới'
  },
  'Password': {
    'en': 'Password',
    'zh-cn': '密码',
    'vi': 'Mật khẩu'
  },
  'WebhookURLHelp': {
    'en': `
      <a
        target="blank"
        href="https://github.com/Hong98/ddns-pro/blob/main/README_EN.md#webhook"
      >Click to get more info</a
      ><br />
      Support variables #{ipv4Addr}, #{ipv4Result},
      #{ipv4Domains}, #{ipv6Addr}, #{ipv6Result}, #{ipv6Domains}, #{timestamp}
    `,
    'zh-cn': `
      <a target="blank" href="https://github.com/Hong98/ddns-pro#webhook">点击参考 Webhook 说明</a>
      <br />
      支持的变量 #{ipv4Addr}, #{ipv4Result}, #{ipv4Domains}, #{ipv6Addr}, #{ipv6Result}, #{ipv6Domains}, #{timestamp}
    `,
    'vi': `
      <a
        target="blank"
        href="https://github.com/Hong98/ddns-pro#webhook"
      >Xem tài liệu hướng dẫn Webhook</a
      ><br />
      Biến hỗ trợ: #{ipv4Addr}, #{ipv4Result},
      #{ipv4Domains}, #{ipv6Addr}, #{ipv6Result}, #{ipv6Domains}, #{timestamp}
    `
  },
  'WebhookRequestBodyHelp': {
    'en': 'If RequestBody is empty, it is a GET request, otherwise it is a POST request. Supported variables are the same as above',
    'zh-cn': '如果 RequestBody 为空, 则为 GET 请求, 否则为 POST 请求。支持的变量同上',
    'vi': 'Nếu RequestBody trống sẽ gửi yêu cầu GET, ngược lại gửi POST. Hỗ trợ các biến tương tự như trên'
  },
  'WebhookHeadersHelp': {
    'en': 'One header per line, such as: Authorization: Bearer API_KEY',
    'zh-cn': '一行一个Header, 如: Authorization: Bearer API_KEY',
    'vi': 'Mỗi dòng một Header, ví dụ: Authorization: Bearer API_KEY'
  },
  'Try it': {
    'en': 'Try it',
    'zh-cn': '模拟测试Webhook',
    'vi': 'Kiểm tra Webhook'
  },
  'Clear': {
    'en': 'Clear',
    'zh-cn': '清空',
    'vi': 'Xóa nhật ký'
  },
  'OK': {
    'en': 'OK',
    'zh-cn': '确定',
    'vi': 'Đóng'
  },
  'languageSelectTooltip': {
    'en': 'Select language',
    'zh-cn': '选择语言',
    'vi': 'Chọn ngôn ngữ'
  },
  "Ipv4UrlHelp": {
    'en': "Select built-in APIs above. Only fill the custom field if you need additional third-party endpoints.",
    'zh-cn': "在上方选择内置检测接口即可；仅当需要额外自定义接口时才填写下方的手动输入框。",
    'vi': "Chọn các API có sẵn ở trên. Chỉ nhập vào ô tùy chỉnh bên dưới khi cần bổ sung API ngoài danh sách."
  },
  "Ipv6UrlHelp": {
    'en': "Select built-in APIs above. Only fill the custom field if you need additional third-party endpoints.",
    'zh-cn': "在上方选择内置检测接口即可；仅当需要额外自定义接口时才填写下方的手动输入框。",
    'vi': "Chọn các API có sẵn ở trên. Chỉ nhập vào ô tùy chỉnh bên dưới khi cần bổ sung API ngoài danh sách."
  },
  "Ipv4NetInterfaceHelp": {
    'en': "Get IPv4 address through network card",
    'zh-cn': "通过网卡获取IPv4",
    'vi': "Lấy địa chỉ IPv4 trực tiếp từ card mạng"
  },
  "Ipv6NetInterfaceHelp": {
    'en': "If you do not specify a matching regular expression, the first IPv6 address will be used by default",
    'zh-cn': "如不指定匹配正则表达式，将默认使用第一个 IPv6 地址",
    'vi': "Nếu không chỉ định biểu thức chính quy, hệ thống tự động chọn địa chỉ IPv6 đầu tiên"
  },
  "Ipv4CmdHelp": {
    'en': "Get IPv4 through command, only use the first matching IPv4 address of standard output(stdout). Such as: ip -4 addr show eth1",
    'zh-cn': "通过命令获取IPv4, 仅使用标准输出(stdout)的第一个匹配的 IPv4 地址。如: ip -4 addr show eth1",
    'vi': "Lấy IPv4 thông qua lệnh hệ thống, chỉ sử dụng địa chỉ IPv4 hợp lệ đầu tiên từ đầu ra chuẩn (stdout). Ví dụ: ip -4 addr show eth1"
  },
  "Ipv6CmdHelp": {
    'en': "Get IPv6 through command, only use the first matching IPv6 address of standard output(stdout). Such as: ip -6 addr show eth1",
    'zh-cn': "通过命令获取IPv6, 仅使用标准输出(stdout)的第一个匹配的 IPv6 地址。如: ip -6 addr show eth1",
    'vi': "Lấy IPv6 thông qua lệnh hệ thống, chỉ sử dụng địa chỉ IPv6 hợp lệ đầu tiên từ đầu ra chuẩn (stdout). Ví dụ: ip -6 addr show eth1"
  },
  "NetInterfaceEmptyHelp": {
    'en': '<span style="color: red">No available network card found</span>',
    'zh-cn': '<span style="color: red">没有找到可用的网卡</span>',
    'vi': '<span style="color: red">Không tìm thấy card mạng khả dụng</span>'
  },
  "Http Interface": {
    'en': 'Http Interface',
    'zh-cn': 'HTTP 请求网卡',
    'vi': 'Card mạng HTTP'
  },
  "Default": {
    'en': 'Default',
    'zh-cn': '默认',
    'vi': 'Mặc định'
  },
  "HttpInterfaceHelp": {
    'en': 'Bind HTTP requests to a specific network interface (similar to curl --interface). Leave empty to use the default.',
    'zh-cn': '发送 HTTP 请求时绑定指定网卡（类似 curl --interface）。留空则使用默认网卡。',
    'vi': 'Gắn kết các yêu cầu HTTP vào một card mạng cụ thể (tương tự tham số curl --interface). Chọn mặc định nếu không chỉ định.'
  },
  "Login": {
    'en': 'Login',
    'zh-cn': '登录',
    'vi': 'Đăng nhập'
  },
  "LoginInit": {
    'en': 'Login and configure as an administrator account',
    'zh-cn': '登录并配置为管理员账号',
    'vi': 'Đăng nhập và khởi tạo tài khoản quản trị'
  },
  "Logout": {
    'en': 'Logout',
    'zh-cn': '注销',
    'vi': 'Đăng xuất'
  },
  "webhookTestTooltip": {
    'en': 'Send a fake data to the Webhook URL immediately to test if the Webhook is working properly',
    'zh-cn': '立即发送一条假数据到Webhook URL，用于测试Webhook是否正常工作',
    'vi': 'Gửi ngay dữ liệu mô phỏng tới URL Webhook để kiểm tra khả năng kết nối'
  },
  "themeTooltip": {
    'en': 'Click: Switch theme<br>Long press: Restore auto mode',
    'zh-cn': '单击：切换明暗主题<br>长按：恢复自动跟随系统',
    'vi': 'Nhấn: Chuyển giao diện sáng/tối<br>Nhấn giữ: Khôi phục tự động theo hệ thống'
  },
  "extParamHelp": {
    'en': 'Optional. If you are using a Vercel Team account, please fill in the Team ID',
    'zh-cn': '可选项，如果您使用的是 Vercel 团队账户，请填写团队 ID',
    'vi': 'Tùy chọn. Điền Team ID nếu sử dụng tài khoản Vercel Team'
  },
  "Proxied": {
    'en': 'Proxy Status',
    'zh-cn': '代理状态',
    'vi': 'Trạng thái Proxy'
  },
  "proxiedDefault": {
    'en': 'Default (Keep existing / Per-domain param)',
    'zh-cn': '默认 (保持现有状态 / 按域名参数)',
    'vi': 'Mặc định (Giữ nguyên / Theo từng tên miền)'
  },
  "proxiedTrue": {
    'en': 'Enabled (Proxied)',
    'zh-cn': '开启代理 (Proxied)',
    'vi': 'Bật Proxy (Cloudflare CDN)'
  },
  "proxiedFalse": {
    'en': 'Disabled (DNS Only)',
    'zh-cn': '关闭代理 (仅 DNS 解析)',
    'vi': 'Tắt Proxy (Chỉ phân giải DNS)'
  },
  "proxiedHelp": {
    'en': 'Controls Cloudflare Proxy (Orange Cloud). Per-domain <code>?proxied=true</code> or <code>?proxied=false</code> overrides this setting; when Proxied is enabled, Cloudflare forces TTL to Auto.',
    'zh-cn': '控制 Cloudflare 代理状态（小黄云）。单个域名可附加 <code>?proxied=true</code> 或 <code>?proxied=false</code> 覆盖此设置；开启代理时 Cloudflare 会自动将 TTL 设为自动。',
    'vi': 'Điều khiển chế độ Proxy của Cloudflare. Cấu hình riêng trên từng tên miền bên dưới sẽ ghi đè thiết lập chung này; khi bật Proxy, Cloudflare tự động đặt TTL về Tự động.'
  },
  "cfDomainProxyTitle": {
    'en': 'Per-domain / subdomain Proxy',
    'zh-cn': '按域名 / 子域名设置代理',
    'vi': 'Tên miền & Proxy Cloudflare'
  },
  "domainListTitle": {
    'en': 'Domains / Subdomains',
    'zh-cn': '域名 / 子域名列表',
    'vi': 'Danh sách tên miền & Tên miền phụ'
  },
  "cfSetAllDefault": {
    'en': 'All Default',
    'zh-cn': '全部默认',
    'vi': 'Tất cả mặc định'
  },
  "cfSetAllProxied": {
    'en': 'All Proxied',
    'zh-cn': '全部代理',
    'vi': 'Bật tất cả Proxy'
  },
  "cfSetAllDnsOnly": {
    'en': 'All DNS Only',
    'zh-cn': '全部仅DNS',
    'vi': 'Chỉ DNS tất cả'
  },
  "cfDomainFollowGlobal": {
    'en': 'Follow default',
    'zh-cn': '跟随默认设置',
    'vi': 'Theo mặc định'
  },
  "cfDomainProxiedOn": {
    'en': 'Proxied (Orange)',
    'zh-cn': '开启代理 (小黄云)',
    'vi': 'Bật Proxy'
  },
  "cfDomainProxiedOff": {
    'en': 'DNS Only (Gray)',
    'zh-cn': '仅 DNS (灰云)',
    'vi': 'Chỉ DNS'
  },
  "cfDomainAddPlaceholder": {
    'en': 'e.g. example.com or sub.example.com',
    'zh-cn': '例如：example.com 或 sub.example.com',
    'vi': 'Ví dụ: example.com hoặc sub.example.com'
  },
  "cfRawToggle": {
    'en': 'Raw',
    'zh-cn': '文本模式',
    'vi': 'Văn bản thô'
  },
  "cfDomainAddBtn": {
    'en': 'Add',
    'zh-cn': '添加',
    'vi': 'Thêm'
  },
  "cfDomainEmpty": {
    'en': 'No domains yet. Enter above or add a domain/subdomain below.',
    'zh-cn': '暂无域名，可在上方输入或在下方添加域名/子域名。',
    'vi': 'Chưa có tên miền nào. Nhập tên miền hoặc tên miền phụ ở khung bên dưới để thêm.'
  },
  "cfDomainDeleteTitle": {
    'en': 'Remove domain',
    'zh-cn': '删除域名',
    'vi': 'Xóa tên miền'
  },
  "navMenuLabel": {
    'en': 'Navigation',
    'zh-cn': '功能导航',
    'vi': 'Danh mục'
  },
  "navProvider": {
    'en': 'DNS Provider',
    'zh-cn': 'DNS 服务商',
    'vi': 'Nhà cung cấp DNS'
  },
  "navIpv4": {
    'en': 'IPv4 Settings',
    'zh-cn': 'IPv4 设置',
    'vi': 'Cấu hình IPv4'
  },
  "navIpv6": {
    'en': 'IPv6 Settings',
    'zh-cn': 'IPv6 设置',
    'vi': 'Cấu hình IPv6'
  },
  "navSystem": {
    'en': 'System & Security',
    'zh-cn': '系统与安全',
    'vi': 'Hệ thống & Bảo mật'
  },
  "navWebhook": {
    'en': 'Webhook',
    'zh-cn': 'Webhook 通知',
    'vi': 'Webhook'
  },
  "navLogs": {
    'en': 'Activity Logs',
    'zh-cn': '运行日志',
    'vi': 'Nhật ký hoạt động'
  },
  "statusOn": {
    'en': 'ON',
    'zh-cn': '启用',
    'vi': 'Bật'
  },
  "statusOff": {
    'en': 'OFF',
    'zh-cn': '关闭',
    'vi': 'Tắt'
  },
  "openMenu": {
    'en': 'Open navigation menu',
    'zh-cn': '打开导航菜单',
    'vi': 'Mở menu điều hướng'
  },
  "closeMenu": {
    'en': 'Close navigation menu',
    'zh-cn': '关闭导航菜单',
    'vi': 'Đóng menu điều hướng'
  },
  "loginSubtitle": {
    'en': 'Dynamic DNS Management Console',
    'zh-cn': '动态域名解析控制台',
    'vi': 'Bảng điều khiển quản lý DNS động'
  },
  "ipApiPickerTitle": {
    'en': 'Built-in IP check APIs (click to enable/disable)',
    'zh-cn': '内置公网 IP 检测接口（点击启用/停用）',
    'vi': 'API kiểm tra IP công khai có sẵn (nhấn để bật/tắt)'
  },
  "ipApiPickerTitleCompact": {
    'en': 'Public IP APIs',
    'zh-cn': 'IP 检测接口',
    'vi': 'API kiểm tra IP'
  },
  "ipApiChooseBtn": {
    'en': 'Select APIs',
    'zh-cn': '选择接口',
    'vi': 'Chọn API'
  },
  "ipApiCollapseBtn": {
    'en': 'Done',
    'zh-cn': '收起',
    'vi': 'Thu gọn'
  },
  "ipApiEmptySelected": {
    'en': 'No IP check API selected',
    'zh-cn': '暂未选择检测接口',
    'vi': 'Chưa chọn API kiểm tra IP'
  },
  "ipApiSummaryTitle": {
    'en': 'Click to select or change IP check APIs',
    'zh-cn': '点击选择或调整公网 IP 检测接口',
    'vi': 'Nhấn để chọn hoặc thay đổi API kiểm tra IP'
  },
  "ipApiResetBtn": {
    'en': 'Reset defaults',
    'zh-cn': '恢复默认',
    'vi': 'Mặc định'
  },
  "ipApiCustomLabel": {
    'en': 'Custom APIs (optional)',
    'zh-cn': '自定义接口（可选）',
    'vi': 'API tùy chỉnh thêm (tùy chọn)'
  },
  "ipApiTestBtn": {
    'en': 'Test IP',
    'zh-cn': '测试获取 IP',
    'vi': 'Kiểm tra IP'
  },
  "ipApiTesting": {
    'en': 'Checking...',
    'zh-cn': '检测中...',
    'vi': 'Đang kiểm tra...'
  },
  "ipApiCheckAllBtn": {
    'en': 'Check all',
    'zh-cn': '检测全部',
    'vi': 'Kiểm tra tất cả'
  },
  "ipApiLegendOk": {
    'en': 'Online',
    'zh-cn': '可用',
    'vi': 'Hoạt động'
  },
  "ipApiLegendErr": {
    'en': 'Error / Unreachable',
    'zh-cn': '异常 / 不可达',
    'vi': 'Lỗi / Không kết nối'
  },
  "ipApiStatusOkPrefix": {
    'en': 'Live',
    'zh-cn': '正常',
    'vi': 'Hoạt động'
  },
  "ipApiStatusErrPrefix": {
    'en': 'Error',
    'zh-cn': '异常',
    'vi': 'Lỗi'
  },
  "ipApiStatusUnchecked": {
    'en': 'Not checked',
    'zh-cn': '未检测',
    'vi': 'Chưa kiểm tra'
  },
  "ipApiPlaceholder": {
    'en': 'Optional: enter extra API URLs (https://... or dns://resolver/domain) separated by commas',
    'zh-cn': '可选：输入其他自定义 API 地址（https://... 或 dns://...），多个以英文逗号分隔',
    'vi': 'Tùy chọn: nhập thêm URL API (https://... hoặc dns://resolver/domain), phân tách bằng dấu phẩy'
  },
  "TOTPCode": {
    'en': 'Two-factor code (6 digits)',
    'zh-cn': '两步验证码（6位数字）',
    'vi': 'Mã xác thực 2 yếu tố (6 chữ số)'
  },
  "TOTPCodePlaceholder": {
    'en': 'Enter 6-digit authenticator code',
    'zh-cn': '输入验证器中的 6 位数字',
    'vi': 'Nhập mã 6 số từ ứng dụng xác thực'
  },
  "twoFactorTitle": {
    'en': 'Two-Factor Auth (2FA)',
    'zh-cn': '两步验证 (2FA)',
    'vi': 'Xác thực 2 yếu tố (2FA)'
  },
  "twoFactorEnabled": {
    'en': 'Enabled',
    'zh-cn': '已开启',
    'vi': 'Đã bật'
  },
  "twoFactorDisabled": {
    'en': 'Disabled',
    'zh-cn': '未开启',
    'vi': 'Chưa bật'
  },
  "twoFactorSetupBtn": {
    'en': 'Setup 2FA',
    'zh-cn': '配置 2FA',
    'vi': 'Thiết lập 2FA'
  },
  "twoFactorEnableBtn": {
    'en': 'Verify & Enable',
    'zh-cn': '验证并开启',
    'vi': 'Xác minh & Bật'
  },
  "twoFactorDisableBtn": {
    'en': 'Disable 2FA',
    'zh-cn': '关闭 2FA',
    'vi': 'Tắt 2FA'
  },
  "twoFactorSecretLabel": {
    'en': 'Secret Key (Base32):',
    'zh-cn': '密钥 (Base32)：',
    'vi': 'Khóa bí mật (Base32):'
  },
  "twoFactorUriLabel": {
    'en': 'Authenticator URI (otpauth://):',
    'zh-cn': '验证器链接 (otpauth://)：',
    'vi': 'Liên kết ứng dụng xác thực (otpauth://):'
  },
  "twoFactorHelp": {
    'en': 'Scan the QR code (or add the secret key) in Google Authenticator, Bitwarden, or Authy, then enter the 6-digit code to verify.',
    'zh-cn': '使用 Google Authenticator、Bitwarden 或 Authy 等验证器扫码（或手动输入密钥），然后输入 6 位验证码即可开启。',
    'vi': 'Quét mã QR (hoặc nhập khóa bí mật) vào ứng dụng xác thực như Google Authenticator, Bitwarden, Authy..., sau đó nhập mã 6 số để kích hoạt.'
  },
  "twoFactorQrLabel": {
    'en': 'QR Code (scan with authenticator app):',
    'zh-cn': '二维码（使用验证器扫描添加）：',
    'vi': 'Mã QR (quét bằng ứng dụng xác thực):'
  },
  "recoveryEmailLabel": {
    'en': '2FA Recovery Email',
    'zh-cn': '2FA 恢复邮箱',
    'vi': 'Email khôi phục 2FA'
  },
  "recoveryEmailPlaceholder": {
    'en': 'e.g. admin@example.com',
    'zh-cn': '例如：admin@example.com',
    'vi': 'Ví dụ: admin@example.com'
  },
  "recoveryEmailHelp": {
    'en': 'Receive one-time verification codes to reset or disable 2FA if you lose your authenticator device (requires SMTP below).',
    'zh-cn': '丢失验证器设备时用于接收一次性恢复验证码，以便重置或关闭 2FA（需配合下方 SMTP 配置）。',
    'vi': 'Dùng để nhận mã xác minh khôi phục hoặc tắt 2FA khi mất thiết bị xác thực (cần cấu hình SMTP bên dưới).'
  },
  "smtpTitle": {
    'en': 'SMTP Mail Server (for 2FA recovery)',
    'zh-cn': 'SMTP 邮件服务器（用于 2FA 恢复）',
    'vi': 'Máy chủ gửi email (SMTP)'
  },
  "smtpNotConfigured": {
    'en': 'Not configured',
    'zh-cn': '未配置',
    'vi': 'Chưa cấu hình'
  },
  "smtpHostLabel": {
    'en': 'SMTP Host',
    'zh-cn': 'SMTP 服务器',
    'vi': 'Máy chủ SMTP'
  },
  "smtpPortLabel": {
    'en': 'SMTP Port',
    'zh-cn': 'SMTP 端口',
    'vi': 'Cổng SMTP'
  },
  "smtpTLSLabel": {
    'en': 'TLS Security',
    'zh-cn': 'TLS 加密方式',
    'vi': 'Bảo mật TLS'
  },
  "smtpTLSStartTLS": {
    'en': 'STARTTLS (recommended, port 587)',
    'zh-cn': 'STARTTLS（推荐，587 端口）',
    'vi': 'STARTTLS (khuyên dùng, cổng 587)'
  },
  "smtpTLSSSL": {
    'en': 'SSL / TLS (port 465)',
    'zh-cn': 'SSL / TLS（465 端口）',
    'vi': 'SSL / TLS (cổng 465)'
  },
  "smtpTLSNone": {
    'en': 'No encryption (port 25)',
    'zh-cn': '不加密（25 端口）',
    'vi': 'Không mã hóa (cổng 25)'
  },
  "smtpUsernameLabel": {
    'en': 'SMTP Username',
    'zh-cn': 'SMTP 用户名',
    'vi': 'Tài khoản SMTP'
  },
  "smtpPasswordLabel": {
    'en': 'SMTP Password',
    'zh-cn': 'SMTP 密码 / 授权码',
    'vi': 'Mật khẩu SMTP'
  },
  "smtpPasswordSavedPlaceholder": {
    'en': 'Saved (leave blank to keep unchanged)',
    'zh-cn': '已保存（留空表示不修改）',
    'vi': 'Đã lưu (để trống nếu giữ nguyên)'
  },
  "smtpFromLabel": {
    'en': 'Sender Email (From)',
    'zh-cn': '发件人邮箱 (From)',
    'vi': 'Email người gửi (From)'
  },
  "smtpTestBtn": {
    'en': 'Send Test Email',
    'zh-cn': '发送测试邮件',
    'vi': 'Gửi email thử nghiệm'
  },
  "smtpHelp": {
    'en': 'Use an App Password if sending through Gmail, Outlook, or Zoho. Click Save after testing to persist.',
    'zh-cn': '使用 Gmail、Outlook、QQ 等邮箱时请填写应用专用密码或授权码，测试成功后请点击保存配置。',
    'vi': 'Sử dụng mật khẩu ứng dụng (App Password) khi gửi qua Gmail, Outlook hoặc Zoho. Lưu cấu hình sau khi kiểm tra thành công.'
  },
  "forgotTotpLink": {
    'en': 'Forgot 2FA code? Recover via email',
    'zh-cn': '忘记 2FA 验证码？通过邮箱恢复',
    'vi': 'Quên mã 2FA? Khôi phục qua email'
  },
  "recoveryCodeLabel": {
    'en': 'Email Recovery Code (8 digits)',
    'zh-cn': '邮箱恢复验证码（8位数字）',
    'vi': 'Mã khôi phục từ email (8 chữ số)'
  },
  "recoveryCodePlaceholder": {
    'en': 'Enter 8-digit code from email',
    'zh-cn': '输入邮件中的 8 位验证码',
    'vi': 'Nhập mã 8 chữ số trong email'
  },
  "recoveryDisableBtn": {
    'en': 'Disable 2FA & Login',
    'zh-cn': '关闭 2FA 并登录',
    'vi': 'Tắt 2FA & đăng nhập'
  },
  "recoveryRekeyBtn": {
    'en': 'Reset & New 2FA QR',
    'zh-cn': '重置并生成新 2FA 二维码',
    'vi': 'Cấp lại QR 2FA mới'
  },
  "recoveryResendBtn": {
    'en': 'Resend email code',
    'zh-cn': '重新发送验证码',
    'vi': 'Gửi lại mã qua email'
  },
  "recoveryBackBtn": {
    'en': 'Back to 2FA login',
    'zh-cn': '返回 2FA 登录',
    'vi': 'Quay lại nhập mã 2FA'
  },
  "recoveryRekeyHelp": {
    'en': 'Old 2FA has been cleared. Scan the new QR code below and enter the 6-digit code to re-enable 2FA.',
    'zh-cn': '原 2FA 已清除。请扫描下方新二维码并输入 6 位验证码重新开启 2FA。',
    'vi': 'Mã 2FA cũ đã được hủy. Quét mã QR mới bên dưới và nhập mã 6 chữ số để bật lại 2FA.'
  },
  "recoveryRekeyFinishBtn": {
    'en': 'Enable New 2FA & Enter Console',
    'zh-cn': '开启新 2FA 并进入控制台',
    'vi': 'Kích hoạt 2FA mới & vào trang'
  },
  "recoveryEnterDashboardBtn": {
    'en': 'Skip, continue with 2FA disabled',
    'zh-cn': '暂不开启，直接进入控制台',
    'vi': 'Bỏ qua, vào trang quản trị (đã tắt 2FA)'
  },
  "sidebarPublicIpTitle": {
    'en': 'Public IP',
    'zh-cn': '公网 IP',
    'vi': 'IP công khai'
  },
  "sidebarRefreshIp": {
    'en': 'Refresh public IP',
    'zh-cn': '刷新公网 IP',
    'vi': 'Làm mới IP công khai'
  },
  "sidebarIpCopied": {
    'en': 'IP address copied to clipboard',
    'zh-cn': '已复制 IP 地址',
    'vi': 'Đã sao chép địa chỉ IP'
  },
  "sidebarIpUpdatedLabel": {
    'en': 'Updated:',
    'zh-cn': '更新:',
    'vi': 'Cập nhật:'
  },
  "TOTPCodeOrBackup": {
    'en': '2FA Code or Backup Code',
    'zh-cn': '两步验证码或备用恢复码',
    'vi': 'Mã xác thực 2FA hoặc mã dự phòng'
  },
  "TOTPCodeOrBackupPlaceholder": {
    'en': '6-digit code or XXXX-XXXX backup code',
    'zh-cn': '输入 6 位验证码或 XXXX-XXXX 备用码',
    'vi': 'Nhập mã 6 số hoặc mã dự phòng XXXX-XXXX'
  },
  "runNowBtn": {
    'en': 'Sync now',
    'zh-cn': '立即同步',
    'vi': 'Đồng bộ ngay'
  },
  "syncRunningText": {
    'en': 'Syncing...',
    'zh-cn': '同步中...',
    'vi': 'Đang đồng bộ...'
  },
  "syncNextLabel": {
    'en': 'Next:',
    'zh-cn': '下次:',
    'vi': 'Kế tiếp:'
  },
  "twoFactorRegenBackupBtn": {
    'en': 'Regenerate backup codes',
    'zh-cn': '重新生成备用码',
    'vi': 'Tạo mã dự phòng mới'
  },
  "twoFactorBackupHint": {
    'en': 'Each backup code can be used once if your authenticator is lost.',
    'zh-cn': '每个备用恢复码仅可使用一次。',
    'vi': 'Mỗi mã dự phòng chỉ dùng một lần khi mất thiết bị xác thực.'
  },
  "twoFactorBackupCount": {
    'en': 'Backup codes left:',
    'zh-cn': '剩余备用码:',
    'vi': 'Mã dự phòng còn lại:'
  },
  "twoFactorBackupTitle": {
    'en': 'Emergency backup codes (save now, shown once)',
    'zh-cn': '紧急备用恢复码（仅显示一次，请妥善保存）',
    'vi': 'Mã dự phòng khẩn cấp (lưu lại ngay, chỉ hiển thị một lần)'
  },
  "copyBtn": {
    'en': 'Copy',
    'zh-cn': '复制',
    'vi': 'Sao chép'
  },
  "copiedMsg": {
    'en': 'Copied to clipboard',
    'zh-cn': '已复制',
    'vi': 'Đã sao chép vào bộ nhớ tạm'
  },
  "notifyEmailLabel": {
    'en': 'Send email alert on DNS update or repeated failures',
    'zh-cn': 'DNS 更新或连续失败时发送邮件通知',
    'vi': 'Gửi email cảnh báo khi DDNS cập nhật hoặc lỗi liên tiếp'
  },
  "sessionsTitle": {
    'en': 'Active login sessions',
    'zh-cn': '活跃登录会话',
    'vi': 'Phiên đăng nhập đang hoạt động'
  },
  "refreshBtn": {
    'en': 'Refresh',
    'zh-cn': '刷新',
    'vi': 'Làm mới'
  },
  "revokeOtherSessionsBtn": {
    'en': 'Sign out other devices',
    'zh-cn': '注销其他设备',
    'vi': 'Đăng xuất thiết bị khác'
  },
  "sessionCurrentBadge": {
    'en': 'Current',
    'zh-cn': '当前设备',
    'vi': 'Hiện tại'
  },
  "sessionRevokeBtn": {
    'en': 'Sign out',
    'zh-cn': '注销',
    'vi': 'Thu hồi'
  },
  "sessionsEmpty": {
    'en': 'No active sessions recorded.',
    'zh-cn': '暂无活跃会话记录。',
    'vi': 'Chưa có phiên hoạt động.'
  },
  "backupTitle": {
    'en': 'Backup & Restore configuration',
    'zh-cn': '配置备份与恢复',
    'vi': 'Sao lưu & Khôi phục cấu hình'
  },
  "exportIncludeSecretsLabel": {
    'en': 'Include API secrets & SMTP password in export',
    'zh-cn': '导出时包含 API 密钥与 SMTP 密码',
    'vi': 'Bao gồm khóa API và mật khẩu SMTP khi xuất tệp'
  },
  "exportConfigBtn": {
    'en': 'Export (.json)',
    'zh-cn': '导出配置 (.json)',
    'vi': 'Xuất cấu hình (.json)'
  },
  "importConfigBtn": {
    'en': 'Import (.json)',
    'zh-cn': '导入配置 (.json)',
    'vi': 'Nhập cấu hình (.json)'
  },
  "backupHelp": {
    'en': 'Backups never export login passwords, 2FA secrets, or encryption keys.',
    'zh-cn': '备份文件永远不会导出登录密码、2FA 密钥或系统加密密钥。',
    'vi': 'Tệp sao lưu không bao giờ xuất mật khẩu đăng nhập, khóa 2FA hoặc khóa mã hóa hệ thống.'
  },
  "importSuccessMsg": {
    'en': 'Configuration imported and saved',
    'zh-cn': '配置已导入并保存',
    'vi': 'Đã nhập và lưu cấu hình thành công'
  },
  "logSearchPlaceholder": {
    'en': 'Search logs...',
    'zh-cn': '搜索日志...',
    'vi': 'Tìm trong nhật ký...'
  },
  "logFilterAll": {
    'en': 'All',
    'zh-cn': '全部',
    'vi': 'Tất cả'
  },
  "logFilterSuccess": {
    'en': 'Success',
    'zh-cn': '成功',
    'vi': 'Thành công'
  },
  "logFilterError": {
    'en': 'Errors',
    'zh-cn': '错误 / 失败',
    'vi': 'Lỗi / Thất bại'
  },
  "logDownloadBtn": {
    'en': 'Download',
    'zh-cn': '下载',
    'vi': 'Tải xuống'
  },
};

const getCurrentLang = () => {
  const serverLang = window.__DDNS_PRO_LANG__ || document.querySelector('meta[name="ddns-pro-lang"]')?.content;
  if (serverLang) {
    return String(serverLang).replaceAll('_', '-').toLowerCase();
  }
  return localStorage.getItem('lang') || 'vi';
};

const getLocalLang = (langs) => {
  const langValue = getCurrentLang();
  if (langs.includes(langValue)) {
    return langValue;
  }
  if (langs.includes(langValue.split('-')[0])) {
    return langValue.split('-')[0];
  }
  for (const l of langs) {
    if (l.split('-')[0] === langValue.split('-')[0]) {
      return l;
    }
  }
  if (langs.includes('vi')) {
    return 'vi';
  }
  if (langs.includes('en')) {
    return 'en';
  }
  return langs[0];
}

const i18n = (keyOrLangDict) => {
  let key = keyOrLangDict;
  let langDict = keyOrLangDict;
  if (typeof keyOrLangDict === 'string') {
    langDict = I18N_MAP[keyOrLangDict];
  } else {
    key = null;
  }
  if (!langDict) {
    console.warn(`i18n: No translation for key "${key}"`);
    return key;
  }
  const lang = getLocalLang(Object.keys(langDict));
  if (lang in langDict) {
    return langDict[lang];
  }
  console.warn(`i18n: No such language "${lang}" in langDict ${langDict}`);
  return key;
}

const convertDom = (dom = document) => {
  dom.querySelectorAll('[data-i18n]').forEach(el => {
    const key = el.dataset.i18n;
    el.textContent = i18n(key);
  });
  dom.querySelectorAll('[data-i18n-html]').forEach(el => {
    const key = el.dataset.i18nHtml;
    el.innerHTML = i18n(key);
  });
  dom.querySelectorAll('[data-i18n-attr]').forEach(el => {
    el.dataset.i18nAttr.split(',').forEach(item => {
      let [attr, key] = item.split(':');
      attr = attr.trim();
      key = key || el.getAttribute(attr);
      el.setAttribute(attr, i18n(key));
    });
  });
}

document.addEventListener('DOMContentLoaded', () => { convertDom(); });
