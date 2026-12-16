// Admin template edit form validation
document.addEventListener("DOMContentLoaded", function () {
  const templateContent = document.getElementById("template-content");
  const validationError = document.getElementById("validation-error");
  const validationStatus = document.getElementById("validation-status");
  const enabledToggle = document.getElementById("template-enabled");
  const saveBtn = document.getElementById("save-btn");
  const previewBtn = document.getElementById("preview-btn");
  const form = document.getElementById("edit-template-form");

  let validationTimer = null;

  const previewHost =
    window.location.protocol + "//" + window.location.hostname + ":" + 8080;

  function validateTemplate() {
    if (!templateContent) return true;
    const content = templateContent.value;

    // Clear previous timer
    if (validationTimer) {
      clearTimeout(validationTimer);
    }

    // Debounce validation
    validationTimer = setTimeout(function () {
      // Check Handlebars syntax by trying to compile with raymond via API
      fetch("/api/template/validate", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ template: content }),
      })
        .then((response) => response.json())
        .then((data) => {
          if (data.valid) {
            if (validationError) validationError.classList.add("hidden");
            if (validationStatus) validationStatus.classList.remove("hidden");
            if (saveBtn) saveBtn.disabled = false;
          } else {
            if (validationError) {
              validationError.classList.remove("hidden");
              validationError.textContent =
                data.error || "Invalid template syntax";
            }
            if (validationStatus) validationStatus.classList.add("hidden");
            if (saveBtn) saveBtn.disabled = true;
          }
        })
        .catch(function () {
          // On network error, allow save (server will validate)
          if (validationError) validationError.classList.add("hidden");
          if (validationStatus) validationStatus.classList.add("hidden");
          if (saveBtn) saveBtn.disabled = false;
        });
    }, 500);
  }

  if (templateContent) {
    templateContent.addEventListener("input", validateTemplate);
  }

  // Initial validation
  validateTemplate();

  // Handle preview button
  if (previewBtn && form) {
    previewBtn.addEventListener("click", function () {
      const restoreAction = form.action;
      const restoreTarget = form.target;
      try {
        form.action = `${previewHost}/preview/template`;
        form.target = "_blank";
        form.submit();
      } finally {
        form.action = restoreAction;
        form.target = restoreTarget;
      }
    });
  }
});
