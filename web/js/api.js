/**
 * File: web/js/api.js
 * Purpose: Shared fetch wrapper for calling the CodeRush JSON API.
 * Owner: Hussein (frontend integration), Nella (CSRF header contract)
 * Expected: Sends same-origin cookies, attaches X-CSRF-Token on mutating requests,
 *           parses standard error envelopes, and handles 401/403/429 responses.
 */

(function (global) {
  "use strict";

  function getCSRFToken() {
    const meta = document.querySelector('meta[name="csrf-token"]');
    if (meta && meta.getAttribute("content")) {
      return meta.getAttribute("content");
    }

    const cookies = document.cookie ? document.cookie.split(";") : [];
    for (let i = 0; i < cookies.length; i += 1) {
      const part = cookies[i].trim();
      if (part.startsWith("csrf_token=")) {
        return decodeURIComponent(part.slice("csrf_token=".length));
      }
    }
    return "";
  }

  async function request(path, options) {
    const opts = options || {};
    const method = (opts.method || "GET").toUpperCase();
    const headers = Object.assign(
      {
        Accept: "application/json",
      },
      opts.headers || {}
    );

    if (opts.body !== undefined && !(opts.body instanceof FormData)) {
      headers["Content-Type"] = "application/json";
    }

    if (method !== "GET" && method !== "HEAD" && method !== "OPTIONS") {
      const csrfToken = getCSRFToken();
      if (csrfToken) {
        headers["X-CSRF-Token"] = csrfToken;
      }
    }

    const response = await fetch(path, {
      method: method,
      credentials: "same-origin",
      headers: headers,
      body:
        opts.body !== undefined && !(opts.body instanceof FormData)
          ? JSON.stringify(opts.body)
          : opts.body,
    });

    let payload = null;
    const contentType = response.headers.get("content-type") || "";
    if (contentType.includes("application/json")) {
      payload = await response.json();
    }

    if (!response.ok) {
      const errMessage =
        (payload && payload.error && payload.error.message) ||
        response.statusText ||
        "Request failed";
      const errCode =
        (payload && payload.error && payload.error.code) || "http_error";

      if (response.status === 401) {
        console.warn("Unauthorized (401): redirect to /login.html when auth is active.");
      } else if (response.status === 403) {
        console.warn("Forbidden (403): insufficient permissions or invalid CSRF token.");
      } else if (response.status === 429) {
        console.warn("Rate limited (429): please wait before retrying.");
      }

      const error = new Error(errMessage);
      error.status = response.status;
      error.code = errCode;
      error.payload = payload;
      throw error;
    }

    return payload;
  }

  global.CodeRushAPI = {
    request: request,
    get: function (path) {
      return request(path, { method: "GET" });
    },
    post: function (path, body) {
      return request(path, { method: "POST", body: body });
    },
    put: function (path, body) {
      return request(path, { method: "PUT", body: body });
    },
    patch: function (path, body) {
      return request(path, { method: "PATCH", body: body });
    },
    delete: function (path) {
      return request(path, { method: "DELETE" });
    },
  };
})(window);
