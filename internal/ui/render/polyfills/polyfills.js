if (typeof globalThis.MessageChannel === "undefined") {
  globalThis.MessageChannel = class MessageChannel {
    constructor() {
      const ch = this;
      this.port1 = {
        onmessage: null,
        postMessage(data) {
          Promise.resolve().then(() => {
            if (ch.port2.onmessage) ch.port2.onmessage({ data });
          });
        },
      };
      this.port2 = {
        onmessage: null,
        postMessage(data) {
          Promise.resolve().then(() => {
            if (ch.port1.onmessage) ch.port1.onmessage({ data });
          });
        },
      };
    }
  };
}

if (typeof globalThis.TextEncoder === "undefined") {
  globalThis.TextEncoder = class TextEncoder {
    constructor() {
      this.encoding = "utf-8";
    }
    encode(input = "") {
      const str = String(input);
      const out = [];
      for (let i = 0; i < str.length; i++) {
        let code = str.charCodeAt(i);
        if (code >= 0xd800 && code <= 0xdbff && i + 1 < str.length) {
          const next = str.charCodeAt(i + 1);
          if (next >= 0xdc00 && next <= 0xdfff) {
            code = 0x10000 + ((code - 0xd800) << 10) + (next - 0xdc00);
            i++;
          }
        }
        if (code <= 0x7f) {
          out.push(code);
        } else if (code <= 0x7ff) {
          out.push(0xc0 | (code >> 6), 0x80 | (code & 0x3f));
        } else if (code <= 0xffff) {
          out.push(
            0xe0 | (code >> 12),
            0x80 | ((code >> 6) & 0x3f),
            0x80 | (code & 0x3f),
          );
        } else {
          out.push(
            0xf0 | (code >> 18),
            0x80 | ((code >> 12) & 0x3f),
            0x80 | ((code >> 6) & 0x3f),
            0x80 | (code & 0x3f),
          );
        }
      }
      return new Uint8Array(out);
    }
  };
}

if (typeof globalThis.TextDecoder === "undefined") {
  globalThis.TextDecoder = class TextDecoder {
    constructor(label = "utf-8") {
      this.encoding = String(label).toLowerCase();
    }
    decode(input = new Uint8Array()) {
      const bytes = input instanceof Uint8Array ? input : new Uint8Array(input);
      let out = "";
      let i = 0;
      while (i < bytes.length) {
        const b0 = bytes[i++];
        if (b0 <= 0x7f) {
          out += String.fromCharCode(b0);
        } else if ((b0 & 0xe0) === 0xc0 && i < bytes.length) {
          const b1 = bytes[i++] & 0x3f;
          out += String.fromCharCode(((b0 & 0x1f) << 6) | b1);
        } else if ((b0 & 0xf0) === 0xe0 && i + 1 < bytes.length) {
          const b1 = bytes[i++] & 0x3f;
          const b2 = bytes[i++] & 0x3f;
          out += String.fromCharCode(((b0 & 0x0f) << 12) | (b1 << 6) | b2);
        } else if ((b0 & 0xf8) === 0xf0 && i + 2 < bytes.length) {
          const b1 = bytes[i++] & 0x3f;
          const b2 = bytes[i++] & 0x3f;
          const b3 = bytes[i++] & 0x3f;
          let cp =
            ((b0 & 0x07) << 18) | (b1 << 12) | (b2 << 6) | b3;
          cp -= 0x10000;
          out += String.fromCharCode(
            0xd800 + ((cp >> 10) & 0x3ff),
            0xdc00 + (cp & 0x3ff),
          );
        } else {
          out += "\ufffd";
        }
      }
      return out;
    }
  };
}

if (typeof globalThis.FormData === "undefined") {
  globalThis.FormData = class FormData {
    constructor() {
      this._entries = [];
    }
    append(key, value, filename) {
      this._entries.push([String(key), value, filename]);
    }
    set(key, value, filename) {
      const k = String(key);
      this._entries = this._entries.filter(([existingKey]) => existingKey !== k);
      this._entries.push([k, value, filename]);
    }
    get(key) {
      const k = String(key);
      const found = this._entries.find(([existingKey]) => existingKey === k);
      return found ? found[1] : null;
    }
    getAll(key) {
      const k = String(key);
      return this._entries
        .filter(([existingKey]) => existingKey === k)
        .map(([, value]) => value);
    }
    has(key) {
      const k = String(key);
      return this._entries.some(([existingKey]) => existingKey === k);
    }
    delete(key) {
      const k = String(key);
      this._entries = this._entries.filter(([existingKey]) => existingKey !== k);
    }
    entries() {
      return this._entries.map(([k, v]) => [k, v])[Symbol.iterator]();
    }
    keys() {
      return this._entries.map(([k]) => k)[Symbol.iterator]();
    }
    values() {
      return this._entries.map(([, v]) => v)[Symbol.iterator]();
    }
    forEach(cb, thisArg) {
      for (const [k, v] of this._entries) {
        cb.call(thisArg, v, k, this);
      }
    }
    [Symbol.iterator]() {
      return this.entries();
    }
  };
}

if (typeof globalThis.URLSearchParams === "undefined") {
  globalThis.URLSearchParams = class URLSearchParams {
    constructor(init = "") {
      this._entries = [];
      if (init instanceof URLSearchParams) {
        init.forEach((v, k) => this._entries.push([k, v]));
      } else if (typeof init === "string") {
        const q = init.startsWith("?") ? init.slice(1) : init;
        if (q) {
          for (const part of q.split("&")) {
            if (!part) continue;
            const eq = part.indexOf("=");
            const k = decodeURIComponent((eq >= 0 ? part.slice(0, eq) : part).replace(/\+/g, " "));
            const v = decodeURIComponent((eq >= 0 ? part.slice(eq + 1) : "").replace(/\+/g, " "));
            this._entries.push([k, v]);
          }
        }
      } else if (Array.isArray(init)) {
        for (const [k, v] of init) this._entries.push([String(k), String(v)]);
      } else if (init && typeof init === "object") {
        for (const [k, v] of Object.entries(init)) this._entries.push([k, String(v)]);
      }
    }
    append(k, v) { this._entries.push([String(k), String(v)]); }
    set(k, v) {
      const key = String(k);
      this._entries = this._entries.filter(([ek]) => ek !== key);
      this._entries.push([key, String(v)]);
    }
    get(k) {
      const found = this._entries.find(([ek]) => ek === String(k));
      return found ? found[1] : null;
    }
    getAll(k) {
      return this._entries.filter(([ek]) => ek === String(k)).map(([, v]) => v);
    }
    has(k) { return this._entries.some(([ek]) => ek === String(k)); }
    delete(k) { this._entries = this._entries.filter(([ek]) => ek !== String(k)); }
    forEach(cb, thisArg) {
      for (const [k, v] of this._entries) cb.call(thisArg, v, k, this);
    }
    entries() { return this._entries.map(([k, v]) => [k, v])[Symbol.iterator](); }
    keys() { return this._entries.map(([k]) => k)[Symbol.iterator](); }
    values() { return this._entries.map(([, v]) => v)[Symbol.iterator](); }
    [Symbol.iterator]() { return this.entries(); }
    toString() {
      return this._entries
        .map(([k, v]) => `${encodeURIComponent(k)}=${encodeURIComponent(v)}`)
        .join("&");
    }
  };
}

if (typeof globalThis.URL === "undefined") {
  globalThis.URL = class URL {
    constructor(input, base) {
      let href = String(input);
      if (base && !/^[a-zA-Z][a-zA-Z\d+\-.]*:\/\//.test(href)) {
        const baseClean = String(base).replace(/\/+$/, "");
        href = href.startsWith("/") ? baseClean + href : baseClean + "/" + href;
      }
      const match = href.match(/^([a-zA-Z][a-zA-Z\d+\-.]*:)\/\/([^/?#]+)([^?#]*)(\?[^#]*)?(#.*)?$/);
      if (!match) {
        throw new TypeError(`Invalid URL: ${href}`);
      }
      this.protocol = match[1];
      this.host = match[2];
      const colon = this.host.lastIndexOf(":");
      this.hostname = colon >= 0 ? this.host.slice(0, colon) : this.host;
      this.port = colon >= 0 ? this.host.slice(colon + 1) : "";
      this.pathname = match[3] || "/";
      this.search = match[4] || "";
      this.hash = match[5] || "";
      this.origin = `${this.protocol}//${this.host}`;
      this.searchParams = new URLSearchParams(this.search);
      this.href = `${this.origin}${this.pathname}${this.search}${this.hash}`;
    }
    toString() {
      const q = this.searchParams.toString();
      const search = q ? `?${q}` : this.search;
      return `${this.origin}${this.pathname}${search}${this.hash}`;
    }
    toJSON() {
      return this.toString();
    }
  };
}