/**
 * File: web/js/admin.js
 * Purpose: Frontend controller for the admin management dashboard.
 * Owner: Hussein (Frontend & Admin CRUD)
 * Expected: Manage challenges, test cases, quizzes, bug questions, and user roles via /api/admin/*.
 */

document.addEventListener("DOMContentLoaded", function () {
  const api = window.CodeRushAPI;
  const statusEl = document.getElementById("admin-status");
  const sectionEl = document.getElementById("admin-section");
  const listEl = document.getElementById("admin-list");

  const challengeForm = document.getElementById("admin-challenge-form");
  const testCaseForm = document.getElementById("admin-testcase-form");
  const quizForm = document.getElementById("admin-quiz-form");
  const bugForm = document.getElementById("admin-bug-form");

  function setStatus(msg) {
    if (statusEl) {
      statusEl.textContent = msg;
    }
  }

  function clearList() {
    if (listEl) {
      listEl.textContent = "";
    }
  }

  function appendItem(text, onEdit, onDelete) {
    if (!listEl) return;
    const row = document.createElement("div");

    const label = document.createElement("span");
    label.textContent = text + " ";
    row.appendChild(label);

    if (onEdit) {
      const editBtn = document.createElement("button");
      editBtn.type = "button";
      editBtn.textContent = "Edit";
      editBtn.addEventListener("click", onEdit);
      row.appendChild(editBtn);
    }

    if (onDelete) {
      const delBtn = document.createElement("button");
      delBtn.type = "button";
      delBtn.textContent = "Delete";
      delBtn.addEventListener("click", onDelete);
      row.appendChild(delBtn);
    }

    listEl.appendChild(row);
  }

  async function loadChallenges() {
    const rows = await api.get("/api/admin/challenges");
    clearList();
    (Array.isArray(rows) ? rows : []).forEach(function (c) {
      appendItem(
        "#" + c.id + " [" + c.difficulty + "] " + c.title + " (" + c.publish_date + ")",
        function () {
          document.getElementById("ch-id").value = c.id;
          document.getElementById("ch-title").value = c.title || "";
          document.getElementById("ch-difficulty").value = c.difficulty || "easy";
          document.getElementById("ch-date").value = String(c.publish_date || "").slice(0, 10);
          document.getElementById("ch-desc").value = c.description || "";
          document.getElementById("ch-starter").value = c.starter_code || "";
        },
        async function () {
          await api.delete("/api/admin/challenges/" + c.id);
          setStatus("Deleted challenge #" + c.id);
          loadCurrentSection();
        }
      );
    });
  }

  async function loadTestCases() {
    const cid = document.getElementById("tc-challenge-id")?.value.trim();
    clearList();
    if (!cid) {
      setStatus("Enter a Challenge ID to view test cases");
      return;
    }
    const rows = await api.get("/api/admin/challenges/" + encodeURIComponent(cid) + "/test-cases");
    (Array.isArray(rows) ? rows : []).forEach(function (tc) {
      appendItem(
        "#" + tc.id + " (hidden=" + Boolean(tc.is_hidden) + ", pts=" + tc.points_weight + ")",
        function () {
          document.getElementById("tc-id").value = tc.id;
          document.getElementById("tc-input").value = tc.input || "";
          document.getElementById("tc-output").value = tc.expected_output || "";
          document.getElementById("tc-hidden").checked = Boolean(tc.is_hidden);
          document.getElementById("tc-points").value = tc.points_weight ?? 10;
        },
        async function () {
          await api.delete(
            "/api/admin/challenges/" + encodeURIComponent(cid) + "/test-cases/" + tc.id
          );
          setStatus("Deleted test case #" + tc.id);
          loadTestCases();
        }
      );
    });
  }

  async function loadQuizzes() {
    const rows = await api.get("/api/admin/quizzes");
    clearList();
    (Array.isArray(rows) ? rows : []).forEach(function (q) {
      appendItem(
        "#" + q.id + " [" + q.language + "] " + q.title,
        function () {
          document.getElementById("qz-id").value = q.id;
          document.getElementById("qz-title").value = q.title || "";
          document.getElementById("qz-lang").value = q.language || "python";
          document.getElementById("qz-template").value = q.code_template || "";
          document.getElementById("qz-output").value = q.expected_output || "";
          document.getElementById("qz-answer").value = q.correct_answer || "";
          document.getElementById("qz-explanation").value = q.explanation || "";
        },
        async function () {
          await api.delete("/api/admin/quizzes/" + q.id);
          setStatus("Deleted quiz #" + q.id);
          loadQuizzes();
        }
      );
    });
  }

  async function loadBugs() {
    const rows = await api.get("/api/admin/bug-questions");
    clearList();
    (Array.isArray(rows) ? rows : []).forEach(function (b) {
      appendItem(
        "#" + b.id + " [" + b.language + "] " + b.title + " (line " + b.bug_line_number + ")",
        function () {
          document.getElementById("bg-id").value = b.id;
          document.getElementById("bg-title").value = b.title || "";
          document.getElementById("bg-lang").value = b.language || "python";
          document.getElementById("bg-code").value = b.buggy_code || "";
          document.getElementById("bg-line").value = b.bug_line_number ?? 1;
          document.getElementById("bg-fix").value = b.fixed_line || "";
          document.getElementById("bg-output").value = b.expected_output || "";
          document.getElementById("bg-explanation").value = b.explanation || "";
        },
        async function () {
          await api.delete("/api/admin/bug-questions/" + b.id);
          setStatus("Deleted bug question #" + b.id);
          loadBugs();
        }
      );
    });
  }

  async function loadUsers() {
    const rows = await api.get("/api/admin/users");
    clearList();
    (Array.isArray(rows) ? rows : []).forEach(function (u) {
      appendItem("#" + u.id + " " + u.username + " (" + u.email + ") · role=" + u.role);
    });
  }

  async function loadCurrentSection() {
    if (!api || !sectionEl) return;
    setStatus("Loading...");
    try {
      const sec = sectionEl.value;
      if (sec === "challenges") await loadChallenges();
      else if (sec === "test-cases") await loadTestCases();
      else if (sec === "quizzes") await loadQuizzes();
      else if (sec === "bug-questions") await loadBugs();
      else if (sec === "users") await loadUsers();
      setStatus("");
    } catch (err) {
      setStatus(err.message || "Failed to load admin data");
    }
  }

  if (challengeForm && api) {
    challengeForm.addEventListener("submit", async function (e) {
      e.preventDefault();
      const id = document.getElementById("ch-id").value.trim();
      const payload = {
        title: document.getElementById("ch-title").value.trim(),
        difficulty: document.getElementById("ch-difficulty").value,
        publish_date: document.getElementById("ch-date").value,
        description: document.getElementById("ch-desc").value,
        starter_code: document.getElementById("ch-starter").value,
      };
      try {
        if (id) {
          await api.put("/api/admin/challenges/" + encodeURIComponent(id), payload);
          setStatus("Updated challenge #" + id);
        } else {
          await api.post("/api/admin/challenges", payload);
          setStatus("Created challenge");
        }
        challengeForm.reset();
        document.getElementById("ch-id").value = "";
        loadChallenges();
      } catch (err) {
        setStatus(err.message || "Failed to save challenge");
      }
    });
  }

  if (testCaseForm && api) {
    testCaseForm.addEventListener("submit", async function (e) {
      e.preventDefault();
      const cid = document.getElementById("tc-challenge-id").value.trim();
      const id = document.getElementById("tc-id").value.trim();
      const payload = {
        input: document.getElementById("tc-input").value,
        expected_output: document.getElementById("tc-output").value,
        is_hidden: document.getElementById("tc-hidden").checked,
        points_weight: Number(document.getElementById("tc-points").value || 10),
      };
      try {
        if (id) {
          await api.put(
            "/api/admin/challenges/" + encodeURIComponent(cid) + "/test-cases/" + encodeURIComponent(id),
            payload
          );
          setStatus("Updated test case #" + id);
        } else {
          await api.post("/api/admin/challenges/" + encodeURIComponent(cid) + "/test-cases", payload);
          setStatus("Created test case");
        }
        document.getElementById("tc-id").value = "";
        loadTestCases();
      } catch (err) {
        setStatus(err.message || "Failed to save test case");
      }
    });
  }

  if (quizForm && api) {
    quizForm.addEventListener("submit", async function (e) {
      e.preventDefault();
      const id = document.getElementById("qz-id").value.trim();
      const payload = {
        title: document.getElementById("qz-title").value.trim(),
        language: document.getElementById("qz-lang").value,
        code_template: document.getElementById("qz-template").value,
        expected_output: document.getElementById("qz-output").value,
        correct_answer: document.getElementById("qz-answer").value,
        explanation: document.getElementById("qz-explanation").value,
      };
      try {
        if (id) {
          await api.put("/api/admin/quizzes/" + encodeURIComponent(id), payload);
          setStatus("Updated quiz #" + id);
        } else {
          await api.post("/api/admin/quizzes", payload);
          setStatus("Created quiz");
        }
        quizForm.reset();
        document.getElementById("qz-id").value = "";
        loadQuizzes();
      } catch (err) {
        setStatus(err.message || "Failed to save quiz");
      }
    });
  }

  if (bugForm && api) {
    bugForm.addEventListener("submit", async function (e) {
      e.preventDefault();
      const id = document.getElementById("bg-id").value.trim();
      const payload = {
        title: document.getElementById("bg-title").value.trim(),
        language: document.getElementById("bg-lang").value,
        buggy_code: document.getElementById("bg-code").value,
        bug_line_number: Number(document.getElementById("bg-line").value || 1),
        fixed_line: document.getElementById("bg-fix").value,
        expected_output: document.getElementById("bg-output").value,
        explanation: document.getElementById("bg-explanation").value,
      };
      try {
        if (id) {
          await api.put("/api/admin/bug-questions/" + encodeURIComponent(id), payload);
          setStatus("Updated bug question #" + id);
        } else {
          await api.post("/api/admin/bug-questions", payload);
          setStatus("Created bug question");
        }
        bugForm.reset();
        document.getElementById("bg-id").value = "";
        loadBugs();
      } catch (err) {
        setStatus(err.message || "Failed to save bug question");
      }
    });
  }

  if (sectionEl) {
    sectionEl.addEventListener("change", loadCurrentSection);
  }

  loadCurrentSection();
});
