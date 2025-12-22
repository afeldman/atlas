const ALLOWED = ["ask", "plan", "agent", "second_brain"];

function setActive(mode) {
  const activeEl = document.getElementById("active");
  activeEl.textContent = mode;
  document.querySelectorAll(".btn").forEach((btn) => {
    btn.classList.toggle("active", btn.dataset.mode === mode);
  });
}

async function loadState() {
  try {
    const [stateRes, provRes] = await Promise.all([
      fetch("/api/state"),
      fetch("/api/providers"),
    ]);
    const state = await stateRes.json();
    const prov = await provRes.json();
    const providerSelect = document.getElementById("provider");
    providerSelect.innerHTML = "";
    (prov.providers || []).forEach((p) => {
      const opt = document.createElement("option");
      opt.value = p;
      opt.textContent = p;
      providerSelect.appendChild(opt);
    });
    providerSelect.value = prov.selectedProvider || state.provider || "lmstudio";
    document.getElementById("model").value = prov.selectedModel || state.model || "";
    document.getElementById("description").value = state.description || "";
    if (ALLOWED.includes(state.mode)) setActive(state.mode);
  } catch (e) {
    setActive("ask");
  }
}

async function selectMode(mode) {
  try {
    const res = await fetch("/api/select", {
      method: "POST",
      headers: { "content-type": "application/json" },
      body: JSON.stringify({ mode }),
    });
    const data = await res.json();
    if (data.ok) setActive(data.mode);
    // Execute immediately with current provider/model/description
    const provider = document.getElementById("provider").value;
    const model = document.getElementById("model").value;
    const description = document.getElementById("description").value;
    const execRes = await fetch("/api/execute", {
      method: "POST",
      headers: { "content-type": "application/json" },
      body: JSON.stringify({ mode, provider, model, description }),
    });
    const execData = await execRes.json();
    if (execData.ok) {
      const ans = document.getElementById("answer");
      ans.value = execData.content || "";
    }
  } catch (e) {}
}

document.addEventListener("DOMContentLoaded", () => {
  loadState();
  document.querySelectorAll(".btn").forEach((btn) => {
    btn.addEventListener("click", () => {
      const mode = btn.dataset.mode;
      if (!ALLOWED.includes(mode)) return;
      selectMode(mode);
    });
  });

  const providerSelect = document.getElementById("provider");
  const modelInput = document.getElementById("model");
  const descInput = document.getElementById("description");

  providerSelect.addEventListener("change", () => {
    const provider = providerSelect.value;
    const model = modelInput.value;
    fetch("/api/config", {
      method: "POST",
      headers: { "content-type": "application/json" },
      body: JSON.stringify({ provider, model }),
    }).catch(() => {});
  });

  modelInput.addEventListener("change", () => {
    const provider = providerSelect.value;
    const model = modelInput.value;
    fetch("/api/config", {
      method: "POST",
      headers: { "content-type": "application/json" },
      body: JSON.stringify({ provider, model }),
    }).catch(() => {});
  });

  let descTimer;
  descInput.addEventListener("input", () => {
    clearTimeout(descTimer);
    descTimer = setTimeout(() => {
      fetch("/api/describe", {
        method: "POST",
        headers: { "content-type": "application/json" },
        body: JSON.stringify({ description: descInput.value }),
      }).catch(() => {});
    }, 300);
  });
});
