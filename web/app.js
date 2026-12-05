const copyBtn = document.getElementById("copy-btn");

if (copyBtn) {
  copyBtn.addEventListener("click", () => {
    const link = document.getElementById("short-url");
    if (!link) return;

    navigator.clipboard.writeText(link.textContent).then(() => {
      copyBtn.textContent = "Copied!";
      setTimeout(() => {
        copyBtn.textContent = "Copy";
      }, 1500);
    });
  });
}
