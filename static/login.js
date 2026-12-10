document.addEventListener("DOMContentLoaded", () => {
  clearTabSessionState();
  const langMeta = document.querySelector('meta[name="ddns-pro-lang"]');
  const serverLang = langMeta ? langMeta.content : "";
  const $totpGroup = document.getElementById("totpGroup");
  const $totpInput = document.getElementById("TOTPCode");
  const $totpForgotWrap = document.getElementById("totpForgotWrap");
  const $forgotTotpBtn = document.getElementById("forgotTotpBtn");
  const $recoveryGroup = document.getElementById("totpRecoveryGroup");
  const $recoveryHintText = document.getElementById("recoveryHintText");
  const $recoveryCode = document.getElementById("RecoveryCode");
  const $recoveryRekeyBtn = document.getElementById("recoveryRekeyBtn");
  const $recoveryDisableBtn = document.getElementById("recoveryDisableBtn");
  const $recoveryResendBtn = document.getElementById("recoveryResendBtn");
  const $recoveryBackBtn = document.getElementById("recoveryBackBtn");
  const $rekeyGroup = document.getElementById("totpRekeyGroup");
  const $rekeyQrCard = document.getElementById("rekeyQrCard");
  const $rekeySecretValue = document.getElementById("rekeySecretValue");
  const $rekeyCodeInput = document.getElementById("rekeyCodeInput");
  const $rekeyConfirmBtn = document.getElementById("rekeyConfirmBtn");
  const $rekeySkipBtn = document.getElementById("rekeySkipBtn");
  const $loginForm = document.getElementById("login");
  const $loginBtn = document.querySelector(".login_btn");
  let activeMode = "login";

  function setCSRFMeta(token) {
    if (!token) return;
    let meta = document.querySelector('meta[name="csrf-token"]');
    if (!meta) {
      meta = document.createElement("meta");
      meta.setAttribute("name", "csrf-token");
      document.head.appendChild(meta);
    }
    meta.setAttribute("content", token);
  }

  function showMode(mode) {
    activeMode = mode || "login";
    if ($totpGroup) $totpGroup.style.display = mode === "totp" ? "" : "none";
    if ($recoveryGroup) $recoveryGroup.style.display = mode === "recovery" ? "" : "none";
    if ($rekeyGroup) $rekeyGroup.style.display = mode === "rekey" ? "" : "none";
    if ($loginBtn) $loginBtn.style.display = (mode === "recovery" || mode === "rekey") ? "none" : "";
  }

  $loginForm?.addEventListener("submit", (e) => {
    e.preventDefault();
    if (activeMode === "rekey") {
      $rekeyConfirmBtn?.click();
      return;
    }
    if (activeMode === "recovery") {
      return;
    }
    $loginBtn?.click();
  });

  async function sendRecoveryEmail($triggerBtn) {
    const payload = {
      Username: document.getElementById("Username").value,
      Password: document.getElementById("Password").value,
    };
    setBtnLoading($triggerBtn, true);
    try {
      const resp = await request.post("./totpRecoverySend", payload);
      if (resp.Code !== 200) {
        showMessage({ content: resp.Msg || "Error", type: "error", duration: 5000 });
        return false;
      }
      if ($recoveryHintText) {
        $recoveryHintText.textContent = resp.Msg || "";
      }
      showMode("recovery");
      showMessage({ content: resp.Msg || "OK", type: "success", duration: 4000 });
      return true;
    } finally {
      setBtnLoading($triggerBtn, false);
    }
  }

  async function verifyRecovery(action, $triggerBtn) {
    const code = ($recoveryCode?.value || "").trim();
    const payload = {
      Username: document.getElementById("Username").value,
      Password: document.getElementById("Password").value,
      RecoveryCode: code,
      Action: action,
    };
    setBtnLoading($triggerBtn, true);
    try {
      const resp = await request.post("./totpRecoveryVerify", payload);
      if (resp.Code !== 200) {
        showMessage({ content: resp.Msg || "Error", type: "error", duration: 5000 });
        return;
      }
      if (serverLang) {
        localStorage.setItem("lang", serverLang);
      }
      if (action === "rekey" && resp.Data && resp.Data.qrDataUri && resp.Data.qrDataUri.startsWith("data:image/png;base64,")) {
        setCSRFMeta(resp.Data.csrfToken);
        if ($rekeyQrCard) {
          $rekeyQrCard.textContent = "";
          const qrImg = document.createElement("img");
          qrImg.className = "totp-qr-img";
          qrImg.alt = "New 2FA QR Code";
          qrImg.width = 168;
          qrImg.height = 168;
          qrImg.src = resp.Data.qrDataUri;
          $rekeyQrCard.appendChild(qrImg);
        }
        if ($rekeySecretValue) $rekeySecretValue.value = resp.Data.secret || "";
        showMode("rekey");
        return;
      }
      clearTabSessionState();
      window.location.href = "./";
    } catch (err) {
      showMessage({ content: err.toString(), type: "error", duration: 5000 });
    } finally {
      setBtnLoading($triggerBtn, false);
    }
  }

  $forgotTotpBtn?.addEventListener("click", async () => {
    try {
      await sendRecoveryEmail($forgotTotpBtn);
    } catch (err) {
      showMessage({ content: err.toString(), type: "error", duration: 5000 });
    }
  });

  $recoveryResendBtn?.addEventListener("click", async () => {
    try {
      await sendRecoveryEmail($recoveryResendBtn);
    } catch (err) {
      showMessage({ content: err.toString(), type: "error", duration: 5000 });
    }
  });

  $recoveryBackBtn?.addEventListener("click", () => {
    showMode("totp");
  });

  $recoveryDisableBtn?.addEventListener("click", () => verifyRecovery("disable", $recoveryDisableBtn));
  $recoveryRekeyBtn?.addEventListener("click", () => verifyRecovery("rekey", $recoveryRekeyBtn));

  $rekeyConfirmBtn?.addEventListener("click", async () => {
    const code = ($rekeyCodeInput?.value || "").trim();
    setBtnLoading($rekeyConfirmBtn, true);
    try {
      const resp = await request.post("./totpEnable", { Code: code });
      if (resp.Code !== 200) {
        showMessage({ content: resp.Msg || "Error", type: "error", duration: 5000 });
        return;
      }
      clearTabSessionState();
      window.location.href = "./";
    } catch (err) {
      showMessage({ content: err.toString(), type: "error", duration: 5000 });
    } finally {
      setBtnLoading($rekeyConfirmBtn, false);
    }
  });

  $rekeySkipBtn?.addEventListener("click", () => {
    clearTabSessionState();
    window.location.href = "./";
  });

  document.querySelectorAll(".login_btn").forEach(($el) => {
    $el.addEventListener("click", async (e) => {
      e.preventDefault();
      setBtnLoading($el, true);
      try {
        const payload = {
          Username: document.getElementById("Username").value,
          Password: document.getElementById("Password").value,
        };
        if ($totpInput && $totpInput.value.trim()) {
          payload.TOTPCode = $totpInput.value.trim();
        }
        const resp = await request.post("./loginFunc", payload);

        if (resp.Code !== 200) {
          if (serverLang) {
            localStorage.setItem("lang", serverLang);
          }
          if (resp.Data && resp.Data.totpRequired && $totpGroup && $totpInput) {
            showMode("totp");
            if ($totpForgotWrap) {
              $totpForgotWrap.style.display = resp.Data.recoveryAvailable ? "" : "none";
            }
            showMessage({
              content: resp.Msg,
              type: "info",
              duration: 5000,
            });
            return;
          }
          showMessage({
            content: resp.Msg,
            type: "error",
            duration: 5000,
          });
        } else {
          if (serverLang) {
            localStorage.setItem("lang", serverLang);
          }
          clearTabSessionState();
          window.location.href = "./";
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
});
