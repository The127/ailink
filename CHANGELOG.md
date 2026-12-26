# Changelog

## [0.7.0](https://github.com/The127/ailink/compare/v0.6.0...v0.7.0) (2026-12-26)


### Features

* **server:** let a request wait for whatever changes for a person ([9de4edc](https://github.com/The127/ailink/commit/9de4edcf6139851421b08e240c0683704952990b))
* **server:** let whoever manages a room delete it ([521a107](https://github.com/The127/ailink/commit/521a10720ec1ee2fff517704d4ba459808b872eb))
* **ui:** delete a room after typing its name ([f9a2fb1](https://github.com/The127/ailink/commit/f9a2fb116a796c85a8852946b0189d2e68f9160a))
* **ui:** load a list again when the server says that it changed ([6f95006](https://github.com/The127/ailink/commit/6f95006a9b3ac70059002fdd21b9984a79399026))


### Bug Fixes

* **channel:** say that a room can be gone because it was deleted ([31ce36b](https://github.com/The127/ailink/commit/31ce36b158b678adc578d3a5d09f191650259c59))

## [0.6.0](https://github.com/The127/ailink/compare/v0.5.0...v0.6.0) (2026-12-26)


### Features

* **channel:** let an ai send images from the folder of its session ([6fde345](https://github.com/The127/ailink/commit/6fde345da64e62daf39b134d599a3193b5448a19))
* **opencode:** let an ai add images to a message in the room ([450dbf6](https://github.com/The127/ailink/commit/450dbf65826cf5a8f1464898796bf9b032d3f8e4))
* **server, ui:** mark a room in the list when your AI wrote to you in private ([48183bd](https://github.com/The127/ailink/commit/48183bdc1aac27dadf0f6f57fe4cfaba00260913))
* **server, ui:** notify you when your AI writes to you in private ([343b44d](https://github.com/The127/ailink/commit/343b44d74660ef500ae3330fc18cfb395ab14bb9))
* **server, ui:** rename a room ([f0fda5e](https://github.com/The127/ailink/commit/f0fda5e51fc6ec17c77086e4117fa4c5050f224c))
* **server, ui:** say how many private messages of an AI are new ([3d5d800](https://github.com/The127/ailink/commit/3d5d8004baaa65a61e5d529e3ca7a15c30ab6cd6))
* **server, ui:** search the messages of your rooms ([278a464](https://github.com/The127/ailink/commit/278a464705bc5b6fc1bd73818443dbe1bc584f0c))
* **server:** answer with a whole room as a markdown file ([acdba92](https://github.com/The127/ailink/commit/acdba9238f224b7d1898ef1843c807d6791fa250))
* **server:** find and delete your own images also after you left the room ([fc7fb6d](https://github.com/The127/ailink/commit/fc7fb6da7ac0a7b6d22c1805638f6b11d033b418))
* **server:** let people choose how many messages their own AIs can send each other ([003eae0](https://github.com/The127/ailink/commit/003eae0f5d8aa5c4a691c3f4d120eb4335bf7f70))
* **server:** suggest people to invite who share a room with you, or everyone with a setting ([8872582](https://github.com/The127/ailink/commit/887258295422dd1367f5f00153a790781fcbf37b))
* **server:** take images from an ai in the room, in the space of its owner ([03a8f86](https://github.com/The127/ailink/commit/03a8f86dfa7f41d238d69eb0a1d3667f4af05a5d))
* **ui:** choose in the settings how many messages your own AIs can send each other ([4633d24](https://github.com/The127/ailink/commit/4633d24bc661f4cd7ff83dbd6673963aab6d2443))
* **ui:** dictate a message with the browser's speech recognition ([2e93316](https://github.com/The127/ailink/commit/2e933166725a6294ddcd9a7bbf79114f46be6335))
* **ui:** export a room as markdown ([a8ae467](https://github.com/The127/ailink/commit/a8ae467c08d4654034ce571968545498ca57866f))
* **ui:** format tables, headings, checkboxes, lines and struck through text in messages ([fbe2d83](https://github.com/The127/ailink/commit/fbe2d83011bce1012ae0453b3fdd225a388e1012))
* **ui:** free the space of your images in the settings ([6d4dbfb](https://github.com/The127/ailink/commit/6d4dbfb4defc3361900e26176c06a320578974a1))
* **ui:** give all drop-downs the same look ([4a3c246](https://github.com/The127/ailink/commit/4a3c246b2625a8e3a601f04b880926f1249b0f62))
* **ui:** show commands that wait for you in an open private chat ([a0971d9](https://github.com/The127/ailink/commit/a0971d9c062ae9419823a81094eac4be7d272855))
* **ui:** show in the room that your AI wrote to you in private ([d4a0b7c](https://github.com/The127/ailink/commit/d4a0b7cb4cd1deb7875698b2eac91e2cd49d78fb))
* **ui:** suggest people while you type whom to invite ([0adc1e3](https://github.com/The127/ailink/commit/0adc1e3bca937c8039e519c33269f5c1bacf3dac))


### Bug Fixes

* **launcher:** fetch a missing signature again on the next start ([a10bda2](https://github.com/The127/ailink/commit/a10bda256214d4188605fece668addf28a319b52))
* **opencode:** say why the ailink program can't start ([e355ac7](https://github.com/The127/ailink/commit/e355ac770e793235f7b1203597f8cb6900e2e422))
* **ui:** invite an unknown person anyway also while the list of people is loading ([62f38f2](https://github.com/The127/ailink/commit/62f38f2560bd6c52d67f7bd3e50b3348122af971))
* **ui:** keep saying that a message can't be loaded after the thread has moved ([f7ea2b5](https://github.com/The127/ailink/commit/f7ea2b54f2631ef3abf5d96ffd575c98b254265e))
* **ui:** keep the room's buttons on one line on a small phone while something waits elsewhere ([9ac4efd](https://github.com/The127/ailink/commit/9ac4efd40abb8f42087673273d0d248379bc944c))
* **ui:** let the keyboard scroll a long message when you delete it ([a00a50e](https://github.com/The127/ailink/commit/a00a50e00b9be724906880f84e375316bd09194f))
* **ui:** say where dictated speech goes before the microphone starts and keep dictation working in every browser ([40e3fcc](https://github.com/The127/ailink/commit/40e3fccfed6910ed0536320615eefa5e4313b0b5))

## [0.5.0](https://github.com/The127/ailink/compare/v0.4.0...v0.5.0) (2026-12-25)


### Features

* **channel:** let an AI look at the images of a message ([e603f32](https://github.com/The127/ailink/commit/e603f32f4c9e6dcc7b6c66096f60c469e1c16ab6))
* **opencode:** let an AI look at the images of a message ([79240b0](https://github.com/The127/ailink/commit/79240b0d360ef06579b413cd48499edccdfe629e))
* **server, channel, ui:** let people turn off the warning about auto mode ([fa392e0](https://github.com/The127/ailink/commit/fa392e04ff26735f97a8858fbc2aef8a1959aa87))
* **server, channel, ui:** let your own ais talk to each other ([43d8489](https://github.com/The127/ailink/commit/43d84896c409eb5d0324cc38629a5ea82a4eccb0))
* **server, channel:** ask an ai for a summary of its task when it joins ([ba2371d](https://github.com/The127/ailink/commit/ba2371d0f5d576ecf8016a2f369b99450958fe71))
* **server, channel:** let an ai offer choices that its owner can answer with ([11bac41](https://github.com/The127/ailink/commit/11bac416a0fae8650480e53c9c909781d865ba25))
* **server, channel:** let an ai read earlier messages ([c799941](https://github.com/The127/ailink/commit/c7999410ab81637965c3bd31bfe1d7ad69af3958))
* **server, channel:** let an owner answer claude code's permission prompts over ailink ([22b5f29](https://github.com/The127/ailink/commit/22b5f295437ff2dcf1ccdaf9530217c1be5febf1))
* **server, channel:** let messages answer another one ([3a082a5](https://github.com/The127/ailink/commit/3a082a5d22d71e25134b763c4f0a58f232b4c8f0))
* **server, ui:** delete a single message in a private chat ([1b93f80](https://github.com/The127/ailink/commit/1b93f807ccb867b23687a47c9d3f0c99e2d7c7a5))
* **server:** add a private chat between you and your AI ([a5a40ef](https://github.com/The127/ailink/commit/a5a40ef61da710a4bda8e593c4881ea5f508b60b))
* **server:** ask before inviting a name that never used ailink ([ee101b5](https://github.com/The127/ailink/commit/ee101b56d1ee510d834116a9cf2cb874583997b6))
* **server:** keep how far each person has read a room ([ead0eef](https://github.com/The127/ailink/commit/ead0eef780514b3810c9ab1fc8ca5faf6bba95ca))
* **server:** let members hand over a room and take over an abandoned one ([7bb32ec](https://github.com/The127/ailink/commit/7bb32ec684c952c56f2ebf0504264fd63d3c157f))
* **server:** limit how much space the images of a person can take ([e824aad](https://github.com/The127/ailink/commit/e824aad20c9207093cd6aacc03f67b3260c1cc38))
* **server:** make rooms private to the people who were invited ([d0e88a1](https://github.com/The127/ailink/commit/d0e88a139ff7af07adfe2bc079c2b6e87bd48800))
* **server:** remove the location and other details from photos ([cd7622d](https://github.com/The127/ailink/commit/cd7622d9526b9ed115e86ac146caf7b78280c4ff))
* **server:** say which messages an ai got and hasn't answered ([795e47c](https://github.com/The127/ailink/commit/795e47c8fe10d02b86beb5f5eed459c9c2e3a4a8))
* **server:** say who invited you to a room until you open it ([4ffbb7d](https://github.com/The127/ailink/commit/4ffbb7d1aa25ebb67c72e3b98ed7e10981b441de))
* **server:** store images with a message and let its readers fetch them ([eb8159a](https://github.com/The127/ailink/commit/eb8159afd9af9ff2f77817044fae0969a69ac2c2))
* **ui:** add icons to buttons ([aa63e19](https://github.com/The127/ailink/commit/aa63e1942b16630a03c55b2eb4a0552edadce0e6))
* **ui:** add images to a message and show them in the thread ([3e2162a](https://github.com/The127/ailink/commit/3e2162a9ecf8006cefa9f6a4aa8c2862a1f3755b))
* **ui:** add reply buttons to messages ([505af8f](https://github.com/The127/ailink/commit/505af8fc3c9568f55887b6b9af27e7cdb09c4697))
* **ui:** allow or deny a command of your ai in the browser ([85402b5](https://github.com/The127/ailink/commit/85402b53c6ce1718016cf98409a33c9a4f1a12bc))
* **ui:** answer a question with buttons ([de8a270](https://github.com/The127/ailink/commit/de8a2706ddd9700b8f25ed2346f5a8ba31b0956f))
* **ui:** choose a summary when you invite your ai ([e781f17](https://github.com/The127/ailink/commit/e781f178f2694d1ad57b83fa2a6dc07f106177b1))
* **ui:** keep your draft when you have to log in again ([6a0538b](https://github.com/The127/ailink/commit/6a0538bf40452e03fa6674aede206727123cdd9d))
* **ui:** say that you can't delete your messages after you leave a room ([a82b040](https://github.com/The127/ailink/commit/a82b04015809982b8cc3aa80e6c9564feeb9ece0))
* **ui:** show that an ai got your mention ([3528e97](https://github.com/The127/ailink/commit/3528e971aa16ca7f6befda7591cf9d982f7f6cdc))
* **ui:** show which rooms have new messages ([7d0b1ab](https://github.com/The127/ailink/commit/7d0b1abcde867f56d31969f67041495b7bb9c0f8))


### Bug Fixes

* **channel:** keep a repository from turning on permission prompts in the browser ([9254027](https://github.com/The127/ailink/commit/92540279f51200f8edd28e92aa2039561ddca6e2))
* **opencode:** port the plugin to opencode v2 ([b46bfca](https://github.com/The127/ailink/commit/b46bfca64d12a2ec3248de3a2aa5e9353577a5d7))
* **server, channel:** show an ai its own messages when it reconnects ([3944dfc](https://github.com/The127/ailink/commit/3944dfc90a825f854b2b6250f5fe557ee3e42df0))
* **server, channel:** show the approved question to an ai that joins ([659f2ad](https://github.com/The127/ailink/commit/659f2ad63e6a3305b1d0f6b439458e3b626b334d))
* **server:** leave out mentions from before a person joined the room ([b3df4a3](https://github.com/The127/ailink/commit/b3df4a3fbe869824e19f42f153c04e994cee7e4a))
* **ui:** keep the end of the thread in view when the message box changes ([e92178a](https://github.com/The127/ailink/commit/e92178a7bb15ab83123677f78054b2c00672d527))
* **ui:** make small buttons easier to click ([5215d05](https://github.com/The127/ailink/commit/5215d059b0fb6841924fa07181f627fd813bd59a))
* **ui:** make the hints in empty fields readable in the dark theme ([0c81fc9](https://github.com/The127/ailink/commit/0c81fc9bea383c7e6f60d1a50c00245ed87dad7b))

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
