/**
 * File: web/js/leaderboard.js
 * Purpose: Frontend controller for the global and per-mode leaderboard page.
 * Owner: Hussein (Frontend)
 * Expected: Fetch GET /api/leaderboard (with optional mode filter) and render rows with textContent.
 */

document.addEventListener("DOMContentLoaded", function () {
  const api = window.CodeRushAPI;
  const statusEl = document.getElementById("leaderboard-status");
  const filterEl = document.getElementById("leaderboard-mode");
  const bodyEl = document.getElementById("leaderboard-body");

  function setStatus(msg) {
    if (statusEl) {
      statusEl.textContent = msg;
    }
  }

  function renderRows(rows) {
    if (!bodyEl) return;
    bodyEl.textContent = "";

    const list = Array.isArray(rows) ? rows : [];
    if (list.length === 0) {
      const tr = document.createElement("tr");
      const td = document.createElement("td");
      td.colSpan = 3;
      td.textContent = "No scores recorded yet.";
      tr.appendChild(td);
      bodyEl.appendChild(tr);
      return;
    }

    list.forEach(function (entry, idx) {
      const tr = document.createElement("tr");

      const rankTd = document.createElement("td");
      rankTd.textContent = String(entry.rank ?? idx + 1);

      const userTd = document.createElement("td");
      userTd.textContent = entry.username || "";

      const ptsTd = document.createElement("td");
      ptsTd.textContent = String(entry.total_points ?? 0);

      tr.appendChild(rankTd);
      tr.appendChild(userTd);
      tr.appendChild(ptsTd);
      bodyEl.appendChild(tr);
    });
  }

  async function loadLeaderboard() {
    if (!api) return;
    const mode = filterEl ? filterEl.value : "";
    const query = mode ? "?mode=" + encodeURIComponent(mode) : "";

    setStatus("Loading leaderboard...");
    try {
      const rows = await api.get("/api/leaderboard" + query);
      setStatus("");
      renderRows(rows);
    } catch (err) {
      setStatus(err.message || "Failed to load leaderboard");
      renderRows([]);
    }
  }

  if (filterEl) {
    filterEl.addEventListener("change", loadLeaderboard);
  }

  loadLeaderboard();
});
