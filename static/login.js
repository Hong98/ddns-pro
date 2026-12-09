document.addEventListener("DOMContentLoaded", () => {
  const langMeta = document.querySelector('meta[name="ddns-pro-lang"]');
  const serverLang = langMeta ? langMeta.content : "";
  const $totpGroup = document.getElementById("totpGroup");
  const $totpInput = document.getElementById("TOTPCode");

  document.querySelectorAll(".login_btn").forEach(($el) => {
    $el.addEventListener("click", async (e) => {
      e.preventDefault();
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
            $totpGroup.style.display = "";
            $totpInput.focus();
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
          window.location.href = "./";
        }
      } catch (err) {
        showMessage({
          content: err.toString(),
          type: "error",
          duration: 5000,
        });
      }
    });
  });
});
