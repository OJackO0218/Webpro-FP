/**
 * File: web/js/bug.js
 * Purpose: Frontend controller for Mode C (Bug Bounty shooting-gallery game).
 * Owner: Hussein (Frontend)
 * Expected: Fetch GET /api/bug-questions, render numbered code lines with textContent,
 *           track elapsed time, and submit targeted line to POST /api/bug-questions/:id/attempts.
 */

document.addEventListener("DOMContentLoaded", function () {
  const api = window.CodeRushAPI;
  const statusEl = document.getElementById("bug-status");
  const titleEl = document.getElementById("bug-title");
  const metaEl = document.getElementById("bug-meta");
  const timerEl = document.getElementById("bug-timer");
  const linesEl = document.getElementById("bug-lines");
  const feedbackEl = document.getElementById("bug-feedback");
  const nextBtn = document.getElementById("bug-next");

  let questions = [];
  let index = 0;
  let startTime = 0;
  let timerId = null;
  let answered = false;

  function setStatus(msg) {
    if (statusEl) {
      statusEl.textContent = msg;
    }
  }

  function stopTimer() {
    if (timerId !== null) {
      clearInterval(timerId);
      timerId = null;
    }
  }

  function startTimer() {
    stopTimer();
    startTime = performance.now();
    if (timerEl) timerEl.textContent = "Elapsed: 0.0s";
    timerId = setInterval(function () {
      if (timerEl) {
        const sec = ((performance.now() - startTime) / 1000).toFixed(1);
        timerEl.textContent = "Elapsed: " + sec + "s";
      }
    }, 100);
  }

  async function handleLineClick(q, lineNumber) {
    if (!api || answered) return;
    answered = true;
    stopTimer();

    const elapsedMs = Math.max(0, Math.round(performance.now() - startTime));
    setStatus("Submitting line " + lineNumber + "...");

    try {
      const res = await api.post("/api/bug-questions/" + q.id + "/attempts", {
        line_number: lineNumber,
        elapsed_ms: elapsedMs,
      });
      setStatus("");
      if (feedbackEl) {
        const parts = [];
        parts.push(
          res.correct
            ? "Hit! +" + (res.points ?? 0) + " pts (Line " + res.bug_line_number + ")"
            : "Miss. Bug was on line " + res.bug_line_number
        );
        if (res.fixed_line) parts.push("Fix: " + res.fixed_line);
        if (res.explanation) parts.push(res.explanation);
        feedbackEl.textContent = parts.join(" — ");
      }
      if (nextBtn) nextBtn.hidden = false;
    } catch (err) {
      answered = false;
      setStatus(err.message || "Failed to submit attempt");
    }
  }

  function renderQuestion() {
    stopTimer();
    answered = false;
    if (feedbackEl) feedbackEl.textContent = "";
    if (linesEl) linesEl.textContent = "";
    if (nextBtn) nextBtn.hidden = true;

    if (!questions.length) {
      if (titleEl) titleEl.textContent = "No bug questions available";
      if (metaEl) metaEl.textContent = "";
      if (timerEl) timerEl.textContent = "";
      return;
    }

    if (index >= questions.length) {
      if (titleEl) titleEl.textContent = "Range complete";
      if (metaEl) metaEl.textContent = "Reviewed " + questions.length + " snippets";
      if (timerEl) timerEl.textContent = "";
      return;
    }

    const q = questions[index];
    if (titleEl) titleEl.textContent = q.title || "Bug Question";
    if (metaEl) {
      metaEl.textContent =
        "Language: " +
        (q.language || "-") +
        " · Expected Output: " +
        (q.expected_output || "-") +
        " (" +
        (index + 1) +
        "/" +
        questions.length +
        ")";
    }

    const codeLines = String(q.buggy_code || "").split("\n");
    codeLines.forEach(function (lineText, i) {
      const lineNum = i + 1;
      const btn = document.createElement("button");
      btn.type = "button";
      btn.className = "bug-line";
      btn.textContent = lineNum + ": " + lineText;
      btn.addEventListener("click", function () {
        handleLineClick(q, lineNum);
      });
      linesEl.appendChild(btn);
    });

    startTimer();
  }

  async function loadBugs() {
    if (!api) return;
    setStatus("Loading bug questions...");
    try {
      const list = await api.get("/api/bug-questions");
      questions = Array.isArray(list) ? list : [];
      index = 0;
      setStatus("");
      renderQuestion();
    } catch (err) {
      setStatus(err.message || "Failed to load bug questions");
    }
  }

  if (nextBtn) {
    nextBtn.addEventListener("click", function () {
      index += 1;
      renderQuestion();
    });
  }

  loadBugs();
});
