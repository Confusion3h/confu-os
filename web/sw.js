"use strict";

const VERSION = "confu-remote-shell-v2";
const ASSETS = ["/", "/app.css", "/app.js", "/icon.svg", "/icon-192.png", "/icon-512.png", "/manifest.webmanifest"];
const STATIC = new Set(ASSETS);

self.addEventListener("install", (event) => {
  event.waitUntil(caches.open(VERSION).then((cache) => cache.addAll(ASSETS)));
});

self.addEventListener("activate", (event) => {
  event.waitUntil(caches.keys().then((keys) => Promise.all(keys
    .filter((name) => name.startsWith("confu-remote-shell-") && name !== VERSION)
    .map((name) => caches.delete(name)))).then(() => self.clients.claim()));
});

self.addEventListener("fetch", (event) => {
  const req = event.request;
  if (req.method !== "GET" || req.headers.has("Authorization")) return;
  const url = new URL(req.url);
  if (url.origin !== self.location.origin || url.search || !STATIC.has(url.pathname)) return;
  event.respondWith(fetch(req).catch(() => caches.open(VERSION).then((cache) => cache.match(url.pathname))));
});
