// Content Script dedicado do My-Memory | Cortex (Manifest V3)
// Responsável por Smart Capture (selection, context, full) e execução segura de ações DOM.
(() => {
  if (globalThis.__MY_MEMORY_CONTENT_SCRIPT_LOADED__) return;
  globalThis.__MY_MEMORY_CONTENT_SCRIPT_LOADED__ = true;

  const EXPAND_PATTERN = /ver mais|see more|show more|mostrar mais|carregar mais|comentário|comments|replies|respostas/i;

  function expandCollapsedSections() {
    let clicked = 0;
    const candidates = Array.from(
      document.querySelectorAll('button, a[role="button"], [aria-expanded="false"]')
    );
    for (const el of candidates) {
      if (clicked >= 15) break;
      const text = (el.textContent || "").trim();
      const ariaExpanded = el.getAttribute("aria-expanded");
      if (ariaExpanded === "false" || EXPAND_PATTERN.test(text)) {
        try {
          el.click();
          clicked += 1;
        } catch {
          // ignora elementos que não aceitam clique programático
        }
      }
    }
    return clicked;
  }

  const BLOCK_TAGS_RE =
    /<(script|iframe|object|embed|style|svg|math|noscript|template|applet)\b[^>]*>[\s\S]*?<\/\1\s*>/gi;
  const STRAY_DANGEROUS_TAG_RE =
    /<\/?(script|iframe|object|embed|style|svg|math|noscript|template|applet|base|frame|frameset|meta|link)\b[^>]*\/?>/gi;
  const COMMENT_RE = /<!--[\s\S]*?-->/g;
  const TAG_RE = /<(\/?)([a-zA-Z0-9:-]+)([^>]*)>/g;
  const ATTR_RE =
    /([^\s=/>]+)(?:\s*=\s*(?:"([^"]*)"|'([^']*)'|`([^`]*)`|([^\s"'=<>`]+)))?/g;

  function decodeBasicEntities(input) {
    return input
      .replace(/&#(\d+);?/g, (_m, dec) => String.fromCharCode(Number(dec) || 0))
      .replace(/&#x([0-9a-f]+);?/gi, (_m, hex) =>
        String.fromCharCode(parseInt(hex, 16) || 0)
      )
      .replace(/&colon;/gi, ":")
      .replace(/&tab;/gi, "\t")
      .replace(/&newline;/gi, "\n");
  }

  function isUnsafeUri(value) {
    const decoded = decodeBasicEntities(value)
      .replace(/[\u0000-\u0020]+/g, "")
      .toLowerCase();
    if (
      decoded.startsWith("javascript:") ||
      decoded.startsWith("vbscript:") ||
      decoded.startsWith("data:text/html")
    ) {
      return true;
    }
    if (decoded.startsWith("data:") && !/^data:image\/(png|jpe?g|gif|webp);/i.test(decoded)) {
      return true;
    }
    return false;
  }

  function sanitizeTagAttributes(rawAttrs) {
    if (!rawAttrs.trim()) return "";
    const kept = [];
    ATTR_RE.lastIndex = 0;
    let match;
    while ((match = ATTR_RE.exec(rawAttrs)) !== null) {
      const name = match[1];
      if (!name || name === "/") continue;
      const lowerName = name.toLowerCase();
      const val = match[2] ?? match[3] ?? match[4] ?? match[5];

      if (
        lowerName.startsWith("on") ||
        lowerName === "srcdoc" ||
        lowerName === "formaction" ||
        lowerName === "xlink:href"
      ) {
        continue;
      }

      if (
        val !== undefined &&
        (lowerName === "href" ||
          lowerName === "src" ||
          lowerName === "action" ||
          lowerName === "poster" ||
          lowerName === "data") &&
        isUnsafeUri(val)
      ) {
        continue;
      }

      if (
        lowerName === "style" &&
        val !== undefined &&
        /javascript:|vbscript:|expression\s*\(|data:text\/html/i.test(
          decodeBasicEntities(val)
        )
      ) {
        continue;
      }

      if (val === undefined) {
        kept.push(name);
      } else {
        kept.push(`${name}="${val.replace(/"/g, "&quot;")}"`);
      }
    }
    return kept.length > 0 ? " " + kept.join(" ") : "";
  }

  function sanitizeCapturedHtml(html, maxLength = 6000) {
    if (typeof html !== "string" || !html) return "";
    let clean = html.replace(COMMENT_RE, "");
    let prev;
    do {
      prev = clean;
      clean = clean.replace(BLOCK_TAGS_RE, "");
    } while (clean !== prev);

    clean = clean.replace(STRAY_DANGEROUS_TAG_RE, "");
    clean = clean.replace(TAG_RE, (_full, slash, tag, attrs) => {
      if (slash) return `</${tag.toLowerCase()}>`;
      const selfClose = /\/\s*$/.test(attrs);
      const strippedAttrs = selfClose ? attrs.replace(/\/\s*$/, "") : attrs;
      const safeAttrs = sanitizeTagAttributes(strippedAttrs);
      return `<${tag.toLowerCase()}${safeAttrs}${selfClose ? " /" : ""}>`;
    });

    if (maxLength > 0 && clean.length > maxLength) {
      clean = clean.slice(0, maxLength).replace(/<[^>]*$/, "");
    }
    return clean.trim();
  }

  function extractSmartCapture(mode = "context", expandComments = false) {
    let expandedCount = 0;
    if (expandComments) {
      expandedCount = expandCollapsedSections();
    }

    const selection = window.getSelection()?.toString().trim() || "";
    const mainEl =
      document.querySelector("main, article, [role='main']") || document.body;
    const rawMainText = (mainEl?.innerText || document.body?.innerText || "").trim();
    const fullPageText = (document.body?.innerText || "").trim();

    const contextText = rawMainText.slice(0, 6000);
    const fullText = fullPageText.slice(0, 12000);
    const html = sanitizeCapturedHtml(mainEl?.innerHTML || "", 6000);

    const links = Array.from(document.querySelectorAll("a[href]"))
      .slice(0, 20)
      .map((a) => ({
        text: (a.textContent || "").trim() || a.getAttribute("href") || "",
        href: a.href,
      }))
      .filter((l) => l.href.startsWith("http"));

    const media = Array.from(document.querySelectorAll("img[src]"))
      .slice(0, 12)
      .map((img) => ({
        alt: img.alt || "Imagem da página",
        src: img.src,
      }));

    const collapsedCount = Array.from(
      document.querySelectorAll('button, [aria-expanded="false"]')
    ).filter((b) => {
      const txt = b.textContent || "";
      return b.getAttribute("aria-expanded") === "false" || EXPAND_PATTERN.test(txt);
    }).length;

    const selectedText =
      mode === "selection"
        ? selection
        : mode === "full"
          ? fullText
          : contextText;

    const words = (selectedText || rawMainText).split(/\s+/).filter(Boolean).length;

    return {
      title: document.title || "Página sem título",
      url: window.location.href,
      domain: window.location.hostname || "local",
      mode,
      selection,
      contextText,
      fullText,
      html,
      links,
      media,
      wordCount: words,
      collapsedCount,
      expandedCount,
    };
  }

  function findTargetElement(params = {}) {
    const { selector, text, label } = params;
    if (selector && typeof selector === "string") {
      try {
        const el = document.querySelector(selector);
        if (el) return el;
      } catch {
        // seletor inválido; tenta fallback por texto
      }
    }

    const needle = (text || label || "").trim().toLowerCase();
    if (!needle) return null;

    const interactive = Array.from(
      document.querySelectorAll(
        'button, a, input, textarea, select, [role="button"], [contenteditable="true"]'
      )
    );
    for (const el of interactive) {
      const content = (
        el.textContent ||
        el.getAttribute("aria-label") ||
        el.getAttribute("placeholder") ||
        ""
      )
        .trim()
        .toLowerCase();
      if (content === needle || content.includes(needle)) {
        return el;
      }
    }
    return null;
  }

  function dispatchTrustedClick(el) {
    el.scrollIntoView({ behavior: "instant", block: "center" });
    if (typeof el.focus === "function") el.focus();
    const opts = { bubbles: true, cancelable: true, view: window };
    el.dispatchEvent(new MouseEvent("mousedown", opts));
    el.dispatchEvent(new MouseEvent("mouseup", opts));
    el.click();
  }

  function setNativeValue(el, value) {
    if (el.isContentEditable) {
      el.textContent = value;
      el.dispatchEvent(new Event("input", { bubbles: true }));
      return;
    }
    const proto =
      el instanceof HTMLTextAreaElement
        ? HTMLTextAreaElement.prototype
        : HTMLInputElement.prototype;
    const setter = Object.getOwnPropertyDescriptor(proto, "value")?.set;
    if (setter) {
      setter.call(el, value);
    } else {
      el.value = value;
    }
    el.dispatchEvent(new Event("input", { bubbles: true }));
    el.dispatchEvent(new Event("change", { bubbles: true }));
  }

  function inspectDomState() {
    const interactive = Array.from(
      document.querySelectorAll('a[href], button, input, textarea, select, [role="button"]')
    )
      .slice(0, 25)
      .map((el) => ({
        tag: el.tagName.toLowerCase(),
        id: el.id || undefined,
        text: (el.textContent || el.getAttribute("aria-label") || "").trim().slice(0, 60),
        type: el.getAttribute("type") || undefined,
      }));

    return {
      url: window.location.href,
      title: document.title,
      readyState: document.readyState,
      scrollX: window.scrollX,
      scrollY: window.scrollY,
      scrollHeight: document.documentElement.scrollHeight,
      viewport: { width: window.innerWidth, height: window.innerHeight },
      selection: window.getSelection()?.toString().trim() || "",
      activeTag: document.activeElement?.tagName?.toLowerCase() || null,
      interactiveCount: interactive.length,
      interactiveSample: interactive,
    };
  }

  function executeDomAction(actionName, params = {}) {
    switch (actionName) {
      case "browser_click": {
        const el = findTargetElement(params);
        if (!el) {
          return { ok: false, action: actionName, error: "Elemento alvo não encontrado" };
        }
        dispatchTrustedClick(el);
        return {
          ok: true,
          action: actionName,
          targetTag: el.tagName.toLowerCase(),
          targetText: (el.textContent || "").trim().slice(0, 80),
          state: inspectDomState(),
        };
      }

      case "browser_fill": {
        const el = findTargetElement(params);
        if (!el) {
          return { ok: false, action: actionName, error: "Campo de entrada não encontrado" };
        }
        el.scrollIntoView({ behavior: "instant", block: "center" });
        if (typeof el.focus === "function") el.focus();
        const value = String(params.value ?? "");
        setNativeValue(el, value);
        return {
          ok: true,
          action: actionName,
          targetTag: el.tagName.toLowerCase(),
          valueLength: value.length,
          state: inspectDomState(),
        };
      }

      case "browser_scroll": {
        if (params.selector) {
          const el = findTargetElement({ selector: params.selector });
          if (el) {
            el.scrollIntoView({ behavior: "smooth", block: "center" });
            return { ok: true, action: actionName, state: inspectDomState() };
          }
        }
        const dir = params.direction || "down";
        const amount = Number(params.deltaY ?? 480);
        if (dir === "top") window.scrollTo({ top: 0, behavior: "smooth" });
        else if (dir === "bottom")
          window.scrollTo({ top: document.documentElement.scrollHeight, behavior: "smooth" });
        else if (dir === "up") window.scrollBy({ top: -Math.abs(amount), behavior: "smooth" });
        else window.scrollBy({ top: Math.abs(amount), behavior: "smooth" });

        return { ok: true, action: actionName, state: inspectDomState() };
      }

      case "browser_inspect_state":
        return { ok: true, action: actionName, state: inspectDomState() };

      default:
        return { ok: false, action: actionName, error: `Ação desconhecida: ${actionName}` };
    }
  }

  chrome.runtime?.onMessage?.addListener((message, _sender, sendResponse) => {
    if (!message || typeof message !== "object") return false;

    if (message.type === "SMART_CAPTURE") {
      try {
        const data = extractSmartCapture(
          message.mode || "context",
          Boolean(message.expandComments)
        );
        sendResponse({ ok: true, data });
      } catch (err) {
        sendResponse({
          ok: false,
          error: err instanceof Error ? err.message : String(err),
        });
      }
      return false;
    }

    if (message.type === "DOM_ACTION") {
      sendResponse(executeDomAction(message.action, message.params));
      return false;
    }

    if (
      message.type === "browser_click" ||
      message.type === "browser_fill" ||
      message.type === "browser_scroll" ||
      message.type === "browser_inspect_state"
    ) {
      sendResponse(executeDomAction(message.type, message.params));
      return false;
    }

    return false;
  });
})();
