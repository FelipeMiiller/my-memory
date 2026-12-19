// Service worker da Extensão Chrome My-Memory | Cortex
// Configura o Chrome Side Panel e gerencia captura visual e roteamento DOM para a aba ativa.

chrome.sidePanel
  ?.setPanelBehavior({ openPanelOnActionClick: true })
  ?.catch((error) => console.error("Erro ao configurar Side Panel:", error));

const DOM_MESSAGE_TYPES = new Set([
  "SMART_CAPTURE",
  "DOM_ACTION",
  "browser_click",
  "browser_fill",
  "browser_scroll",
  "browser_inspect_state",
]);

chrome.runtime?.onMessage?.addListener((message, _sender, sendResponse) => {
  if (!message || typeof message !== "object") return false;

  // Captura visual da aba ativa (multimodal)
  if (message.type === "CAPTURE_VISIBLE_TAB") {
    if (!chrome.tabs?.captureVisibleTab) {
      sendResponse({ ok: false, error: "chrome.tabs.captureVisibleTab indisponível" });
      return false;
    }
    const format = message.format === "jpeg" ? "jpeg" : "png";
    chrome.tabs.captureVisibleTab(null, { format }, (dataUrl) => {
      if (chrome.runtime.lastError) {
        sendResponse({ ok: false, error: chrome.runtime.lastError.message });
        return;
      }
      sendResponse({ ok: true, dataUrl });
    });
    return true;
  }

  // Roteamento de comandos Smart Capture e ações DOM para o content-script da aba ativa
  if (DOM_MESSAGE_TYPES.has(message.type)) {
    chrome.tabs.query({ active: true, currentWindow: true }, (tabs) => {
      const activeTab = tabs?.[0];
      if (!activeTab?.id) {
        sendResponse({ ok: false, error: "Nenhuma aba ativa encontrada" });
        return;
      }

      chrome.tabs.sendMessage(activeTab.id, message, (reply) => {
        if (chrome.runtime.lastError) {
          const initialError =
            chrome.runtime.lastError.message || "Falha ao comunicar com content-script";
          if (!chrome.scripting?.executeScript) {
            sendResponse({ ok: false, error: initialError });
            return;
          }

          Promise.resolve(
            chrome.scripting.executeScript({
              target: { tabId: activeTab.id },
              files: ["content-script.js"],
            })
          )
            .then(() => {
              chrome.tabs.sendMessage(activeTab.id, message, (retryReply) => {
                if (chrome.runtime.lastError) {
                  sendResponse({
                    ok: false,
                    error:
                      chrome.runtime.lastError.message ||
                      "Falha ao comunicar com content-script após injeção",
                  });
                  return;
                }
                sendResponse(retryReply ?? { ok: true });
              });
            })
            .catch((err) => {
              sendResponse({
                ok: false,
                error: err instanceof Error ? err.message : initialError,
              });
            });
          return;
        }
        sendResponse(reply ?? { ok: true });
      });
    });
    return true;
  }

  return false;
});
