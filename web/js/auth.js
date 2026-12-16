/**
 * File: web/js/auth.js
 * Purpose: Frontend controller for login, register, and session check / logout flows.
 * Owner: Hussein (Frontend)
 * Expected: Bind form submit listeners (no inline handlers), call /api/auth/* via CodeRushAPI,
 *           and render messages safely using textContent.
 */

document.addEventListener("DOMContentLoaded", function () {
  const api = window.CodeRushAPI;
  const statusEl = document.getElementById("auth-status");

  function setStatus(message) {
    if (statusEl) {
      statusEl.textContent = message;
    }
  }

  const loginForm = document.getElementById("login-form");
  if (loginForm && api) {
    loginForm.addEventListener("submit", async function (event) {
      event.preventDefault();
      const email = document.getElementById("login-email")?.value.trim() || "";
      const password = document.getElementById("login-password")?.value || "";

      try {
        const res = await api.post("/api/auth/login", { email: email, password: password });
        const user = (res && res.user) || res;
        setStatus("Logged in as " + (user.username || user.email));
        window.location.href = "/dashboard.html";
      } catch (err) {
        setStatus(err.message || "Login failed");
      }
    });
  }

  const registerForm = document.getElementById("register-form");
  if (registerForm && api) {
    registerForm.addEventListener("submit", async function (event) {
      event.preventDefault();
      const username = document.getElementById("register-username")?.value.trim() || "";
      const email = document.getElementById("register-email")?.value.trim() || "";
      const password = document.getElementById("register-password")?.value || "";

      try {
        await api.post("/api/auth/register", {
          username: username,
          email: email,
          password: password,
        });
        setStatus("Account created. Redirecting to login...");
        window.location.href = "/login.html";
      } catch (err) {
        setStatus(err.message || "Registration failed");
      }
    });
  }

  const logoutBtn = document.getElementById("logout-btn");
  if (logoutBtn && api) {
    logoutBtn.addEventListener("click", async function () {
      try {
        await api.post("/api/auth/logout", {});
        window.location.href = "/login.html";
      } catch (err) {
        setStatus(err.message || "Logout failed");
      }
    });
  }

  const profileEl = document.getElementById("user-profile");
  if (profileEl && api) {
    api
      .get("/api/me")
      .then(function (me) {
        profileEl.textContent =
          "User: " + me.username + " (" + me.email + ") · Role: " + me.role;
      })
      .catch(function (err) {
        profileEl.textContent = err.message || "Not signed in";
      });
  }
});
