// Admin template edit form validation
document.addEventListener("DOMContentLoaded", function () {
  const templateContent = document.getElementById("template-content");
  const validationError = document.getElementById("template-validation-error");
  const enabledToggle = document.getElementById("template-enabled");
  const saveBtn = document.getElementById("save-btn");
  const metaFields = document.getElementById("meta-fields");
  const templateField = document.getElementById("template-field");

  function validateTemplate() {
    if (!templateContent) return true;
    const content = templateContent.value;
    const hasMeta = content.includes("{{meta}}");
    const hasBody = content.includes("{{body}}");
    const isValid = hasMeta && hasBody;

    if (validationError) {
      validationError.style.display = isValid ? "none" : "block";
    }

    if (saveBtn) {
      saveBtn.disabled = !isValid;
    }

    return isValid;
  }

  // Initial state
  validateTemplate();
});

