/**
 * File: web/js/daily.js
 * Purpose: Frontend controller for Mode A (Daily Coding Challenge).
 * Owner: Hussein (Frontend)
 * Expected: Fetch GET /api/challenges/daily, submit code to POST /api/submissions,
 *           poll/display results using textContent only.
 */

document.addEventListener("DOMContentLoaded", function () {
  const api = window.CodeRushAPI;
  const statusEl = document.getElementById("daily-status");
  const titleEl = document.getElementById("daily-title");
  const metaEl = document.getElementById("daily-meta");
  const descEl = document.getElementById("daily-description");
  const samplesEl = document.getElementById("daily-samples");
  const langEl = document.getElementById("daily-language");
  const codeEl = document.getElementById("daily-code");
  const formEl = document.getElementById("daily-form");
  const outputEl = document.getElementById("daily-output");

  let currentChallenge = null;

  function setStatus(msg) {
    if (statusEl) {
      statusEl.textContent = msg;
    }
  }

  function renderSamples(cases) {
    if (!samplesEl) return;
    samplesEl.textContent = "";
    const list = Array.isArray(cases) ? cases : [];
    if (list.length === 0) {
      samplesEl.textContent = "No sample test cases.";
      return;
    }
    list.forEach(function (tc, idx) {
      const box = document.createElement("div");
      const label = document.createElement("strong");
      label.textContent = "Sample " + (idx + 1);
      const pre = document.createElement("pre");
      pre.textContent =
        "Input:\n" + (tc.input || "") + "\nExpected Output:\n" + (tc.expected_output || "");
      box.appendChild(label);
      box.appendChild(pre);
      samplesEl.appendChild(box);
    });
  }

  async function loadDaily() {
    if (!api) return;
    setStatus("Loading daily challenge...");
    try {
      const ch = await api.get("/api/challenges/daily");
      currentChallenge = ch;
      if (titleEl) titleEl.textContent = ch.title || "Daily Challenge";
      if (metaEl) {
        metaEl.textContent =
          "Difficulty: " + (ch.difficulty || "-") + " · Date: " + (ch.publish_date || "-");
      }
      if (descEl) descEl.textContent = ch.description || "";
      if (codeEl && !codeEl.value) {
        codeEl.value = ch.starter_code || "";
      }
      renderSamples(ch.sample_test_cases);
      setStatus("");
    } catch (err) {
      setStatus(err.message || "Failed to load daily challenge");
    }
  }

  if (formEl && api) {
    formEl.addEventListener("submit", async function (event) {
      event.preventDefault();
      if (!currentChallenge) {
        setStatus("No challenge loaded");
        return;
      }
      const language = langEl ? langEl.value : "python";
      const sourceCode = codeEl ? codeEl.value : "";

      setStatus("Submitting...");
      if (outputEl) outputEl.textContent = "";

      try {
        const res = await api.post("/api/submissions", {
          challenge_id: currentChallenge.id,
          language: language,
          source_code: sourceCode,
        });
        setStatus("");
        if (outputEl) {
          const lines = [
            "Status: " + (res.status || ""),
            "Time: " + (res.time_ms ?? 0) + " ms · Memory: " + (res.memory_kb ?? 0) + " KB",
            "Points: " + (res.points ?? 0),
          ];
          if (res.stdout) lines.push("Stdout:\n" + res.stdout);
          if (res.stderr) lines.push("Stderr:\n" + res.stderr);
          outputEl.textContent = lines.join("\n");
        }
      } catch (err) {
        setStatus(err.message || "Submission failed");
      }
    });
  }

  loadDaily();
});
