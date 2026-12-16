/**
 * File: web/js/quiz.js
 * Purpose: Frontend controller for Mode B (Complete the Code).
 * Owner: Hussein (Frontend)
 * Expected: Fetch GET /api/quizzes, render code template safely with textContent,
 *           and submit fill-in-the-blank answers to POST /api/quizzes/:id/answers.
 */

document.addEventListener("DOMContentLoaded", function () {
  const api = window.CodeRushAPI;
  const statusEl = document.getElementById("quiz-status");
  const titleEl = document.getElementById("quiz-title");
  const metaEl = document.getElementById("quiz-meta");
  const templateEl = document.getElementById("quiz-template");
  const formEl = document.getElementById("quiz-form");
  const answerEl = document.getElementById("quiz-answer");
  const feedbackEl = document.getElementById("quiz-feedback");
  const nextBtn = document.getElementById("quiz-next");

  let quizzes = [];
  let index = 0;

  function setStatus(msg) {
    if (statusEl) {
      statusEl.textContent = msg;
    }
  }

  function renderCurrent() {
    if (feedbackEl) feedbackEl.textContent = "";
    if (answerEl) {
      answerEl.value = "";
      answerEl.disabled = false;
    }
    if (nextBtn) nextBtn.hidden = true;

    if (!quizzes.length) {
      if (titleEl) titleEl.textContent = "No quizzes available";
      if (metaEl) metaEl.textContent = "";
      if (templateEl) templateEl.textContent = "";
      return;
    }

    if (index >= quizzes.length) {
      if (titleEl) titleEl.textContent = "Quiz session finished";
      if (metaEl) metaEl.textContent = "Completed " + quizzes.length + " quizzes";
      if (templateEl) templateEl.textContent = "";
      if (answerEl) answerEl.disabled = true;
      return;
    }

    const q = quizzes[index];
    if (titleEl) titleEl.textContent = q.title || "Quiz";
    if (metaEl) {
      metaEl.textContent =
        "Language: " +
        (q.language || "-") +
        " · Expected Output: " +
        (q.expected_output || "-") +
        " (" +
        (index + 1) +
        "/" +
        quizzes.length +
        ")";
    }
    if (templateEl) templateEl.textContent = q.code_template || "";
  }

  async function loadQuizzes() {
    if (!api) return;
    setStatus("Loading quizzes...");
    try {
      const list = await api.get("/api/quizzes");
      quizzes = Array.isArray(list) ? list : [];
      index = 0;
      setStatus("");
      renderCurrent();
    } catch (err) {
      setStatus(err.message || "Failed to load quizzes");
    }
  }

  if (formEl && api) {
    formEl.addEventListener("submit", async function (event) {
      event.preventDefault();
      const q = quizzes[index];
      if (!q) return;

      const ans = answerEl ? answerEl.value.trim() : "";
      if (!ans) {
        setStatus("Enter an answer");
        return;
      }

      setStatus("Checking answer...");
      try {
        const res = await api.post("/api/quizzes/" + q.id + "/answers", { answer: ans });
        setStatus("");
        if (feedbackEl) {
          const verdict = res.correct
            ? "Correct (+" + (res.points ?? 0) + " pts)"
            : "Incorrect";
          feedbackEl.textContent = verdict + (res.explanation ? " — " + res.explanation : "");
        }
        if (nextBtn) nextBtn.hidden = false;
      } catch (err) {
        setStatus(err.message || "Failed to submit answer");
      }
    });
  }

  if (nextBtn) {
    nextBtn.addEventListener("click", function () {
      index += 1;
      renderCurrent();
    });
  }

  loadQuizzes();
});
