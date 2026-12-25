const loadingScreen = document.getElementById("loading-screen");
const loadingMessage = document.getElementById("loading-message");
const demoTitles = {
  shapes: "Shapes",
  images: "Images",
  web: "Web",
  fonts: "Fonts",
  events: "Events",
  pixelmap: "Pixelmap",
  vectors: "Vectors",
  window: "Window",
};
const demoName = new URLSearchParams(window.location.search).get("demo");
const demoTitle = demoTitles[demoName];
const wasmURL = demoTitle ? new URL(`${demoName}/main.wasm`, window.location.href) : null;

document.title = demoTitle ? `${demoTitle} example` : "Vuelto demo";

const exitDetails = document.createElement("section");
exitDetails.className = "exit-details";
exitDetails.hidden = true;

const logsHeading = document.createElement("h2");
logsHeading.textContent = "Console output";

const logsOutput = document.createElement("pre");
logsOutput.className = "demo-logs";

const exitActions = document.createElement("div");
exitActions.className = "exit-actions";

const copyButton = document.createElement("button");
copyButton.className = "copy-logs";
copyButton.type = "button";
copyButton.textContent = "Copy logs";

const copyStatus = document.createElement("span");
copyStatus.className = "copy-status";
copyStatus.setAttribute("aria-live", "polite");

exitActions.append(copyButton, copyStatus);
exitDetails.append(logsHeading, logsOutput, exitActions);
loadingScreen.append(exitDetails);

let capturedLogs = "";
const maxLogLength = 100_000;
const logDecoder = new TextDecoder();
const goFS = globalThis.fs;

if (goFS && typeof goFS.writeSync === "function") {
  const originalWriteSync = goFS.writeSync;
  goFS.writeSync = function (fd, bytes) {
    capturedLogs = (capturedLogs + logDecoder.decode(bytes, { stream: true })).slice(-maxLogLength);
    return originalWriteSync.call(this, fd, bytes);
  };
}

let firstFramePresented = false;

function hideLoadingScreen() {
  firstFramePresented = true;
  loadingScreen.classList.add("is-hidden");
}

function showStopped(message, extraLog = "") {
  window.removeEventListener("vuelto:first-frame", hideLoadingScreen);
  loadingScreen.classList.remove("is-hidden");
  loadingScreen.classList.add("has-exited");
  loadingMessage.textContent = message;
  exitDetails.hidden = false;

  capturedLogs += logDecoder.decode();
  logsOutput.textContent = [capturedLogs.trimEnd(), extraLog].filter(Boolean).join("\n\n") || "No Go output was captured.";
}

function showLoadingError(error) {
  console.error("Failed to start Vuelto demo:", error);
  showStopped("Demo failed to start", `Startup error: ${error?.stack || error}`);
}

function showRunError(error) {
  console.error("Vuelto demo exited unexpectedly:", error);
  const message = firstFramePresented ? "Demo exited unexpectedly" : "Demo failed while starting";
  showStopped(message, `Runtime error: ${error?.stack || error}`);
}

async function copyLogs() {
  try {
    await navigator.clipboard.writeText(logsOutput.textContent);
    copyStatus.textContent = "Copied.";
    return;
  } catch {
    const textArea = document.createElement("textarea");
    textArea.value = logsOutput.textContent;
    textArea.style.position = "fixed";
    textArea.style.opacity = "0";
    document.body.append(textArea);
    textArea.select();

    let copied = false;
    try {
      copied = document.execCommand("copy");
    } catch { }
    textArea.remove();
    copyStatus.textContent = copied ? "Copied." : "Copy failed; select the logs to copy them.";
  }
}

copyButton.addEventListener("click", copyLogs);
window.addEventListener("vuelto:first-frame", hideLoadingScreen, { once: true });

async function instantiateWasm(go) {
  if (WebAssembly.instantiateStreaming) {
    try {
      return await WebAssembly.instantiateStreaming(fetch(wasmURL, { cache: "no-cache" }), go.importObject);
    } catch { }
  }

  const response = await fetch(wasmURL, { cache: "no-cache" });
  if (!response.ok) {
    throw new Error(`WASM request failed with status ${response.status}`);
  }

  const bytes = await response.arrayBuffer();
  return WebAssembly.instantiate(bytes, go.importObject);
}

async function startDemo() {
  if (!wasmURL) {
    showStopped("No demo selected", `Choose one of: ${Object.keys(demoTitles).join(", ")}`);
    return;
  }

  const go = new Go();
  let exitCode = 0;
  const originalExit = go.exit;
  go.exit = (code) => {
    exitCode = code;
    originalExit(code);
  };

  const result = await instantiateWasm(go);
  go.run(result.instance).then(
    () => showStopped(`Demo exited (code ${exitCode})`, `WASM exit code: ${exitCode}`),
    showRunError,
  );
}

startDemo().catch(showLoadingError);
