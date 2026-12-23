const loadingScreen = document.getElementById("loading-screen");
const loadingMessage = document.getElementById("loading-message");

function hideLoadingScreen() {
  loadingScreen.classList.add("is-hidden");
}

function showLoadingError(error) {
  console.error("Failed to start Vuelto demo:", error);
  window.removeEventListener("vuelto:first-frame", hideLoadingScreen);
  loadingScreen.classList.remove("is-hidden");
  loadingScreen.classList.add("has-error");
  loadingMessage.textContent = "Couldn't load this demo. Try refreshing the page.";
}

window.addEventListener("vuelto:first-frame", hideLoadingScreen, { once: true });

async function instantiateWasm(go) {
  if (WebAssembly.instantiateStreaming) {
    try {
      return await WebAssembly.instantiateStreaming(fetch("main.wasm"), go.importObject);
    } catch { }
  }

  const response = await fetch("main.wasm");
  if (!response.ok) {
    throw new Error(`WASM request failed with status ${response.status}`);
  }

  const bytes = await response.arrayBuffer();
  return WebAssembly.instantiate(bytes, go.importObject);
}

async function startDemo() {
  const go = new Go();
  const result = await instantiateWasm(go);
  go.run(result.instance).catch(showLoadingError);
}

startDemo().catch(showLoadingError);
