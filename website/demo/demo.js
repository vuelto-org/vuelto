const params = new URLSearchParams(window.location.search);
const isEmbed = params.get("embed") === "1";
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
const demoName = params.get("demo");
const demoTitle = demoTitles[demoName];

document.title = demoTitle ? `${demoTitle} example` : "Vuelto demo";

function initShell() {
  const demoBadge = document.getElementById("demo-badge");
  const demoFrame = document.getElementById("demo-frame");
  const demoIframe = document.getElementById("demo-iframe");
  const fullscreenButton = document.getElementById("fullscreen-button");
  const shellError = document.getElementById("shell-error");
  const shellDemoList = document.getElementById("shell-demo-list");

  if (!demoTitle) {
    demoIframe.hidden = true;
    shellError.hidden = false;
    for (const [slug, label] of Object.entries(demoTitles)) {
      const link = document.createElement("a");
      link.className = "shell-demo-link";
      const url = new URL(window.location.href);
      url.searchParams.set("demo", slug);
      url.searchParams.delete("embed");
      link.href = url.toString();
      link.textContent = label;
      shellDemoList.append(link);
    }
    return;
  }

  demoBadge.textContent = demoTitle;
  demoBadge.hidden = false;

  const embedURL = new URL(window.location.href);
  embedURL.searchParams.set("embed", "1");
  demoIframe.title = `${demoTitle} demo`;
  demoIframe.src = embedURL.toString();

  function focusDemo() {
    try {
      demoIframe.focus();
    } catch { }
  }

  demoIframe.addEventListener("load", focusDemo);
  window.addEventListener("message", (event) => {
    if (event.source !== demoIframe.contentWindow) {
      return;
    }
    if (window.location.origin !== "null" && event.origin !== window.location.origin) {
      return;
    }
    if (event.data?.type === "vuelto:first-frame") {
      focusDemo();
    }
  });

  if (document.fullscreenEnabled && typeof demoFrame.requestFullscreen === "function") {
    fullscreenButton.hidden = false;

    function syncFullscreenState() {
      const isFullscreen = document.fullscreenElement === demoFrame;
      fullscreenButton.classList.toggle("is-fullscreen", isFullscreen);
      fullscreenButton.setAttribute("aria-label", isFullscreen ? "Exit fullscreen" : "Enter fullscreen");
      fullscreenButton.title = isFullscreen ? "Exit fullscreen" : "Fullscreen";
    }

    fullscreenButton.addEventListener("click", async () => {
      try {
        if (document.fullscreenElement === demoFrame) {
          await document.exitFullscreen();
        } else {
          await demoFrame.requestFullscreen();
        }
      } catch (error) {
        console.warn("Fullscreen toggle failed:", error);
      }
      focusDemo();
    });

    document.addEventListener("fullscreenchange", syncFullscreenState);
    syncFullscreenState();
  }
}

function initRunner() {
  const loadingScreen = document.getElementById("loading-screen");
  const loadingMessage = document.getElementById("loading-message");
  const wasmURL = demoTitle ? new URL(`${demoName}/main.wasm`, window.location.href) : null;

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
    if (window.parent !== window) {
      const targetOrigin = window.location.origin === "null" ? "*" : window.location.origin;
      window.parent.postMessage({ type: "vuelto:first-frame" }, targetOrigin);
    }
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
}

if (isEmbed) {
  initRunner();
} else {
  initShell();
}
