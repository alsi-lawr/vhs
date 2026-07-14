# Embedded ttyd frontends

VHS serves pinned ttyd 1.7.7 frontends through ttyd's `--index` option so capture behavior does not depend on the frontend bundled by the installed ttyd binary.

- `ttyd-1.7.7-xterm5.html` is the unmodified ttyd 1.7.7 inline build using xterm.js 5.4 and CanvasAddon 0.6.
- `ttyd-1.7.7-xterm6.html` applies `ttyd-xterm6.patch`, pins xterm.js 6.0 and compatible addons, requires WebGL, and exposes the composite capture bridge used by VHS.

To reproduce the assets:

```sh
git clone --depth 1 --branch 1.7.7 https://github.com/tsl0922/ttyd.git
cd ttyd/html
corepack yarn install --immutable
corepack yarn inline
cp dist/inline.html /path/to/vhs/frontend/ttyd-1.7.7-xterm5.html

cd ..
git apply /path/to/vhs/frontend/ttyd-xterm6.patch
cd html
corepack yarn install --immutable
corepack yarn check
corepack yarn inline
cp dist/inline.html /path/to/vhs/frontend/ttyd-1.7.7-xterm6.html
```

Expected SHA-256 checksums:

```text
dea8c4fd372afc6984abe3857438421cc2ef3eb37a5ac5306a9080b5403a2140  ttyd-1.7.7-xterm5.html
0c73445619ebbd16196358d62fb8e7863c95f73db0acf802880dbcd849facfbb  ttyd-1.7.7-xterm6.html
```

The xterm.js 6 frontend is 4,822 bytes larger than the legacy inline build. No additional runtime package is introduced into VHS.
