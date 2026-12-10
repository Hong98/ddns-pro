  const __ddnsProLang = document.querySelector('meta[name="ddns-pro-lang"]')?.content || "vi";

  const ACTIVE_SECTION_STORAGE_KEY = DDNS_ACTIVE_SECTION_KEY;
  const ACTIVE_CONFIG_INDEX_STORAGE_KEY = DDNS_ACTIVE_CONFIG_KEY;
  const shouldRestoreTabOnLoad = isPageReloadNavigation();
  if (!shouldRestoreTabOnLoad) {
    clearTabSessionState();
  }
  let configIndex = -1;
  let dnsConf = [];
  let activeSection = "provider";
  let loadActiveSessions = async () => {};
  const globalConf = {
    NotAllowWanAccess: document.getElementById("NotAllowWanAccess").checked,
    Username: document.getElementById("Username").value,
    Password: document.getElementById("Password").value,
    Email: document.getElementById("Email")?.value || "",
    SMTPHost: document.getElementById("SMTPHost")?.value || "",
    SMTPPort: parseInt(document.getElementById("SMTPPort")?.value || "0", 10) || 0,
    SMTPUsername: document.getElementById("SMTPUsername")?.value || "",
    SMTPPassword: document.getElementById("SMTPPassword")?.value || "",
    SMTPFrom: document.getElementById("SMTPFrom")?.value || "",
    SMTPTLSMode: document.getElementById("SMTPTLSMode")?.value || "starttls",
    Lang: __ddnsProLang,
    NotifyEmail: Boolean(document.getElementById("NotifyEmail")?.checked),
    WebhookURL: document.getElementById("WebhookURL").value,
    WebhookRequestBody: document.getElementById("WebhookRequestBody").value,
    WebhookHeaders: document.getElementById("WebhookHeaders").value,
  };
  const defaultDnsConf = {
    Name: "",
    DnsID: "",
    DnsName: "alidns",
    DnsSecret: "",
    DnsExtParam: "",
    DnsProxied: "",
    HttpInterface: "",
    Ipv4Cmd: "",
    Ipv4Domains: "",
    Ipv4Enable: true,
    Ipv4GetType: "url",
    Ipv4NetInterface: "",
    Ipv4Url: i18n({
      "en": "https://1.1.1.1/cdn-cgi/trace, https://api.ipify.org, https://ipv4.icanhazip.com, https://checkip.amazonaws.com",
      "zh-cn": "https://ddns.oray.com/checkip, https://ip.3322.net, https://4.ipw.cn, https://v4.yinghualuo.cn/bejson, https://myip.ipip.net",
      "vi": "https://1.1.1.1/cdn-cgi/trace, https://api.ipify.org, https://ipv4.icanhazip.com, https://checkip.amazonaws.com",
    }),
    Ipv6Cmd: "",
    Ipv6Domains: "",
    Ipv6Enable: true,
    Ipv6GetType: "netInterface",
    Ipv6NetInterface: "",
    Ipv6Reg: "",
    Ipv6Url: i18n({
      "en": "https://cloudflare.com/cdn-cgi/trace, https://api64.ipify.org, https://ipv6.icanhazip.com, https://v6.ident.me",
      "zh-cn": "https://speed.neu6.edu.cn/getIP.php, https://v6.ident.me, https://6.ipw.cn, https://v6.yinghualuo.cn/bejson",
      "vi": "https://cloudflare.com/cdn-cgi/trace, https://api64.ipify.org, https://ipv6.icanhazip.com, https://v6.ident.me",
    }),
    TTL: "",
  };

  const $appSidebar = document.getElementById("appSidebar");
  const $sidebarBackdrop = document.getElementById("sidebarBackdrop");
  const $sidebarToggleBtn = document.getElementById("sidebarToggleBtn");
  const $sidebarCloseBtn = document.getElementById("sidebarCloseBtn");

  function setSidebarOpen(open) {
    $appSidebar.classList.toggle("is-open", open);
    $sidebarBackdrop.classList.toggle("is-open", open);
    document.body.classList.toggle("sidebar-open", open);
    $sidebarToggleBtn?.setAttribute("aria-expanded", open ? "true" : "false");
  }

  $sidebarToggleBtn?.addEventListener("click", () => {
    setSidebarOpen(!$appSidebar.classList.contains("is-open"));
  });

  $sidebarCloseBtn?.addEventListener("click", () => {
    setSidebarOpen(false);
  });

  // Strict mousedown + mouseup backdrop close to avoid closing while dragging
  let sidebarBackdropMouseDownTarget = null;
  $sidebarBackdrop?.addEventListener("mousedown", e => {
    sidebarBackdropMouseDownTarget = e.target;
  });
  $sidebarBackdrop?.addEventListener("mouseup", e => {
    if (sidebarBackdropMouseDownTarget === $sidebarBackdrop && e.target === $sidebarBackdrop) {
      setSidebarOpen(false);
    }
    sidebarBackdropMouseDownTarget = null;
  });

  document.addEventListener("keydown", e => {
    if (e.key === "Escape" && $appSidebar.classList.contains("is-open")) {
      setSidebarOpen(false);
    }
  });

  function isValidSection(sectionName) {
    return Boolean(sectionName && Array.from(document.querySelectorAll(".section-panel[data-section-panel]"))
      .some($panel => $panel.getAttribute("data-section-panel") === sectionName));
  }

  function switchSection(sectionName, persist = true) {
    if (!isValidSection(sectionName)) {
      sectionName = "provider";
    }
    activeSection = sectionName;
    if (persist) {
      setTabSessionItem(ACTIVE_SECTION_STORAGE_KEY, sectionName);
    }
    document.querySelectorAll(".sidebar-nav__item[data-section]").forEach($btn => {
      $btn.classList.toggle("is-active", $btn.getAttribute("data-section") === sectionName);
    });
    document.querySelectorAll(".section-panel[data-section-panel]").forEach($panel => {
      $panel.classList.toggle("is-active", $panel.getAttribute("data-section-panel") === sectionName);
    });
    if (sectionName === "logs") {
      const $logsBtn = document.getElementById("logsBtn");
      $logsBtn.classList.remove("unread");
      $logsBtn.dataset.title = "";
      renderFilteredLogs();
      const $logs = document.getElementById("logs");
      $logs.scrollTop = $logs.scrollHeight;
    }
    if (sectionName === "system" && typeof loadActiveSessions === "function") {
      loadActiveSessions();
    }
    if (window.innerWidth < 992) {
      setSidebarOpen(false);
    }
  }

  document.querySelectorAll(".sidebar-nav__item[data-section]").forEach($btn => {
    $btn.addEventListener("click", () => {
      switchSection($btn.getAttribute("data-section"));
    });
  });

  if (shouldRestoreTabOnLoad) {
    const savedSection = getTabSessionItem(ACTIVE_SECTION_STORAGE_KEY);
    if (savedSection && isValidSection(savedSection)) {
      switchSection(savedSection, false);
    }
  }

  let publicIpSnapshots = [];
  let lastRenderedIp = { v4: "", v6: "" };
  let lastRenderedConfigIdx = -1;
  let autoRefreshedPublicIpOnce = false;

  function renderSidebarPublicIP() {
    const $v4Row = document.getElementById("sidebarIpv4Row");
    const $v6Row = document.getElementById("sidebarIpv6Row");
    const $v4Val = document.getElementById("sidebarIpv4Value");
    const $v6Val = document.getElementById("sidebarIpv6Value");
    const $meta = document.getElementById("sidebarIpUpdatedAt");
    if (!$v4Val || !$v6Val) return;

    const item = publicIpSnapshots[configIndex] || publicIpSnapshots[0] || null;
    const activeConf = dnsConf[configIndex] || null;
    const v4Enabled = item ? item.ipv4Enable : Boolean(activeConf?.Ipv4Enable);
    const v6Enabled = item ? item.ipv6Enable : Boolean(activeConf?.Ipv6Enable);
    const v4Text = v4Enabled ? (item?.ipv4 || "—") : i18n("statusOff");
    const v6Text = v6Enabled ? (item?.ipv6 || "—") : i18n("statusOff");

    const sameConfig = lastRenderedConfigIdx === configIndex;
    const v4Changed = sameConfig && lastRenderedIp.v4 && item?.ipv4 && lastRenderedIp.v4 !== item.ipv4;
    const v6Changed = sameConfig && lastRenderedIp.v6 && item?.ipv6 && lastRenderedIp.v6 !== item.ipv6;
    lastRenderedConfigIdx = configIndex;
    lastRenderedIp.v4 = item?.ipv4 || "";
    lastRenderedIp.v6 = item?.ipv6 || "";

    $v4Row?.classList.toggle("is-disabled", !v4Enabled);
    $v6Row?.classList.toggle("is-disabled", !v6Enabled);
    $v4Val.textContent = v4Text;
    $v4Val.disabled = !(v4Enabled && item?.ipv4);
    $v4Val.title = v4Enabled && item?.ipv4 ? item.ipv4 : "";
    $v6Val.textContent = v6Text;
    $v6Val.disabled = !(v6Enabled && item?.ipv6);
    $v6Val.title = v6Enabled && item?.ipv6 ? item.ipv6 : "";

    if (v4Changed && $v4Row) {
      $v4Row.classList.add("is-updated");
      setTimeout(() => $v4Row.classList.remove("is-updated"), 1600);
    }
    if (v6Changed && $v6Row) {
      $v6Row.classList.add("is-updated");
      setTimeout(() => $v6Row.classList.remove("is-updated"), 1600);
    }

    if ($meta) {
      if (item && item.updatedAt > 0) {
        const dt = new Date(item.updatedAt * 1000);
        const timeStr = dt.toLocaleTimeString([], { hour: "2-digit", minute: "2-digit", second: "2-digit" });
        $meta.textContent = `${i18n("sidebarIpUpdatedLabel")} ${timeStr}`;
        $meta.style.display = "";
      } else {
        $meta.style.display = "none";
      }
    }
  }

  function syncIpStatusPills() {
    const v4Enabled = document.getElementById("Ipv4Enable")?.checked;
    const v6Enabled = document.getElementById("Ipv6Enable")?.checked;
    const $v4Pill = document.getElementById("ipv4StatusPill");
    const $v6Pill = document.getElementById("ipv6StatusPill");
    if ($v4Pill) {
      $v4Pill.textContent = i18n(v4Enabled ? "statusOn" : "statusOff");
      $v4Pill.classList.toggle("is-on", Boolean(v4Enabled));
    }
    if ($v6Pill) {
      $v6Pill.textContent = i18n(v6Enabled ? "statusOn" : "statusOff");
      $v6Pill.classList.toggle("is-on", Boolean(v6Enabled));
    }
    renderSidebarPublicIP();
  }

  document.getElementById("Ipv4Enable")?.addEventListener("change", syncIpStatusPills);
  document.getElementById("Ipv6Enable")?.addEventListener("change", syncIpStatusPills);

  // 生成DNS下拉选项
  const $dnsSelector = document.getElementById("DnsSelector");
  for (const key in DNS_PROVIDERS) {
    const value = DNS_PROVIDERS[key];
    const $opt = document.createElement("option");
    $opt.value = key;
    $opt.textContent = i18n(value.name);
    $dnsSelector.appendChild($opt);
  }

  // 同步当前 DNS 提供商专属字段的显示状态
  function syncProviderFields(dnsInfo) {
    const $dnsExtParamRow = document.getElementById("DnsExtParamRow");
    const $dnsExtParamLabel = document.getElementById("dnsExtParamLabel");
    const $dnsExtParamHelp = document.getElementById("dnsExtParamHelp");
    const $dnsProxiedRow = document.getElementById("DnsProxiedRow");

    if (dnsInfo && dnsInfo.extParamLabel) {
      $dnsExtParamRow.style.display = "";
      $dnsExtParamLabel.innerHTML = dnsInfo.extParamLabel;
      $dnsExtParamHelp.innerHTML = i18n(dnsInfo.extParamHelpHtml);
    } else {
      $dnsExtParamRow.style.display = "none";
    }

    if (dnsInfo && dnsInfo.supportProxied) {
      $dnsProxiedRow.style.display = "";
    } else {
      $dnsProxiedRow.style.display = "none";
    }
    syncCfProxyBoxes(dnsInfo);
  }

  function applyDnsProviderUI(providerKey) {
    const dnsInfo = DNS_PROVIDERS[providerKey];
    if (!dnsInfo) {
      return;
    }
    const $dnsIDRow = document.getElementById("DnsIDRow");
    $dnsIDRow.style.display = dnsInfo.idLabel ? "" : "none";
    document.getElementById("dnsIdLabel").innerHTML = dnsInfo.idLabel;
    document.getElementById("dnsSecretLabel").innerHTML = dnsInfo.secretLabel;
    document.getElementById("dnsHelp").innerHTML = i18n(dnsInfo.helpHtml);
    syncProviderFields(dnsInfo);
    const $indexOpt = document.getElementById(`index_${configIndex}`);
    if ($indexOpt) {
      $indexOpt.textContent = getConfName(configIndex, providerKey);
    }
  }

  $dnsSelector.addEventListener("change", e => {
    dnsConf[configIndex].DnsName = e.target.value;
    applyDnsProviderUI(e.target.value);
  });

  // formDnsConf中的表单项值改变时，更新dnsConf
  document.querySelectorAll("#formDnsConf [name]").forEach($e => {
    const name = $e.getAttribute("name");
    switch ($e.getAttribute("type")) {
      case "checkbox":
        $e.addEventListener('change', e => {
          dnsConf[configIndex][name] = e.target.checked;
        });
        break;
      default:
        $e.addEventListener('input', e => {
          dnsConf[configIndex][name] = e.target.value;
        });
        break;
    }
  });

  // formGlobal中的表单项值改变时，更新globalConf
  document.querySelectorAll("#formGlobal [name]").forEach($e => {
    const name = $e.getAttribute("name");
    switch ($e.getAttribute("type")) {
      case "checkbox":
        $e.addEventListener('change', e => {
          globalConf[name] = e.target.checked;
        });
        break;
      default:
        $e.addEventListener($e.tagName === "SELECT" ? 'change' : 'input', e => {
          globalConf[name] = name === "SMTPPort" ? (parseInt(e.target.value || "0", 10) || 0) : e.target.value;
        });
        break;
    }
  });

  document.getElementById("SMTPHost")?.addEventListener("input", e => {
    const $pill = document.getElementById("smtpStatusPill");
    if (!$pill) return;
    const hostVal = (e.target.value || "").trim();
    $pill.classList.toggle("is-on", Boolean(hostVal));
    $pill.textContent = hostVal || i18n("smtpNotConfigured");
  });

  // 处理切换IP获取方式时的UI变化
  document.querySelectorAll('[name=Ipv4GetType], [name=Ipv6GetType]').forEach($input => {
    $input.addEventListener('click', e => {
      const $target = e.target;
      const $group = $target.closest('.form-group');
      const $card = $target.closest('.portlet__body');
      $card.querySelectorAll('[data-visible]').forEach($el => {
        $el.style.display = "none";
      });
      $card.querySelectorAll(`[data-visible=${$target.value}]`).forEach($el => {
        $el.style.display = "";
      });
      const $curInput = $group.querySelector(`[data-visible=${$target.value}]`);
      const targetInputId = $curInput?.id || $curInput?.querySelector("input, select")?.id || "";
      if (targetInputId) {
        $group.querySelector('[data-i18n="Get IP method"]').setAttribute('for', targetInputId);
      }
    });
  });

  const SKIPPED_NAMES = ["Name"];

  function showConf(idx) {
    const conf = dnsConf[idx] ?? {};
    for (const name in conf) {
      if (SKIPPED_NAMES.includes(name)) {
        continue;
      }

      const $e = document.querySelector(`[name=${name}]`);
      if (!$e) {
        continue;
      }
      switch ($e.getAttribute("type")) {
        case "checkbox":
          $e.checked = conf[name];
          break;
        case "radio":
          document.querySelector(`[name=${name}][value=${conf[name]}]`).click();
          break;
        default:
          if ($e.tagName === "SELECT" &&
            $e.querySelector(`option[value="${conf[name]}"]`) === null) {
            $e.value = $e.querySelector("option")?.value;
            conf[name] = $e.value || "";
          }
          $e.value = conf[name];
          break;
      }
    }
    applyDnsProviderUI(conf.DnsName);
    syncDomainFields();
    syncIpStatusPills();
    syncAllIpApiPickers();
  }

  function reloadConf(jsonConf) {
    try {
      dnsConf = JSON.parse(jsonConf);
      if (dnsConf.length === 0) {
        console.warn("dnsConf is empty, add defaultDnsConf");
        dnsConf.push({ ...defaultDnsConf });
      }
    } catch (e) {
      alert("error: " + e.toString());
      return;
    }

    const $index = document.getElementById("index");
    $index.innerHTML = "";
    for (let i = 0; i < dnsConf.length; i++) {
      appendConfigToIndex(i);
    }
    if (configIndex < 0) {
      const savedIndex = shouldRestoreTabOnLoad
        ? parseInt(getTabSessionItem(ACTIVE_CONFIG_INDEX_STORAGE_KEY), 10)
        : NaN;
      if (!Number.isNaN(savedIndex) && savedIndex >= 0 && savedIndex < dnsConf.length) {
        configIndex = savedIndex;
      } else {
        configIndex = 0;
      }
    } else {
      configIndex = Math.min(configIndex, dnsConf.length - 1);
    }
    setTabSessionItem(ACTIVE_CONFIG_INDEX_STORAGE_KEY, configIndex);
    $index.value = configIndex;
    showConf(configIndex);
  }

  function appendConfigToIndex(idx) {
    const $index = document.getElementById('index');

    const $option = document.createElement('option');
    $option.id = `index_${idx}`;
    $option.value = String(idx);
    $option.textContent = getConfName(idx);
    $index.append($option);
  }

  function formatProviderLabel(providerKey) {
    const raw = (DNS_PROVIDERS[providerKey]?.name ? i18n(DNS_PROVIDERS[providerKey].name) : "") || providerKey || "";
    const trimmed = String(raw).trim();
    return trimmed ? trimmed.charAt(0).toUpperCase() + trimmed.slice(1) : "";
  }

  function getConfName(idx, _default = dnsConf[idx].DnsName) {
    return dnsConf[idx].Name || `${idx + 1} - ${formatProviderLabel(_default)}`;
  }

  const normalizeUiLang = (lang) => {
    const lower = String(lang || "").toLowerCase();
    if (lower.startsWith("zh")) return "zh";
    if (lower.startsWith("en")) return "en";
    return "vi";
  };

  const $langSelect = document.getElementById("langSelect");
  $langSelect.value = normalizeUiLang(globalConf.Lang);
  $langSelect.addEventListener('change', async () => {
    const previousLang = normalizeUiLang(globalConf.Lang);
    const nextLang = $langSelect.value;
    $langSelect.disabled = true;
    try {
      const resp = await request.post("./setLang", { Lang: nextLang });
      if (resp.result !== "ok") {
        $langSelect.value = previousLang;
        showMessage({
          content: resp.result,
          type: "error",
          duration: 5000,
        });
        return;
      }
      globalConf.Lang = resp.lang;
      localStorage.setItem('lang', resp.lang);
      window.location.reload();
    } catch (err) {
      $langSelect.value = previousLang;
      showMessage({
        content: err.toString(),
        type: "error",
        duration: 5000,
      });
    } finally {
      $langSelect.disabled = false;
    }
  });

  document.getElementById("addBtn").addEventListener('click', e => {
    e.preventDefault();
    configIndex = dnsConf.length;
    dnsConf[configIndex] = { ...defaultDnsConf };

    appendConfigToIndex(configIndex);

    document.getElementById("index").value = configIndex;
    setTabSessionItem(ACTIVE_CONFIG_INDEX_STORAGE_KEY, configIndex);
    showConf(configIndex);
  });

  document.getElementById("renameBtn").addEventListener('click', e => {
    e.preventDefault();

    const newName = prompt(i18n("RenameHelp"));
    if (newName) {
      dnsConf[configIndex].Name = newName;
      document.getElementById(`index_${configIndex}`).textContent = newName;
    }
  });

  document.getElementById("delBtn").addEventListener('click', e => {
    e.preventDefault();
    const $index = document.getElementById("index");
    $index.options[configIndex].disabled = true;
    $index.options[configIndex].text = `${configIndex + 1} - ${i18n("Deleted")}`;
    dnsConf[configIndex] = null;
    while (dnsConf[configIndex] === null && configIndex >= 0) {
      configIndex--;
    }
    if (configIndex >= 0) {
      $index.value = configIndex;
      setTabSessionItem(ACTIVE_CONFIG_INDEX_STORAGE_KEY, configIndex);
      showConf(configIndex);
    } else {
      document.getElementById("addBtn").click();
    }
  });

  document.querySelectorAll(".submit_btn").forEach($el => {
    $el.addEventListener('click', async e => {
      e.preventDefault();
      if (!DNS_PROVIDERS[dnsConf[configIndex].DnsName].idLabel) {
        dnsConf[configIndex].DnsID = "";
      }
      if (!DNS_PROVIDERS[dnsConf[configIndex].DnsName].supportProxied) {
        dnsConf[configIndex].DnsProxied = "";
      }
      setBtnLoading($el, true);
      try {
        const resp = await request.post("./save", {
          ...globalConf,
          SMTPPort: parseInt(globalConf.SMTPPort || "0", 10) || 0,
          DnsConf: dnsConf
        });
        if (resp.result !== "ok") {
          showMessage({
            content: resp.result,
            type: "error",
            duration: 5000,
          });
        } else {
          if (resp.csrfToken) {
            const $csrfMeta = document.querySelector('meta[name="csrf-token"]');
            if ($csrfMeta) {
              $csrfMeta.setAttribute("content", resp.csrfToken);
            }
            loadActiveSessions();
          }
          showMessage({
            content: i18n({
              "en": "Successfully saved",
              "zh-cn": "保存成功",
              "vi": "Lưu cấu hình thành công",
            }),
            type: "success",
            duration: 1500,
          });
          reloadConf(resp.dnsConf);
          setTimeout(() => fetchPublicIP(), 1200);
        }
      } catch (err) {
        showMessage({
          content: err.toString(),
          type: "error",
          duration: 5000,
        });
      } finally {
        setBtnLoading($el, false);
      }
    });
  });

  document.getElementById("index").addEventListener('change', e => {
    configIndex = parseInt(e.target.value);
    setTabSessionItem(ACTIVE_CONFIG_INDEX_STORAGE_KEY, configIndex);
    showConf(configIndex);
    renderSidebarPublicIP();
  });

  const DOMAIN_ROWS_COLLAPSED = 3;
  const DOMAIN_ROWS_EXPANDED_MAX = 20;

  function domainLineCount(value) {
    if (!value) {
      return 1;
    }
    return value.split(/\r\n|\r|\n/).length;
  }

  function syncDomainField(field) {
    const textarea = field.querySelector("textarea");
    const button = field.querySelector(".domains-expand");
    if (!textarea || !button) {
      return;
    }
    const expanded = button.getAttribute("aria-expanded") === "true";
    if (!expanded) {
      textarea.rows = DOMAIN_ROWS_COLLAPSED;
      return;
    }
    const lines = domainLineCount(textarea.value);
    textarea.rows = Math.min(Math.max(lines, DOMAIN_ROWS_COLLAPSED), DOMAIN_ROWS_EXPANDED_MAX);
  }

  function syncDomainFields() {
    document.querySelectorAll(".domains-field").forEach(syncDomainField);
  }

  function setDomainExpanded(button, expanded) {
    const label = i18n(expanded ? "Collapse" : "Expand");
    const tip = window.tooltips && window.tooltips[button.id];
    if (tip) {
      tip.originalTitle = label;
      tip.hide();
    }
    button.title = label;
    button.setAttribute("aria-expanded", expanded ? "true" : "false");
    button.setAttribute("aria-label", label);
    syncDomainField(button.closest(".domains-field"));
  }

  document.querySelectorAll(".domains-expand").forEach(button => {
    const field = button.closest(".domains-field");
    button.addEventListener("click", () => {
      setDomainExpanded(button, button.getAttribute("aria-expanded") !== "true");
    });
    field.querySelector("textarea").addEventListener("input", () => syncDomainField(field));
  });

  function parseDomainLine(rawLine) {
    const trimmed = (rawLine || "").trim();
    const qIdx = trimmed.indexOf("?");
    if (qIdx === -1) {
      return { domain: trimmed, proxied: "", otherParams: "" };
    }
    const domain = trimmed.slice(0, qIdx).trim();
    const query = trimmed.slice(qIdx + 1).trim();
    const params = new URLSearchParams(query);
    let proxied = "";
    if (params.has("proxied")) {
      const val = (params.get("proxied") || "").trim().toLowerCase();
      proxied = val === "true" ? "true" : "false";
      params.delete("proxied");
    }
    return { domain, proxied, otherParams: params.toString() };
  }

  function buildDomainLine(item) {
    const cleanDomain = (item.domain || "").trim();
    if (!cleanDomain) {
      return "";
    }
    const params = new URLSearchParams(item.otherParams || "");
    if (item.proxied === "true" || item.proxied === "false") {
      params.set("proxied", item.proxied);
    } else {
      params.delete("proxied");
    }
    const qs = params.toString();
    return qs ? `${cleanDomain}?${qs}` : cleanDomain;
  }

  function readDomainRows($textarea) {
    const raw = ($textarea.value || "").split(/\r\n|\r|\n/);
    const rows = [];
    for (const line of raw) {
      const parsed = parseDomainLine(line);
      if (parsed.domain) {
        rows.push(parsed);
      }
    }
    return rows;
  }

  function writeDomainRows($textarea, rows) {
    const targetName = $textarea.getAttribute("name");
    const lines = rows.map(buildDomainLine).filter(Boolean);
    $textarea.value = lines.join("\r\n");
    if (dnsConf[configIndex]) {
      dnsConf[configIndex][targetName] = $textarea.value;
    }
    syncDomainField($textarea.closest(".domains-field"));
  }

  const CLOUD_SVG_HTML = '<svg viewBox="0 0 24 24" width="17" height="17" aria-hidden="true"><path d="M18 10h-1.26A8 8 0 1 0 9 20h9a5 5 0 0 0 0-10z" /></svg>';

  function getProxyStateInfo(val) {
    if (val === "true") {
      return { state: "proxied", label: i18n("cfDomainProxiedOn") };
    }
    if (val === "false") {
      return { state: "dns-only", label: i18n("cfDomainProxiedOff") };
    }
    return { state: "default", label: i18n("cfDomainFollowGlobal") };
  }

  function nextProxyValue(val) {
    if (val === "") return "true";
    if (val === "true") return "false";
    return "";
  }

  function syncCloudBtnState($btn, proxiedValue) {
    if (!$btn) return;
    const info = getProxyStateInfo(proxiedValue || "");
    $btn.setAttribute("data-state", info.state);
    $btn.title = info.label;
    $btn.setAttribute("aria-label", info.label);
  }

  function createCloudToggleBtn(initialValue, onChange) {
    const $btn = document.createElement("button");
    $btn.type = "button";
    $btn.className = "btn btn-sm cf-proxy-cloud-btn";
    $btn.innerHTML = CLOUD_SVG_HTML;
    let curVal = initialValue || "";
    syncCloudBtnState($btn, curVal);
    $btn.addEventListener("click", () => {
      curVal = nextProxyValue(curVal);
      syncCloudBtnState($btn, curVal);
      onChange(curVal);
    });
    return $btn;
  }

  function updateProxyDotClass($dot, proxiedValue) {
    const globalProxied = document.getElementById("DnsProxied")?.value || "";
    const effective = proxiedValue || globalProxied;
    $dot.classList.remove("is-proxied", "is-dns-only");
    if (effective === "true") {
      $dot.classList.add("is-proxied");
    } else if (effective === "false") {
      $dot.classList.add("is-dns-only");
    }
  }

  function isProxySupported(dnsInfo) {
    const activeInfo = dnsInfo || (dnsConf[configIndex] ? DNS_PROVIDERS[dnsConf[configIndex].DnsName] : null);
    return Boolean(activeInfo && activeInfo.supportProxied);
  }

  function renderCfProxyBox($box, dnsInfo) {
    const targetId = $box.getAttribute("data-target");
    const $textarea = document.getElementById(targetId);
    const $list = $box.querySelector(".cf-proxy-box__list");
    if (!$textarea || !$list) {
      return;
    }

    const supportProxied = isProxySupported(dnsInfo);
    const rows = readDomainRows($textarea);
    $list.innerHTML = "";

    if (rows.length === 0) {
      const $empty = document.createElement("div");
      $empty.className = "cf-proxy-box__empty";
      $empty.textContent = i18n("cfDomainEmpty");
      $list.appendChild($empty);
      return;
    }

    rows.forEach((row, idx) => {
      const $row = document.createElement("div");
      $row.className = supportProxied ? "cf-proxy-row" : "cf-proxy-row is-simple";

      const $domainInput = document.createElement("input");
      $domainInput.type = "text";
      $domainInput.className = "form-control form-control-sm form cf-proxy-row__domain";
      $domainInput.value = !supportProxied && row.otherParams
        ? `${row.domain}?${row.otherParams}`
        : row.domain;
      $domainInput.addEventListener("input", () => {
        if (!supportProxied) {
          const parsed = parseDomainLine($domainInput.value);
          rows[idx].domain = parsed.domain || $domainInput.value.trim();
          rows[idx].otherParams = parsed.otherParams;
        } else {
          rows[idx].domain = $domainInput.value;
        }
        writeDomainRows($textarea, rows);
      });
      $domainInput.addEventListener("blur", () => {
        if (!$domainInput.value.trim()) {
          rows.splice(idx, 1);
          writeDomainRows($textarea, rows);
          renderCfProxyBox($box, dnsInfo);
        }
      });

      $row.appendChild($domainInput);

      const $controls = document.createElement("div");
      $controls.className = "cf-proxy-row__controls";

      if (supportProxied) {
        const $statusWrap = document.createElement("div");
        $statusWrap.className = "cf-proxy-row__status";

        const $dot = document.createElement("span");
        $dot.className = "cf-proxy-dot";
        updateProxyDotClass($dot, row.proxied);

        const $select = document.createElement("select");
        $select.className = "form-control form-control-sm form cf-proxy-row__select";
        [
          { value: "", label: i18n("cfDomainFollowGlobal") },
          { value: "true", label: i18n("cfDomainProxiedOn") },
          { value: "false", label: i18n("cfDomainProxiedOff") },
        ].forEach(opt => {
          const $opt = document.createElement("option");
          $opt.value = opt.value;
          $opt.textContent = opt.label;
          $select.appendChild($opt);
        });
        let $cloudBtn = null;
        $select.value = row.proxied;
        $select.addEventListener("change", () => {
          rows[idx].proxied = $select.value;
          updateProxyDotClass($dot, $select.value);
          syncCloudBtnState($cloudBtn, $select.value);
          writeDomainRows($textarea, rows);
        });

        $cloudBtn = createCloudToggleBtn(row.proxied, nextVal => {
          $select.value = nextVal;
          rows[idx].proxied = nextVal;
          updateProxyDotClass($dot, nextVal);
          writeDomainRows($textarea, rows);
        });

        $statusWrap.appendChild($dot);
        $statusWrap.appendChild($select);
        $controls.appendChild($statusWrap);
        $controls.appendChild($cloudBtn);
      }

      const $removeBtn = document.createElement("button");
      $removeBtn.type = "button";
      $removeBtn.className = "btn btn-sm btn-outline-danger cf-proxy-row__remove";
      $removeBtn.title = i18n("cfDomainDeleteTitle");
      $removeBtn.setAttribute("aria-label", i18n("cfDomainDeleteTitle"));
      $removeBtn.textContent = "×";
      $removeBtn.addEventListener("click", () => {
        rows.splice(idx, 1);
        writeDomainRows($textarea, rows);
        renderCfProxyBox($box, dnsInfo);
      });

      $controls.appendChild($removeBtn);
      $row.appendChild($controls);
      $list.appendChild($row);
    });
  }

  function syncCfProxyBoxVisibility($box, dnsInfo) {
    const targetId = $box.getAttribute("data-target");
    const $textarea = document.getElementById(targetId);
    const $domainsField = $textarea?.closest(".domains-field");
    const supportProxied = isProxySupported(dnsInfo);

    $box.style.display = "";
    $box.classList.toggle("is-simple", !supportProxied);
    const $title = $box.querySelector(".cf-proxy-box__title");
    if ($title) {
      $title.textContent = i18n(supportProxied ? "cfDomainProxyTitle" : "domainListTitle");
    }
    $box.querySelectorAll(".cf-proxy-bulk").forEach($btn => {
      $btn.style.display = supportProxied ? "" : "none";
    });
    const $addSelect = $box.querySelector(".cf-proxy-box__add-select");
    if ($addSelect) {
      $addSelect.style.display = supportProxied ? "" : "none";
    }
    const $addCloudBtn = $box.querySelector(".cf-proxy-add-cloud");
    if ($addCloudBtn) {
      $addCloudBtn.classList.toggle("is-hidden-provider", !supportProxied);
    }
    const $legend = $box.querySelector(".cf-proxy-mobile-legend");
    if ($legend) {
      $legend.classList.toggle("is-hidden-provider", !supportProxied);
    }

    const rawVisible = $box.dataset.rawVisible === "true";
    if ($domainsField) {
      $domainsField.style.display = rawVisible ? "" : "none";
      $domainsField.classList.toggle("is-raw-visible", rawVisible);
      if (rawVisible) {
        syncDomainField($domainsField);
      }
    }
    const $rawBtn = $box.querySelector(".cf-proxy-raw-toggle");
    if ($rawBtn) {
      $rawBtn.classList.toggle("active", rawVisible);
    }
    renderCfProxyBox($box, dnsInfo);
  }

  function syncCfProxyBoxes(dnsInfo) {
    document.querySelectorAll("[data-cf-proxy-box]").forEach($box => {
      syncCfProxyBoxVisibility($box, dnsInfo);
    });
  }

  document.getElementById("DnsProxied")?.addEventListener("change", () => {
    syncCfProxyBoxes();
  });

  document.querySelectorAll("[data-cf-proxy-box]").forEach($box => {
    const targetId = $box.getAttribute("data-target");
    const $textarea = document.getElementById(targetId);
    const $addInput = $box.querySelector(".cf-proxy-box__add-input");
    const $addSelect = $box.querySelector(".cf-proxy-box__add-select");
    const $addBtn = $box.querySelector(".cf-proxy-box__add-btn");
    const $rawBtn = $box.querySelector(".cf-proxy-raw-toggle");
    const $listEl = $box.querySelector(".cf-proxy-box__list");

    if ($listEl && !$box.querySelector(".cf-proxy-mobile-legend")) {
      const $legend = document.createElement("div");
      $legend.className = "cf-proxy-mobile-legend";
      [
        { state: "default", label: i18n("cfDomainFollowGlobal") },
        { state: "proxied", label: i18n("cfDomainProxiedOn") },
        { state: "dns-only", label: i18n("cfDomainProxiedOff") },
      ].forEach(item => {
        const $item = document.createElement("span");
        $item.className = "cf-proxy-legend-item";
        const $ico = document.createElement("span");
        $ico.className = `cf-proxy-legend-icon is-${item.state}`;
        $ico.innerHTML = CLOUD_SVG_HTML;
        const $txt = document.createElement("span");
        $txt.textContent = item.label;
        $item.appendChild($ico);
        $item.appendChild($txt);
        $legend.appendChild($item);
      });
      $listEl.parentNode.insertBefore($legend, $listEl);
    }

    if ($addSelect && $addBtn && !$box.querySelector(".cf-proxy-add-cloud")) {
      const $addCloudBtn = createCloudToggleBtn($addSelect.value || "", nextVal => {
        $addSelect.value = nextVal;
      });
      $addCloudBtn.classList.add("cf-proxy-add-cloud");
      $addSelect.addEventListener("change", () => {
        syncCloudBtnState($addCloudBtn, $addSelect.value);
      });
      $addBtn.parentNode.insertBefore($addCloudBtn, $addBtn);
    }

    $rawBtn?.addEventListener("click", () => {
      $box.dataset.rawVisible = $box.dataset.rawVisible === "true" ? "false" : "true";
      syncCfProxyBoxVisibility($box);
    });

    $textarea?.addEventListener("input", () => {
      renderCfProxyBox($box);
    });

    $box.querySelectorAll(".cf-proxy-bulk").forEach($btn => {
      $btn.addEventListener("click", () => {
        if (!isProxySupported()) {
          return;
        }
        const proxiedVal = $btn.getAttribute("data-proxied") || "";
        const rows = readDomainRows($textarea).map(r => ({ ...r, proxied: proxiedVal }));
        writeDomainRows($textarea, rows);
        renderCfProxyBox($box);
      });
    });

    const handleAddDomain = () => {
      const parsed = parseDomainLine($addInput.value);
      if (!parsed.domain) {
        return;
      }
      if (isProxySupported() && !parsed.proxied && $addSelect.value) {
        parsed.proxied = $addSelect.value;
      }
      const rows = readDomainRows($textarea);
      rows.push(parsed);
      writeDomainRows($textarea, rows);
      $addInput.value = "";
      renderCfProxyBox($box);
    };

    $addBtn?.addEventListener("click", handleAddDomain);
    $addInput?.addEventListener("keydown", e => {
      if (e.key === "Enter") {
        e.preventDefault();
        handleAddDomain();
      }
    });
  });

  function parseUrlList(raw) {
    return (raw || "")
      .split(",")
      .map(s => s.trim())
      .filter(Boolean);
  }

  function getIpPresetSet(ipType) {
    const presets = (typeof IP_CHECK_APIS !== "undefined" && IP_CHECK_APIS[ipType]) || [];
    return new Set(presets.map(p => p.url));
  }

  function writeIpUrlsFromControls($picker) {
    const targetId = $picker.getAttribute("data-target-input");
    const customId = $picker.getAttribute("data-custom-input");
    const $hiddenInput = document.getElementById(targetId);
    const $customInput = document.getElementById(customId);
    if (!$hiddenInput) {
      return;
    }

    const combined = [];
    const seen = new Set();
    $picker.querySelectorAll(".ip-api-chip.is-active").forEach($chip => {
      const url = $chip.getAttribute("data-api-url");
      if (url && !seen.has(url)) {
        seen.add(url);
        combined.push(url);
      }
    });
    parseUrlList($customInput?.value || "").forEach(url => {
      if (!seen.has(url)) {
        seen.add(url);
        combined.push(url);
      }
    });

    $hiddenInput.value = combined.join(", ");
    const fieldName = $hiddenInput.getAttribute("name");
    if (dnsConf[configIndex] && fieldName) {
      dnsConf[configIndex][fieldName] = $hiddenInput.value;
    }
    updateIpPickerSummary($picker);
    applyApiHealthToPicker($picker);
  }

  const apiHealthState = { ipv4: {}, ipv6: {} };
  const apiHealthProbedAt = { ipv4: 0, ipv6: 0 };
  const apiHealthInFlight = { ipv4: false, ipv6: false };
  let initialApiHealthChecked = false;

  function formatApiHealthTitle(url, status) {
    if (!status) {
      return `${url} — ${i18n("ipApiStatusUnchecked")}`;
    }
    const timeStr = status.checkedAt ? ` (${new Date(status.checkedAt).toLocaleTimeString()})` : "";
    if (status.ok) {
      return `${url} — ${i18n("ipApiStatusOkPrefix")}: ${status.ip || "OK"}${timeStr}`;
    }
    return `${url} — ${i18n("ipApiStatusErrPrefix")}: ${status.error || i18n("ipApiLegendErr")}${timeStr}`;
  }

  function applyDotHealth($dot, $titleTarget, ipType, url) {
    if (!$dot || !url) return;
    const status = apiHealthState[ipType]?.[url];
    $dot.classList.toggle("is-ok", Boolean(status && status.ok));
    $dot.classList.toggle("is-err", Boolean(status && !status.ok));
    if ($titleTarget) {
      $titleTarget.title = formatApiHealthTitle(url, status);
    }
  }

  function applyApiHealthToPicker($picker) {
    const ipType = $picker.getAttribute("data-ip-picker");
    if (!ipType) return;
    $picker.querySelectorAll(".ip-api-chip").forEach($chip => {
      const url = $chip.getAttribute("data-api-url");
      const $dot = $chip.querySelector(".ip-api-chip__dot");
      applyDotHealth($dot, $chip, ipType, url);
    });
    $picker.querySelectorAll(".ip-api-summary__pill").forEach($pill => {
      const url = $pill.getAttribute("data-api-url");
      const $dot = $pill.querySelector(".ip-api-chip__dot");
      applyDotHealth($dot, $pill, ipType, url);
    });
  }

  function applyAllApiHealthIndicators() {
    document.querySelectorAll("[data-ip-picker]").forEach($picker => {
      applyApiHealthToPicker($picker);
    });
  }

  function mergeApiHealthSnapshot(snapshot) {
    if (!snapshot || typeof snapshot !== "object") return;
    ["ipv4", "ipv6"].forEach(ver => {
      if (snapshot[ver] && typeof snapshot[ver] === "object") {
        apiHealthState[ver] = Object.assign({}, apiHealthState[ver], snapshot[ver]);
      }
    });
    applyAllApiHealthIndicators();
  }

  function collectPickerUrls($picker, onlySelected = false) {
    const urls = [];
    const seen = new Set();
    const selector = onlySelected ? ".ip-api-chip.is-active" : ".ip-api-chip";
    $picker.querySelectorAll(selector).forEach($chip => {
      const url = $chip.getAttribute("data-api-url");
      if (url && !seen.has(url)) {
        seen.add(url);
        urls.push(url);
      }
    });
    const customId = $picker.getAttribute("data-custom-input");
    const $customInput = customId ? document.getElementById(customId) : null;
    parseUrlList($customInput?.value || "").forEach(url => {
      if (!seen.has(url)) {
        seen.add(url);
        urls.push(url);
      }
    });
    return urls;
  }

  async function probeIpApis(ipType, urls, $btn = null, markDrawerProbed = false) {
    const targetUrls = (urls || []).filter(Boolean).slice(0, 40);
    if (!targetUrls.length || apiHealthInFlight[ipType]) {
      return;
    }
    apiHealthInFlight[ipType] = true;
    const origText = $btn ? $btn.textContent : "";
    if ($btn) {
      setBtnLoading($btn, true);
      $btn.textContent = i18n("ipApiTesting");
    }
    try {
      const resp = await request.post("./checkIpApis", {
        ipVersion: ipType,
        httpInterface: document.getElementById("HttpInterface")?.value || "",
        urls: targetUrls,
      });
      if (resp && resp.Code === 200 && resp.Data) {
        if (resp.Data.apiHealth) {
          mergeApiHealthSnapshot(resp.Data.apiHealth);
        } else if (resp.Data.results) {
          mergeApiHealthSnapshot({ [ipType]: resp.Data.results });
        }
        if (markDrawerProbed) {
          apiHealthProbedAt[ipType] = Date.now();
        }
      }
    } catch (_) {
    } finally {
      apiHealthInFlight[ipType] = false;
      if ($btn) {
        setBtnLoading($btn, false);
        $btn.textContent = origText;
      }
    }
  }

  function updateIpPickerSummary($picker) {
    const ipType = $picker.getAttribute("data-ip-picker");
    const $summary = $picker.querySelector(".ip-api-summary");
    const $count = $picker.querySelector(".ip-api-count");
    const customId = $picker.getAttribute("data-custom-input");
    const $customInput = document.getElementById(customId);
    const activeChips = Array.from($picker.querySelectorAll(".ip-api-chip.is-active"));
    const customUrls = parseUrlList($customInput?.value || "");
    const total = activeChips.length + customUrls.length;

    if ($count) {
      $count.textContent = String(total);
      $count.classList.toggle("is-on", total > 0);
    }
    if (!$summary) {
      return;
    }
    $summary.textContent = "";
    if (total === 0) {
      const $empty = document.createElement("span");
      $empty.className = "ip-api-summary__empty";
      $empty.textContent = i18n("ipApiEmptySelected");
      $summary.appendChild($empty);
      return;
    }
    const buildSummaryPill = (url, labelText, isCustom) => {
      const $pill = document.createElement("span");
      $pill.className = isCustom ? "ip-api-summary__pill is-custom" : "ip-api-summary__pill";
      $pill.setAttribute("data-api-url", url);
      const $dot = document.createElement("span");
      $dot.className = "ip-api-chip__dot";
      const $txt = document.createElement("span");
      $txt.className = "ip-api-summary__pill__text";
      $txt.textContent = labelText;
      $pill.appendChild($dot);
      $pill.appendChild($txt);
      applyDotHealth($dot, $pill, ipType, url);
      $summary.appendChild($pill);
    };
    activeChips.forEach($chip => {
      const url = $chip.getAttribute("data-api-url") || "";
      const labelText = ($chip.querySelector("span:last-child")?.textContent || $chip.textContent).trim();
      buildSummaryPill(url, labelText, false);
    });
    customUrls.forEach(url => {
      buildSummaryPill(url, url.replace(/^https?:\/\//i, ""), true);
    });
  }

  function syncIpApiPicker($picker) {
    const ipType = $picker.getAttribute("data-ip-picker");
    const targetId = $picker.getAttribute("data-target-input");
    const customId = $picker.getAttribute("data-custom-input");
    const $hiddenInput = document.getElementById(targetId);
    const $customInput = document.getElementById(customId);
    if (!$hiddenInput) {
      return;
    }

    const allUrls = parseUrlList($hiddenInput.value);
    const activeSet = new Set(allUrls);
    const presetSet = getIpPresetSet(ipType);

    $picker.querySelectorAll(".ip-api-chip").forEach($chip => {
      const url = $chip.getAttribute("data-api-url");
      const active = activeSet.has(url);
      $chip.classList.toggle("is-active", active);
      $chip.setAttribute("aria-pressed", active ? "true" : "false");
    });

    if ($customInput) {
      $customInput.value = allUrls.filter(url => !presetSet.has(url)).join(", ");
    }
    updateIpPickerSummary($picker);
    applyApiHealthToPicker($picker);
  }

  function syncAllIpApiPickers() {
    document.querySelectorAll("[data-ip-picker]").forEach($picker => {
      syncIpApiPicker($picker);
      const $res = $picker.querySelector(".ip-test-result");
      if ($res) {
        $res.textContent = "";
        $res.className = "ip-test-result";
      }
    });
  }

  document.querySelectorAll("[data-ip-picker]").forEach($picker => {
    const ipType = $picker.getAttribute("data-ip-picker");
    const targetId = $picker.getAttribute("data-target-input");
    const customId = $picker.getAttribute("data-custom-input");
    const $hiddenInput = document.getElementById(targetId);
    const $customInput = document.getElementById(customId);
    const $chipsWrap = $picker.querySelector(".ip-api-chips");
    const $resetBtn = $picker.querySelector("[data-ip-reset]");
    const $expandBtn = $picker.querySelector("[data-ip-expand]");
    const $checkAllBtn = $picker.querySelector("[data-ip-check-all]");
    const $summary = $picker.querySelector(".ip-api-summary");
    const presets = (typeof IP_CHECK_APIS !== "undefined" && IP_CHECK_APIS[ipType]) || [];

    const setPickerExpanded = expanded => {
      $picker.classList.toggle("is-expanded", expanded);
      if ($expandBtn) {
        $expandBtn.setAttribute("aria-expanded", expanded ? "true" : "false");
        $expandBtn.textContent = i18n(expanded ? "ipApiCollapseBtn" : "ipApiChooseBtn");
      }
      if (expanded && Date.now() - (apiHealthProbedAt[ipType] || 0) > 60000) {
        probeIpApis(ipType, collectPickerUrls($picker, false), $checkAllBtn, true);
      }
    };

    $expandBtn?.addEventListener("click", () => {
      setPickerExpanded(!$picker.classList.contains("is-expanded"));
    });

    $summary?.addEventListener("click", () => {
      setPickerExpanded(!$picker.classList.contains("is-expanded"));
    });

    $checkAllBtn?.addEventListener("click", () => {
      probeIpApis(ipType, collectPickerUrls($picker, false), $checkAllBtn, true);
    });

    presets.forEach(item => {
      const $chip = document.createElement("button");
      $chip.type = "button";
      $chip.className = "ip-api-chip";
      $chip.setAttribute("data-api-url", item.url);
      $chip.title = item.url;
      $chip.setAttribute("aria-pressed", "false");

      const $dot = document.createElement("span");
      $dot.className = "ip-api-chip__dot";
      const $label = document.createElement("span");
      $label.textContent = item.label;

      $chip.appendChild($dot);
      $chip.appendChild($label);
      $chip.addEventListener("click", () => {
        const nextActive = !$chip.classList.contains("is-active");
        $chip.classList.toggle("is-active", nextActive);
        $chip.setAttribute("aria-pressed", nextActive ? "true" : "false");
        writeIpUrlsFromControls($picker);
      });

      $chipsWrap.appendChild($chip);
    });

    $customInput?.addEventListener("input", () => {
      writeIpUrlsFromControls($picker);
    });

    $resetBtn?.addEventListener("click", () => {
      const fieldName = $hiddenInput?.getAttribute("name");
      const defaultSet = new Set(parseUrlList(defaultDnsConf[fieldName] || ""));
      $picker.querySelectorAll(".ip-api-chip").forEach($chip => {
        const url = $chip.getAttribute("data-api-url");
        const active = defaultSet.has(url);
        $chip.classList.toggle("is-active", active);
        $chip.setAttribute("aria-pressed", active ? "true" : "false");
      });
      writeIpUrlsFromControls($picker);
    });
  });

  document.querySelectorAll("[data-ip-test]").forEach($btn => {
    $btn.addEventListener("click", async () => {
      const ipType = $btn.getAttribute("data-ip-test");
      const targetId = $btn.getAttribute("data-target-input");
      const $input = document.getElementById(targetId);
      const $result = document.querySelector(`[data-ip-result="${ipType}"]`);
      const originalText = $btn.textContent;

      setBtnLoading($btn, true);
      $btn.textContent = i18n("ipApiTesting");
      if ($result) {
        $result.textContent = "";
        $result.className = "ip-test-result";
      }

      try {
        const resp = await request.post("./testIp", {
          Type: ipType,
          URL: $input ? $input.value : "",
          HttpInterface: document.getElementById("HttpInterface")?.value || "",
        });
        if (resp.Code === 200 && resp.Data?.ip) {
          if ($result) {
            $result.textContent = `${resp.Data.ip} (${resp.Data.url})`;
            $result.className = "ip-test-result is-ok";
          }
        } else if ($result) {
          $result.textContent = resp.Msg || "Error";
          $result.className = "ip-test-result is-err";
        }
      } catch (err) {
        if ($result) {
          $result.textContent = err.toString();
          $result.className = "ip-test-result is-err";
        }
      } finally {
        setBtnLoading($btn, false);
        $btn.textContent = originalText;
        fetchPublicIP();
      }
    });
  });

  // 初始化dnsConf
  reloadConf(document.getElementById("ddnsConfData")?.value || "[]");

  let cachedLogLines = [];

  function matchesLogFilter(line, filterType, query) {
    const lower = line.toLowerCase();
    if (query && !lower.includes(query)) {
      return false;
    }
    if (filterType === "error") {
      return /thất bại|lỗi|bị chặn|không hợp lệ|error|failed|exception|invalid|异常|失败/.test(lower);
    }
    if (filterType === "success") {
      return /thành công|đã lưu|đã gửi|successfully|success|成功/.test(lower);
    }
    return true;
  }

  function renderFilteredLogs() {
    const $logs = document.getElementById("logs");
    if (!$logs) return;
    const isBottom = $logs.scrollHeight - $logs.scrollTop - $logs.clientHeight < 10;
    const query = (document.getElementById("logSearchInput")?.value || "").trim().toLowerCase();
    const filterType = document.getElementById("logFilterSelect")?.value || "all";
    const lines = cachedLogLines.filter(line => matchesLogFilter(line, filterType, query));
    $logs.value = lines.join("");
    if (isBottom) {
      $logs.scrollTop = $logs.scrollHeight;
    }
  }

  document.getElementById("logSearchInput")?.addEventListener("input", renderFilteredLogs);
  document.getElementById("logFilterSelect")?.addEventListener("change", renderFilteredLogs);
  document.getElementById("downloadLogBtn")?.addEventListener("click", () => {
    const content = document.getElementById("logs")?.value || cachedLogLines.join("");
    const blob = new Blob([content], { type: "text/plain;charset=utf-8" });
    const url = URL.createObjectURL(blob);
    const a = document.createElement("a");
    a.href = url;
    a.download = `ddns-pro-logs-${new Date().toISOString().slice(0, 10)}.txt`;
    document.body.appendChild(a);
    a.click();
    a.remove();
    setTimeout(() => URL.revokeObjectURL(url), 1000);
  });

  const getLogs = async (loop = false) => {
    let logsList = [];
    try {
      const resp = await request.get("./logs");
      if (!Array.isArray(resp)) {
        throw new Error(resp);
      }
      logsList = resp;
    } catch (err) {
      showMessage({
        content: err.toString(),
        type: "error",
        duration: 5000,
      });
      return;
    } finally {
      if (loop) {
        setTimeout(getLogs, 5 * 1000, true);
        fetchPublicIP();
      }
    }
    cachedLogLines = logsList;
    renderFilteredLogs();
    const oldLogItem = localStorage.getItem("logItem") || "";
    localStorage.setItem(
      "logItem",
      logsList[logsList.length - 1] || ""
    );
    const newLogsList = logsList.slice(
      logsList.lastIndexOf(oldLogItem) + 1
    );
    if (!newLogsList.length || activeSection === "logs") {
      return;
    }
    const $logsBtn = document.getElementById("logsBtn");
    $logsBtn.classList.add("unread");
    $logsBtn.dataset.title = i18n({
      "en": `${newLogsList.length} new logs`,
      "zh-cn": `新增${newLogsList.length}条日志`,
      "vi": `Có ${newLogsList.length} dòng nhật ký mới`,
    });
    if (newLogsList.length <= 3) {
      for (const line of newLogsList) {
        showMessage({
          type: "info",
          content: line,
        });
        await delay(800);
      }
    } else {
      showMessage({
        type: "info",
        content: i18n({
          "en": `Please check the previous ${newLogsList.length - 2} logs by yourself`,
          "zh-cn": `前${newLogsList.length - 2}条日志请自行查看`,
          "vi": `Vui lòng mở mục Nhật ký để xem ${newLogsList.length - 2} dòng trước đó`,
        })
      });
      for (const line of newLogsList.slice(-2)) {
        showMessage({
          type: "info",
          content: line,
        });
        await delay(800);
      }
    }
  }

  document.getElementById("clearLogBtn").addEventListener('click', async e => {
    e.preventDefault();
    const $btn = e.currentTarget;
    setBtnLoading($btn, true);
    try {
      await request.post("./clearLog", {});
      getLogs();
    } catch (err) {
      showMessage({
        content: err.toString(),
        type: "error",
        duration: 5000,
      });
    } finally {
      setBtnLoading($btn, false);
    }
  });

  document.getElementById("logoutBtn")?.addEventListener('click', async e => {
    e.preventDefault();
    try {
      clearTabSessionState();
      await request.post("./logout", {});
    } catch (_) {
    }
    window.location.href = "./login";
  });

  function renderSidebarSyncStatus(syncStatus) {
    const $meta = document.getElementById("sidebarSyncMeta");
    const $runBtn = document.getElementById("runNowBtn");
    if ($runBtn) {
      $runBtn.disabled = Boolean(syncStatus && syncStatus.running);
    }
    if (!$meta) return;
    if (!syncStatus) {
      $meta.textContent = "";
      return;
    }
    if (syncStatus.running) {
      $meta.textContent = i18n("syncRunningText");
      return;
    }
    if (syncStatus.nextRunAt > 0) {
      const dt = new Date(syncStatus.nextRunAt);
      const tStr = dt.toLocaleTimeString([], { hour: "2-digit", minute: "2-digit", second: "2-digit" });
      $meta.textContent = `${i18n("syncNextLabel")} ${tStr}`;
    } else {
      $meta.textContent = "";
    }
  }

  async function fetchPublicIP() {
    try {
      const resp = await request.get("./publicIp");
      if (resp && resp.Code === 200 && resp.Data && Array.isArray(resp.Data.configs)) {
        publicIpSnapshots = resp.Data.configs;
        renderSidebarPublicIP();
        if (resp.Data.syncStatus) {
          renderSidebarSyncStatus(resp.Data.syncStatus);
        }
        if (resp.Data.apiHealth) {
          mergeApiHealthSnapshot(resp.Data.apiHealth);
        }
        if (!initialApiHealthChecked) {
          initialApiHealthChecked = true;
          document.querySelectorAll("[data-ip-picker]").forEach($picker => {
            const ver = $picker.getAttribute("data-ip-picker");
            const selectedUrls = collectPickerUrls($picker, true);
            const missingUrls = selectedUrls.filter(u => !apiHealthState[ver]?.[u]);
            if (missingUrls.length > 0) {
              probeIpApis(ver, missingUrls, null, false);
            }
          });
        }
        const cur = publicIpSnapshots[configIndex] || publicIpSnapshots[0];
        if (!autoRefreshedPublicIpOnce && cur && (cur.ipv4Enable || cur.ipv6Enable) && !cur.ipv4 && !cur.ipv6) {
          autoRefreshedPublicIpOnce = true;
          refreshCurrentPublicIP(false);
        }
      }
    } catch (_) {
    }
  }

  async function refreshCurrentPublicIP(showFeedback = true) {
    const $btn = document.getElementById("refreshPublicIpBtn");
    if ($btn) {
      $btn.disabled = true;
      $btn.classList.add("is-spinning");
    }
    try {
      const resp = await request.post("./refreshPublicIp", { Index: Math.max(0, configIndex) });
      if (resp && resp.Code === 200 && resp.Data && Array.isArray(resp.Data.configs)) {
        publicIpSnapshots = resp.Data.configs;
        renderSidebarPublicIP();
        if (resp.Data.apiHealth) {
          mergeApiHealthSnapshot(resp.Data.apiHealth);
        }
      } else if (showFeedback && resp?.Msg) {
        showMessage({ content: resp.Msg, type: "error", duration: 4000 });
      }
    } catch (err) {
      if (showFeedback) {
        showMessage({ content: err.toString(), type: "error", duration: 4000 });
      }
    } finally {
      if ($btn) {
        $btn.disabled = false;
        $btn.classList.remove("is-spinning");
      }
    }
  }

  function bindSidebarPublicIPEvents() {
    document.getElementById("refreshPublicIpBtn")?.addEventListener("click", () => {
      refreshCurrentPublicIP(true);
    });
    document.getElementById("runNowBtn")?.addEventListener("click", async e => {
      const $btn = e.currentTarget;
      setBtnLoading($btn, true);
      try {
        const resp = await request.post("./runNow", {});
        if (resp && resp.Code === 200 && resp.Data?.syncStatus) {
          renderSidebarSyncStatus(resp.Data.syncStatus);
          setTimeout(() => {
            getLogs();
            fetchPublicIP();
          }, 1200);
        } else if (resp?.Msg) {
          showMessage({ content: resp.Msg, type: "error", duration: 4000 });
        }
      } catch (err) {
        showMessage({ content: err.toString(), type: "error", duration: 4000 });
      } finally {
        setBtnLoading($btn, false);
      }
    });
    [document.getElementById("sidebarIpv4Value"), document.getElementById("sidebarIpv6Value")].forEach($el => {
      $el?.addEventListener("click", async () => {
        const val = ($el.title || "").trim();
        if (!val) return;
        try {
          if (navigator.clipboard?.writeText) {
            await navigator.clipboard.writeText(val);
            showMessage({ content: `${i18n("sidebarIpCopied")}: ${val}`, type: "success", duration: 2000 });
          }
        } catch (_) {
        }
      });
    });
  }

  document.addEventListener('DOMContentLoaded', () => {
    syncIpStatusPills();
    bindSidebarPublicIPEvents();
    getLogs(true);
    fetchPublicIP();
  });


  document.getElementById("webhookTestBtn").addEventListener('click', async e => {
    e.preventDefault();
    const $btn = e.currentTarget;
    setBtnLoading($btn, true);
    try {
      await request.post("./webhookTest", {
        URL: globalConf.WebhookURL,
        RequestBody: globalConf.WebhookRequestBody,
        Headers: globalConf.WebhookHeaders,
      });
      showMessage({
        content: i18n({
          "en": "Submit simulation test successfully! The data is fake data, just to test whether the Webhook is normal or not",
          "zh-cn": "提交模拟测试成功! 数据为假数据, 只是为了测试Webhook正常与否",
          "vi": "Đã gửi yêu cầu kiểm tra Webhook thành công (dữ liệu mô phỏng dùng để xác minh kết nối)",
        }),
        type: "success",
      });
    } catch (err) {
      showMessage({
        content: err.toString(),
        type: "error",
        duration: 5000,
      });
    } finally {
      setBtnLoading($btn, false);
    }
  });

  const $ipv6Reg = document.getElementById("Ipv6Reg");
  const ipv6RegTooltip = new Tooltip($ipv6Reg, ['manual', 'focus']);
  const $ipv6NetInterface = document.getElementById("Ipv6NetInterface");
  const ipv6Dict = Array.from($ipv6NetInterface.options).reduce((acc, option) => {
    const ipv6s = option.innerText.match(/([0-9a-fA-F:.]{2,})/g);
    if (ipv6s) {
      acc[option.value] = ipv6s;
    }
    return acc;
  }, {});
  $ipv6Reg.addEventListener('input', e => {
    if (!$ipv6Reg.value) {
      ipv6RegTooltip.hide();
      return;
    }
    const curIpv6s = ipv6Dict[$ipv6NetInterface.value] || [];
    const ipv6IndexMatch = $ipv6Reg.value.match(/^@(\d+)$/);
    if (ipv6IndexMatch) {
      const idx = parseInt(ipv6IndexMatch[1]) - 1;
      if (idx < 0 || idx >= curIpv6s.length) {
        ipv6RegTooltip.show({
          title: i18n({
            "en": "<span style='color: red'>Index out of range</span>",
            "zh-cn": "<span style='color: red'>索引超出范围</span>",
            "vi": "<span style='color: red'>Chỉ số vượt quá phạm vi</span>",
          }),
          html: true,
          placement: "top",
        });
        return;
      }
      ipv6RegTooltip.show({
        title: i18n({
          "en": `Matched: ${curIpv6s[idx]}`,
          "zh-cn": `匹配到: ${curIpv6s[idx]}`,
          "vi": `Khớp địa chỉ: ${curIpv6s[idx]}`,
        }),
        placement: "top",
      });
      return;
    }

    let reg;
    try {
      reg = new RegExp($ipv6Reg.value);
    } catch (err) {
      ipv6RegTooltip.show({
        title: i18n({
          "en": "<span style='color: red'>Invalid regular expression</span>",
          "zh-cn": "<span style='color: red'>无效的正则表达式</span>",
          "vi": "<span style='color: red'>Biểu thức chính quy không hợp lệ</span>",
        }),
        html: true,
        placement: "top",
      });
      return;
    }
    for (const ipv6 of curIpv6s) {
      if (reg.test(ipv6)) {
        ipv6RegTooltip.show({
          title: i18n({
            "en": `Matched: ${ipv6}`,
            "zh-cn": `匹配到: ${ipv6}`,
            "vi": `Khớp địa chỉ: ${ipv6}`,
          }),
          placement: "top",
        });
        return;
      }
    }
    ipv6RegTooltip.show({
      title: i18n({
        "en": "<span style='color: red'>No match found</span>",
        "zh-cn": "<span style='color: red'>无匹配项</span>",
        "vi": "<span style='color: red'>Không tìm thấy kết quả khớp</span>",
      }),
      html: true,
      placement: "top",
    });
  });


  // Two-Factor Authentication (2FA / TOTP), Backup Codes, Sessions & Config Backup UI
  (() => {
    const totpMeta = document.querySelector('meta[name="ddns-pro-totp"]');
    const backupMeta = document.querySelector('meta[name="ddns-pro-backup-codes"]');
    let totpEnabled = totpMeta ? totpMeta.content === "true" : false;
    let backupCodesCount = parseInt(backupMeta?.content || "0", 10) || 0;
    let latestPlainBackupCodes = [];

    const $statusBadge = document.getElementById("totpStatusBadge");
    const $setupBtn = document.getElementById("totpSetupBtn");
    const $setupBox = document.getElementById("totpSetupBox");
    const $qrWrap = document.getElementById("totpQrWrap");
    const $qrCard = document.getElementById("totpQrCard");
    const $secretText = document.getElementById("totpSecretValue");
    const $uriText = document.getElementById("totpUriValue");
    const $enableCode = document.getElementById("totpEnableCode");
    const $enableBtn = document.getElementById("totpEnableBtn");
    const $disableBox = document.getElementById("totpDisableBox");
    const $disableCode = document.getElementById("totpDisableCode");
    const $disableBtn = document.getElementById("totpDisableBtn");
    const $regenBackupBtn = document.getElementById("totpRegenBackupBtn");
    const $backupCountPill = document.getElementById("totpBackupCountPill");
    const $backupBox = document.getElementById("totpBackupCodesBox");
    const $backupGrid = document.getElementById("totpBackupCodesGrid");
    const $copyBackupBtn = document.getElementById("copyBackupCodesBtn");
    const $emailTestBtn = document.getElementById("emailTestBtn");

    function updateCSRF(resp) {
      if (resp && resp.Data && resp.Data.csrfToken) {
        const $csrfMeta = document.querySelector('meta[name="csrf-token"]');
        if ($csrfMeta) {
          $csrfMeta.setAttribute("content", resp.Data.csrfToken);
        }
      }
    }

    function renderBackupCodes(codes) {
      if (!$backupBox || !$backupGrid) return;
      latestPlainBackupCodes = Array.isArray(codes) ? codes : [];
      $backupGrid.textContent = "";
      if (!latestPlainBackupCodes.length) {
        $backupBox.style.display = "none";
        return;
      }
      latestPlainBackupCodes.forEach(code => {
        const $cell = document.createElement("div");
        $cell.className = "totp-backup-code";
        $cell.textContent = code;
        $backupGrid.appendChild($cell);
      });
      $backupBox.style.display = "";
    }

    function syncTotpUI() {
      if ($statusBadge) {
        $statusBadge.textContent = i18n(totpEnabled ? "twoFactorEnabled" : "twoFactorDisabled");
        $statusBadge.classList.toggle("is-on", totpEnabled);
      }
      if ($setupBtn) {
        $setupBtn.style.display = totpEnabled ? "none" : "";
      }
      if ($setupBox && totpEnabled) {
        $setupBox.style.display = "none";
      }
      if ($disableBox) {
        $disableBox.style.display = totpEnabled ? "" : "none";
      }
      if ($backupCountPill) {
        $backupCountPill.textContent = `${i18n("twoFactorBackupCount")} ${backupCodesCount}`;
        $backupCountPill.classList.toggle("is-on", backupCodesCount > 0);
      }
      if (!totpEnabled && $backupBox) {
        $backupBox.style.display = "none";
      }
    }

    $setupBtn?.addEventListener("click", async () => {
      setBtnLoading($setupBtn, true);
      try {
        const resp = await request.post("./totpSetup", {});
        if (resp.Code !== 200 || !resp.Data) {
          showMessage({ content: resp.Msg || "Error", type: "error", duration: 5000 });
          return;
        }
        if ($secretText) $secretText.value = resp.Data.secret || "";
        if ($uriText) $uriText.value = resp.Data.otpauth || "";
        if ($qrCard && resp.Data.qrDataUri && resp.Data.qrDataUri.startsWith("data:image/png;base64,")) {
          $qrCard.textContent = "";
          const qrImg = document.createElement("img");
          qrImg.className = "totp-qr-img";
          qrImg.alt = "2FA QR Code";
          qrImg.width = 180;
          qrImg.height = 180;
          qrImg.src = resp.Data.qrDataUri;
          $qrCard.appendChild(qrImg);
          if ($qrWrap) $qrWrap.style.display = "";
        }
        if ($setupBox) $setupBox.style.display = "";
      } catch (err) {
        showMessage({ content: err.toString(), type: "error", duration: 5000 });
      } finally {
        setBtnLoading($setupBtn, false);
      }
    });

    $enableBtn?.addEventListener("click", async () => {
      const code = ($enableCode?.value || "").trim();
      setBtnLoading($enableBtn, true);
      try {
        const resp = await request.post("./totpEnable", { Code: code });
        if (resp.Code !== 200) {
          showMessage({ content: resp.Msg || "Error", type: "error", duration: 5000 });
          return;
        }
        updateCSRF(resp);
        totpEnabled = true;
        backupCodesCount = resp.Data?.backupCodesCount || (resp.Data?.backupCodes?.length || 0);
        if ($enableCode) $enableCode.value = "";
        syncTotpUI();
        renderBackupCodes(resp.Data?.backupCodes || []);
        loadActiveSessions();
        showMessage({ content: i18n("twoFactorEnabled"), type: "success", duration: 3000 });
      } catch (err) {
        showMessage({ content: err.toString(), type: "error", duration: 5000 });
      } finally {
        setBtnLoading($enableBtn, false);
      }
    });

    $regenBackupBtn?.addEventListener("click", async () => {
      const code = ($disableCode?.value || "").trim();
      setBtnLoading($regenBackupBtn, true);
      try {
        const resp = await request.post("./totpBackupCodes", { Code: code });
        if (resp.Code !== 200) {
          showMessage({ content: resp.Msg || "Error", type: "error", duration: 5000 });
          return;
        }
        backupCodesCount = resp.Data?.backupCodesCount || (resp.Data?.backupCodes?.length || 0);
        if ($disableCode) $disableCode.value = "";
        syncTotpUI();
        renderBackupCodes(resp.Data?.backupCodes || []);
        showMessage({ content: i18n("twoFactorBackupTitle"), type: "success", duration: 4000 });
      } catch (err) {
        showMessage({ content: err.toString(), type: "error", duration: 5000 });
      } finally {
        setBtnLoading($regenBackupBtn, false);
      }
    });

    $copyBackupBtn?.addEventListener("click", async () => {
      if (!latestPlainBackupCodes.length || !navigator.clipboard?.writeText) return;
      try {
        await navigator.clipboard.writeText(latestPlainBackupCodes.join("\n"));
        showMessage({ content: i18n("copiedMsg"), type: "success", duration: 2500 });
      } catch (_) {
      }
    });

    $disableBtn?.addEventListener("click", async () => {
      const code = ($disableCode?.value || "").trim();
      setBtnLoading($disableBtn, true);
      try {
        const resp = await request.post("./totpDisable", { Code: code });
        if (resp.Code !== 200) {
          showMessage({ content: resp.Msg || "Error", type: "error", duration: 5000 });
          return;
        }
        updateCSRF(resp);
        totpEnabled = false;
        backupCodesCount = 0;
        if ($disableCode) $disableCode.value = "";
        syncTotpUI();
        loadActiveSessions();
        showMessage({ content: i18n("twoFactorDisabled"), type: "success", duration: 3000 });
      } catch (err) {
        showMessage({ content: err.toString(), type: "error", duration: 5000 });
      } finally {
        setBtnLoading($disableBtn, false);
      }
    });

    $emailTestBtn?.addEventListener("click", async () => {
      setBtnLoading($emailTestBtn, true);
      try {
        const resp = await request.post("./emailTest", {
          Email: globalConf.Email || "",
          SMTPHost: globalConf.SMTPHost || "",
          SMTPPort: parseInt(globalConf.SMTPPort || "0", 10) || 0,
          SMTPUsername: globalConf.SMTPUsername || "",
          SMTPPassword: globalConf.SMTPPassword || "",
          SMTPFrom: globalConf.SMTPFrom || "",
          SMTPTLSMode: globalConf.SMTPTLSMode || "starttls",
        });
        if (resp.Code !== 200) {
          showMessage({ content: resp.Msg || "Error", type: "error", duration: 5000 });
          return;
        }
        showMessage({ content: resp.Msg || i18n("smtpTestBtn"), type: "success", duration: 4000 });
      } catch (err) {
        showMessage({ content: err.toString(), type: "error", duration: 5000 });
      } finally {
        setBtnLoading($emailTestBtn, false);
      }
    });

    // Active Sessions Management
    const $sessionsList = document.getElementById("activeSessionsList");
    const $sessionsRefreshBtn = document.getElementById("sessionsRefreshBtn");
    const $revokeOthersBtn = document.getElementById("revokeOtherSessionsBtn");

    function renderActiveSessions(sessions) {
      if (!$sessionsList) return;
      $sessionsList.textContent = "";
      if (!Array.isArray(sessions) || sessions.length === 0) {
        const $empty = document.createElement("div");
        $empty.className = "form-text text-muted";
        $empty.textContent = i18n("sessionsEmpty");
        $sessionsList.appendChild($empty);
        return;
      }
      sessions.forEach(sess => {
        const $item = document.createElement("div");
        $item.className = "session-item";

        const $main = document.createElement("div");
        $main.className = "session-item__main";

        const $title = document.createElement("div");
        $title.className = "session-item__title";
        const $ipSpan = document.createElement("span");
        $ipSpan.textContent = sess.clientIp || "unknown";
        $title.appendChild($ipSpan);

        if (sess.current) {
          const $badge = document.createElement("span");
          $badge.className = "nav-status-pill is-on";
          $badge.textContent = i18n("sessionCurrentBadge");
          $title.appendChild($badge);
        }

        const $meta = document.createElement("div");
        $meta.className = "session-item__meta";
        const seenStr = sess.lastSeenAt ? new Date(sess.lastSeenAt).toLocaleString() : "";
        const ua = sess.userAgent || "Browser";
        $meta.textContent = seenStr ? `${seenStr} — ${ua}` : ua;

        $main.appendChild($title);
        $main.appendChild($meta);
        $item.appendChild($main);

        if (!sess.current) {
          const $revokeBtn = document.createElement("button");
          $revokeBtn.type = "button";
          $revokeBtn.className = "btn btn-outline-danger btn-sm";
          $revokeBtn.textContent = i18n("sessionRevokeBtn");
          $revokeBtn.addEventListener("click", async () => {
            setBtnLoading($revokeBtn, true);
            try {
              const resp = await request.post("./revokeSession", { id: sess.id });
              if (resp.Code === 200 && resp.Data?.sessions) {
                renderActiveSessions(resp.Data.sessions);
              }
            } catch (err) {
              showMessage({ content: err.toString(), type: "error", duration: 4000 });
            } finally {
              setBtnLoading($revokeBtn, false);
            }
          });
          $item.appendChild($revokeBtn);
        }
        $sessionsList.appendChild($item);
      });
    }

    loadActiveSessions = async () => {
      try {
        const resp = await request.get("./sessions");
        if (resp && resp.Code === 200 && resp.Data) {
          renderActiveSessions(resp.Data.sessions || []);
        }
      } catch (_) {
      }
    };

    $sessionsRefreshBtn?.addEventListener("click", async () => {
      setBtnLoading($sessionsRefreshBtn, true);
      await loadActiveSessions();
      setBtnLoading($sessionsRefreshBtn, false);
    });

    $revokeOthersBtn?.addEventListener("click", async () => {
      setBtnLoading($revokeOthersBtn, true);
      try {
        const resp = await request.post("./revokeSession", { id: "others" });
        if (resp.Code === 200 && resp.Data?.sessions) {
          renderActiveSessions(resp.Data.sessions);
        }
      } catch (err) {
        showMessage({ content: err.toString(), type: "error", duration: 4000 });
      } finally {
        setBtnLoading($revokeOthersBtn, false);
      }
    });

    // Config Export & Import
    const $exportBtn = document.getElementById("exportConfigBtn");
    const $exportSecrets = document.getElementById("exportIncludeSecrets");
    const $importBtn = document.getElementById("importConfigBtn");
    const $importFile = document.getElementById("importConfigFile");

    $exportBtn?.addEventListener("click", async () => {
      setBtnLoading($exportBtn, true);
      try {
        const resp = await request.post("./exportConfig", {
          includeSecrets: Boolean($exportSecrets?.checked),
        });
        if (resp.Code !== 200 || !resp.Data?.backup) {
          showMessage({ content: resp.Msg || "Error", type: "error", duration: 4000 });
          return;
        }
        const blob = new Blob([JSON.stringify(resp.Data.backup, null, 2)], { type: "application/json;charset=utf-8" });
        const url = URL.createObjectURL(blob);
        const a = document.createElement("a");
        a.href = url;
        a.download = `ddns-pro-backup-${new Date().toISOString().slice(0, 10)}.json`;
        document.body.appendChild(a);
        a.click();
        a.remove();
        setTimeout(() => URL.revokeObjectURL(url), 1000);
      } catch (err) {
        showMessage({ content: err.toString(), type: "error", duration: 4000 });
      } finally {
        setBtnLoading($exportBtn, false);
      }
    });

    $importBtn?.addEventListener("click", () => {
      if ($importFile) {
        $importFile.value = "";
        $importFile.click();
      }
    });

    $importFile?.addEventListener("change", async e => {
      const file = e.target.files?.[0];
      if (!file) return;
      setBtnLoading($importBtn, true);
      try {
        const rawText = await file.text();
        const parsed = JSON.parse(rawText);
        const resp = await request.post("./importConfig", parsed);
        if (resp.Code !== 200) {
          showMessage({ content: resp.Msg || "Error", type: "error", duration: 5000 });
          return;
        }
        showMessage({ content: i18n("importSuccessMsg"), type: "success", duration: 2500 });
        setTimeout(() => window.location.reload(), 600);
      } catch (err) {
        showMessage({ content: err.toString(), type: "error", duration: 5000 });
      } finally {
        setBtnLoading($importBtn, false);
      }
    });

    syncTotpUI();
    loadActiveSessions();
  })();
