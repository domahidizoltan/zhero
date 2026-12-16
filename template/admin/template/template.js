// Admin template edit form validation
document.addEventListener("DOMContentLoaded", function () {
  const templateContent = document.getElementById("template-content");
  const validationError = document.getElementById("validation-error");
  const validationStatus = document.getElementById("validation-status");
  const enabledToggle = document.getElementById("template-enabled");
  const saveBtn = document.getElementById("save-btn");
  const previewBtn = document.getElementById("preview-btn");
  const templateForm = document.getElementById("template-form");

  let validationTimer = null;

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
        body: JSON.stringify({ template: content })
      })
      .then(response => response.json())
      .then(data => {
        if (data.valid) {
          if (validationError) validationError.classList.add("hidden");
          if (validationStatus) validationStatus.classList.remove("hidden");
          if (saveBtn) saveBtn.disabled = false;
        } else {
          if (validationError) {
            validationError.classList.remove("hidden");
            validationError.textContent = data.error || "Invalid template syntax";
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
  if (previewBtn && templateForm) {
    previewBtn.addEventListener("click", function () {
      const content = templateContent.value;
      const schemaName = "{{schemaName}}";
      const viewKind = "{{#if isPage}}page{{else if isSchemaList}}list{{else}}detail{{/if}}";
      const identifier = "{{identifier}}";

      // Create a temporary form to post to preview endpoint
      const form = document.createElement("form");
      form.method = "POST";
      form.action = "/preview/template";
      form.target = "_blank";

      const contentInput = document.createElement("input");
      contentInput.type = "hidden";
      contentInput.name = "template_content";
      contentInput.value = content;
      form.appendChild(contentInput);

      const schemaInput = document.createElement("input");
      schemaInput.type = "hidden";
      schemaInput.name = "schema_name";
      schemaInput.value = schemaName;
      form.appendChild(schemaInput);

      const viewInput = document.createElement("input");
      viewInput.type = "hidden";
      viewInput.name = "view_kind";
      viewInput.value = viewKind;
      form.appendChild(viewInput);

      if (identifier) {
        const idInput = document.createElement("input");
        idInput.type = "hidden";
        idInput.name = "identifier";
        idInput.value = identifier;
        form.appendChild(idInput);
      }

      document.body.appendChild(form);
      form.submit();
      document.body.removeChild(form);
    });
  }
});