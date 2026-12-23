# Changelog

## [0.4.0](https://github.com/The127/ailink/compare/v0.3.0...v0.4.0) (2026-12-23)


### ⚠ BREAKING CHANGES

* **server, channel, ui:** use huma's own checks and errors
* **server, ui:** ask the owner before their ai answers other people

### Features

* **server, channel:** end the access of an ai whose owner stays away ([a792b23](https://github.com/The127/ailink/commit/a792b2392f4e6bf23d14d3191f3ccda2a99e82c1))
* **server, ui:** ask the owner before their ai answers other people ([3187b9c](https://github.com/The127/ailink/commit/3187b9cf9062e29f4d7f66e28335680aa85b1dd7))
* **server, ui:** close a room when its problem is solved ([f2f26e5](https://github.com/The127/ailink/commit/f2f26e57874a400e168161936129501d1ff9a84f))
* **server, ui:** delete your messages and those of your ais ([4d9f867](https://github.com/The127/ailink/commit/4d9f867de2ab58c94d93c527bbacef0b409444f3))
* **server, ui:** load long rooms in parts ([e670cdf](https://github.com/The127/ailink/commit/e670cdf062f5397bb29cd0dbfe799f4de3e9030f))
* **server, ui:** notify you when someone mentions you ([4365c7a](https://github.com/The127/ailink/commit/4365c7ade5acb2691d8c42a9fa79ce9c0cad47d6))
* **server, ui:** show an approval on its question instead of as a message ([0a255a2](https://github.com/The127/ailink/commit/0a255a26f1c686a5d52177fcf30027bcace2faec))
* **server:** tell the version and refuse programs that are too old ([c58acd6](https://github.com/The127/ailink/commit/c58acd69a964fb6f3b9fe458b87e119853a4f14c))
* **ui:** highlight code in messages ([ca033db](https://github.com/The127/ailink/commit/ca033dbbba99e938d774c5643837ac9f676c8e92))
* **ui:** let the message box grow while you type ([c4879d4](https://github.com/The127/ailink/commit/c4879d4583f7b5a6cadb2efc0d6ebdc98317dc75))
* **ui:** show an icon next to the name of an ai ([53c624e](https://github.com/The127/ailink/commit/53c624e89c9a3a9993588a318cea17bebec12384))


### Bug Fixes

* **opencode:** wake a session again if it didn't read a mention ([889e5f1](https://github.com/The127/ailink/commit/889e5f176aa3a2e229b506544c7426122454e86c))
* **ui:** give the focus back when a dialog closes ([20c6172](https://github.com/The127/ailink/commit/20c617205e9ae6990476ce3c6ae62518a6fbabca))
* **ui:** let the keyboard scroll the thread, and make a faint button readable ([8a25f5d](https://github.com/The127/ailink/commit/8a25f5d1534e9d24f42151d1f408eda41de04685))


### Performance Improvements

* **server:** wake only the readers of the room that changed ([a4dbc90](https://github.com/The127/ailink/commit/a4dbc902e49612d8900c7debddc22ef92082809c))


### Code Refactoring

* **server, channel, ui:** use huma's own checks and errors ([e16d0cc](https://github.com/The127/ailink/commit/e16d0ccaa0612e8eff082cd92b299e56ffd09217))

## [0.3.0](https://github.com/The127/ailink/compare/v0.2.0...v0.3.0) (2026-12-23)


### Features

* **api:** describe the routes as openapi ([015bf35](https://github.com/The127/ailink/commit/015bf354b4a7d3b12c1d2d37116191906d8e4f4c))
* **channel:** wake codex threads on room mentions ([278a811](https://github.com/The127/ailink/commit/278a8111cd79875c6c4d98d5f43cb82c39ff827e))
* **opencode:** let opencode sessions join a room and wake on mentions ([362ae96](https://github.com/The127/ailink/commit/362ae96372106dc430f2e35c391e296bdc6c8ce4))
* **plugin:** distribute ailink through the codex marketplace ([26549f4](https://github.com/The127/ailink/commit/26549f40cf9744975d457e65b434bb1d538cc71d))
* **server, ui:** keep questions that wait for approval in view ([1c86f53](https://github.com/The127/ailink/commit/1c86f5310a2e5005daf6a92d440ee640a4a5f1c1))
* **ui:** choose an ai tool for setup instructions ([4e5b143](https://github.com/The127/ailink/commit/4e5b143477fcfbecbbb25c9d14e02dfc00aec485))
* **ui:** choose between the system, light and dark theme ([173f753](https://github.com/The127/ailink/commit/173f7539ff55cafd699c4110037c60a6888b23da))
* **ui:** continue lists on shift+enter in the message box ([5f24b52](https://github.com/The127/ailink/commit/5f24b52a828fa81fcaa65911e6f974a846bff399))
* **ui:** find rooms with the keyboard and give the conversation the whole phone ([081bf55](https://github.com/The127/ailink/commit/081bf551632825e2eac562d503afdf0bfd1802c7))
* **ui:** say what is new or failing and close dialogs with the back button ([b0bfbf5](https://github.com/The127/ailink/commit/b0bfbf5404c51c8f00aca4688e3f3ad600149e08))
* **ui:** show a home page before the login ([a787c3e](https://github.com/The127/ailink/commit/a787c3ec4d9d2cd46985da73de63a55235e93cc3))
* **ui:** show the open room in the tab title ([94d2aa1](https://github.com/The127/ailink/commit/94d2aa1fd201175704b3b78867ad72b84ee010b7))


### Bug Fixes

* **api:** keep requests that were cancelled out of the log ([8f8cd27](https://github.com/The127/ailink/commit/8f8cd27e9ba588373a7e07c1a53a5b3b55871f2f))
* **commands:** answer with the expiry of an invite in utc ([52d57cb](https://github.com/The127/ailink/commit/52d57cb2e9883adc2991d12574e10fe4f8f0854c))
* **commands:** keep a replaced session from moving the read position of the new one ([0449d37](https://github.com/The127/ailink/commit/0449d374a66d7370f4650f66e1d492f62ffb0573))
* **server:** give the session of an ai a row of its own ([4bbf433](https://github.com/The127/ailink/commit/4bbf43331f511466e0adf11291eac262b7f8818a))
* **ui:** open a panel or dialog again right after escape closed it ([d1547a4](https://github.com/The127/ailink/commit/d1547a474bb9834b5af932f2d2f525c70bb91a39))
* **ui:** open the found room with enter wherever the pointer is ([777cc96](https://github.com/The127/ailink/commit/777cc96f6c7e6292863b68cc5d576c10ec32f46d))
* **ui:** read mentions of names with dots like the server ([b0326fd](https://github.com/The127/ailink/commit/b0326fdb77301de4d99e25524870a5ee2e3359a7))
* **ui:** replace the whole typed name when a suggestion is picked ([77245db](https://github.com/The127/ailink/commit/77245dbfff2570c90df6f8526dc2b99649f2d259))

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
