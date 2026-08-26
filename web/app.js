const healthEl = document.querySelector("#health");
const tokenEl = document.querySelector("#admin-token");

async function refresh() {
  healthEl.textContent = "Loading";
  const token = tokenEl.value.trim() || "development-token";
  try {
    const response = await fetch("/readyz", {
      headers: { Authorization: `Bearer ${token}` }
    });
    healthEl.textContent = `${response.status} ${await response.text()}`;
  } catch (error) {
    healthEl.textContent = error instanceof Error ? error.message : String(error);
  }
}

document.querySelector("#refresh").addEventListener("click", refresh);
refresh();
