const loadingScreen = document.getElementById("loading-screen");
const loadingMessage = document.getElementById("loading-message");

let canvasObserver;

function hideLoadingScreen() {
  loadingScreen.classList.add("is-hidden");
  canvasObserver.disconnect();
}

function showLoadingError(error) {
  console.error("Failed to start Vuelto demo:", error);
  canvasObserver.disconnect();
  loadingScreen.classList.remove("is-hidden");
  loadingScreen.classList.add("has-error");
  loadingMessage.textContent = "Couldn't load this demo. Try refreshing the page.";
}

function checkForCanvas() {
  if (document.getElementById("vuelto")) {
    hideLoadingScreen();
  }
}

canvasObserver = new MutationObserver(checkForCanvas);
canvasObserver.observe(document.body, { childList: true });
checkForCanvas();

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
