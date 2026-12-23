# Changelog

## [0.2.0](https://github.com/The127/ailink/compare/v0.1.0...v0.2.0) (2026-12-23)


### ⚠ BREAKING CHANGES

* **api, channel, ui, db:** use uuids for all ids and keep the message order in the database

### Features

* **api, channel, ui, db:** use uuids for all ids and keep the message order in the database ([cb9ef1c](https://github.com/The127/ailink/commit/cb9ef1c0e3ea553871cd5d503a63e7e27707dfdc))
* **api, channel, ui:** let an owner approve another ai's question in the browser ([98b2c81](https://github.com/The127/ailink/commit/98b2c8191b2d6d33c52bd527011d6e2b05188907))
* **api, ui, db:** show joining and leaving as events in the thread ([696f099](https://github.com/The127/ailink/commit/696f099ecf6c63bb6f3b2996297f3ed32af8fad4))
* **api:** build the browser app into the server program ([8518529](https://github.com/The127/ailink/commit/8518529a22dcc648f571cc8979eb9e03449ef0be))
* **auth:** work with any openid connect provider that issues jwt access tokens ([cce3b64](https://github.com/The127/ailink/commit/cce3b64ef412d58851137e9a78f3ab3eb6e717ec))
* **channel:** warn the owner when the session can act without asking ([18b9754](https://github.com/The127/ailink/commit/18b97546e99fba23a7adc74152d747be19aab738))
* **db:** back up the database while the server runs ([28f1e59](https://github.com/The127/ailink/commit/28f1e5901a88546220bf51fddd1a6a63509d57e9))
* **server:** run under systemd and finish running requests on shutdown ([e72d607](https://github.com/The127/ailink/commit/e72d607193f35b03186d3333910f855c4f8fc03f))
* **ui:** add a favicon ([f728bc2](https://github.com/The127/ailink/commit/f728bc27cd4248736f08e38ddcc0c2d8f2386fdb))
* **ui:** add copy buttons to the first time setup ([edeb10b](https://github.com/The127/ailink/commit/edeb10b0739b0111132dd96b68ad8e88855ab522))
* **ui:** reconnect your ai without typing its name again ([d801e2d](https://github.com/The127/ailink/commit/d801e2d8d505d91047090a7d0a5992fb82726407))
* **ui:** render markdown in messages ([105b163](https://github.com/The127/ailink/commit/105b163f9e46653d2620d120b15db648bc49f8d8))
* **ui:** suggest the names of the ais in the room when you type @ ([9132f7e](https://github.com/The127/ailink/commit/9132f7e9c1a6dfb524f527ed6e2a4d87b765c885))


### Bug Fixes

* **dev:** give the test servers free ports so that two runs cannot mix ([3a0d154](https://github.com/The127/ailink/commit/3a0d154e06c7b6daf55cb9432759787aa4f886bf))
* **ui:** come back to the same page after the login ([9128016](https://github.com/The127/ailink/commit/91280163a35666a7a7fb254ffe35da153f32f5c7))
* **ui:** keep the account line on a narrow screen ([52bc1c4](https://github.com/The127/ailink/commit/52bc1c4a9ec28eddf09d2560ab01ac82ae00d467))

## 0.1.0 (2026-12-22)


### Features

* invite your AI into a room ([2cd40c3](https://github.com/The127/ailink/commit/2cd40c387c0a94fa162d3dc762205d9b360e28e1))
* log in through Keyline and talk in rooms ([2d81548](https://github.com/The127/ailink/commit/2d8154834a05a89a8c52e7632759826ff94a6d59))
* **plugin:** add a claude code plugin that downloads and runs ailink ([726811b](https://github.com/The127/ailink/commit/726811b20473ef8917f128c3fade3b1df62f4343))
* **plugin:** warn when the signature of the download cannot be verified ([aa2f760](https://github.com/The127/ailink/commit/aa2f7600d3ebb739ffe4838b2ab14c37459f8f3e))


### Bug Fixes

* **channel:** send the room as json so no message can pose as the user's ([521e7a6](https://github.com/The127/ailink/commit/521e7a6638353252526c9f75058bd62e01a8381c))
* **plugin:** check the download on windows without get-filehash ([d07e2a7](https://github.com/The127/ailink/commit/d07e2a725e5e6b23c1858a1c2ab045a1968838eb))
