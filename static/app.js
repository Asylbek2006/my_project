const textArea = document.getElementById("text");
const charCount = document.getElementById("char-count");
const submitButton = document.getElementById("submit-btn");
const clearButton = document.getElementById("clear-btn");
const copyButton = document.getElementById("copy-btn");
const resultOutput = document.getElementById("result-output");
const form = document.getElementById("ascii-form");

function updateCharacterCount() {
  if (!textArea || !charCount) {
    return;
  }

  charCount.textContent = String(textArea.value.length);
}

if (textArea) {
  updateCharacterCount();
  textArea.addEventListener("input", updateCharacterCount);
}

if (form && submitButton) {
  form.addEventListener("submit", () => {
    submitButton.disabled = true;
    submitButton.textContent = "Generating...";
  });
}

if (clearButton && textArea) {
  clearButton.addEventListener("click", () => {
    textArea.value = "";
    updateCharacterCount();
    textArea.focus();
  });
}

if (copyButton && resultOutput) {
  copyButton.addEventListener("click", async () => {
    try {
      await navigator.clipboard.writeText(resultOutput.textContent || "");
      copyButton.textContent = "Copied";
      window.setTimeout(() => {
        copyButton.textContent = "Copy Result";
      }, 1600);
    } catch (error) {
      copyButton.textContent = "Copy failed";
      window.setTimeout(() => {
        copyButton.textContent = "Copy Result";
      }, 1600);
    }
  });
}
