# Changelog

## [1.2.1](https://github.com/Iandenh/overleash/compare/v1.2.0...v1.2.1) (2026-12-14)


### Bug Fixes

* keep a flag off when a constraint override leaves it no strategies ([0fc2ff1](https://github.com/Iandenh/overleash/commit/0fc2ff19db1ec443b1d75ba3450f90b2b89c1e1f))
* keep a flag off when a constraint override leaves it no strategies ([0f9d45c](https://github.com/Iandenh/overleash/commit/0f9d45c74d19137cdb43d4830c66c9d1b7e303c7)), closes [#196](https://github.com/Iandenh/overleash/issues/196)

## [1.2.0](https://github.com/Iandenh/overleash/compare/v1.1.5...v1.2.0) (2026-12-10)


### Features

* add PUT endpoint for constraint overrides ([275ad1f](https://github.com/Iandenh/overleash/commit/275ad1f412e662634f2cc1647bd543ef678d7974))
* remove a single constraint override rule ([f2d05a4](https://github.com/Iandenh/overleash/commit/f2d05a4f2e7356e520468cfd118b67be2b5eb4ef))
* remove a single constraint override rule ([ed50d3b](https://github.com/Iandenh/overleash/commit/ed50d3bff31ebad80130eee542b4426bc6a9a3de))


### Bug Fixes

* compare constraint values by content in equality check ([f8e7739](https://github.com/Iandenh/overleash/commit/f8e7739450edca14b27a19c55578a508da2f4e1b))
* compare constraint values by content in equality check ([bf4b052](https://github.com/Iandenh/overleash/commit/bf4b052c4663071455d39c3fd6ae6f34e46a2da8))
* make constraint override updates retryable ([292ee3a](https://github.com/Iandenh/overleash/commit/292ee3a8632b8ee09ed20653af82c7670c29447e))
* save every override before applying it ([7bab7c4](https://github.com/Iandenh/overleash/commit/7bab7c436a4115d72de3c4359e7141918380b7ca))

## [1.1.5](https://github.com/Iandenh/overleash/compare/v1.1.4...v1.1.5) (2026-12-06)


### Bug Fixes

* **docker:** strip LLVM bitcode from the Rust archive ([859c509](https://github.com/Iandenh/overleash/commit/859c509e9b1f4dec7951c82825c1b072307f0890))
* **docker:** strip LLVM bitcode from the Rust archive ([d14f884](https://github.com/Iandenh/overleash/commit/d14f884433be1b9a5405c22f1e5e702fcdc15d74))

## [1.1.4](https://github.com/Iandenh/overleash/compare/v1.1.3...v1.1.4) (2026-10-28)


### Bug Fixes

* keep templ generator and runtime versions in sync ([6e50368](https://github.com/Iandenh/overleash/commit/6e503686697923c2c887f4afa0dbe83f6e72efea))
* keep templ generator and runtime versions in sync ([15247a2](https://github.com/Iandenh/overleash/commit/15247a20b25516a0165de4d5ccec20567f898831))

## [1.1.3](https://github.com/Iandenh/overleash/compare/v1.1.2...v1.1.3) (2026-10-22)


### Bug Fixes

* bound upstream requests and fetch outside state lock ([62a4680](https://github.com/Iandenh/overleash/commit/62a468053922662d377cbdd0dafd9280e75d84bb))
* encapsulate state locking and isolate read snapshots ([80b1cb0](https://github.com/Iandenh/overleash/commit/80b1cb00c82c4ecebe9919486832cabd557c5a7a))
* encapsulate state locking and isolate read snapshots ([959e6f8](https://github.com/Iandenh/overleash/commit/959e6f8ce089cc604316534099b855772a1971e7))
* improve upstream request reliability without blocking core state ([4522c34](https://github.com/Iandenh/overleash/commit/4522c348ae254e71767c2d5e0e3b3366fc64c9b0))
* recover feature state per environment ([47bb033](https://github.com/Iandenh/overleash/commit/47bb033992e83c15faf65365429ac33aba89d351))
* recover feature state per environment ([5b7c003](https://github.com/Iandenh/overleash/commit/5b7c0030f68e0d3856ca629a6425409bae01652c))


### Performance Improvements

* cache client ETag formatting and reuse compression handler ([0e2b96a](https://github.com/Iandenh/overleash/commit/0e2b96a340a1f8abd317a2eddc19a6bb71261692))
* publish immutable feature views and reuse name ordering ([3fa44de](https://github.com/Iandenh/overleash/commit/3fa44de8ce8a5af6a811598865341f612855f016))

## [1.1.2](https://github.com/Iandenh/overleash/compare/v1.1.1...v1.1.2) (2026-07-31)


### Bug Fixes

* **unleashengine:** log compile warnings instead of failing the update ([37908b4](https://github.com/Iandenh/overleash/commit/37908b44a986eada9d93173d8dc2123ced875730))
* **unleashengine:** name a missing status in the parse error ([56597d7](https://github.com/Iandenh/overleash/commit/56597d7f5c972ae9f22762327e8e1c1166e2cbef))
* **unleashengine:** report take_state failures instead of dropping them ([dcdc411](https://github.com/Iandenh/overleash/commit/dcdc411bada78f17bc6fa01c0322c01b60cf969f))
* **unleashengine:** report take_state failures instead of dropping them ([e0d6afa](https://github.com/Iandenh/overleash/commit/e0d6afa743af4281b2651ccf5ca0c0dd7729957b))

## [1.1.1](https://github.com/Iandenh/overleash/compare/v1.1.0...v1.1.1) (2026-05-02)


### Bug Fixes

* remove login all env in debug mode ([bb190b3](https://github.com/Iandenh/overleash/commit/bb190b30962a473408ef4e5a04cbf6bd5f8c03b8))

## [1.1.0](https://github.com/Iandenh/overleash/compare/v1.0.3...v1.1.0) (2026-02-25)


### Features

* add httproute to optionally enable it as alternative of ingress ([49e89ba](https://github.com/Iandenh/overleash/commit/49e89ba761fef963a9f0f784848298f6d8bada09))
* add move to active feature environment for delta ([90c346c](https://github.com/Iandenh/overleash/commit/90c346c70d604b038bab10ba61180c2e58742e28))
* use protobuf for frontend engine data ([663d58a](https://github.com/Iandenh/overleash/commit/663d58a5293e358abd2c767a433cd5b13c60cce6))


### Bug Fixes

* disable timeouts for now ([08a2239](https://github.com/Iandenh/overleash/commit/08a223930680ac65165fbc43b1dfc72545e259f2))
* locking on stream that don't exist ([cec4d91](https://github.com/Iandenh/overleash/commit/cec4d91d6ab344d800af0bcf7802e59e23fa7a3f))
* remove test gateway from httproute ([a79a9c9](https://github.com/Iandenh/overleash/commit/a79a9c928cb28ccb88577c8ba29b476e4033352c))
* search not full width on smaller screens ([4ca9bb1](https://github.com/Iandenh/overleash/commit/4ca9bb1c1934d88f32ece043554caa03883831bb))
* use compress middleware to prevent sse timeouts ([c129362](https://github.com/Iandenh/overleash/commit/c129362a89b918c3a8d062ef77273c1fcf123c3e))
* use frontendengine for tests ([0d923da](https://github.com/Iandenh/overleash/commit/0d923dabf9e024bcb0f553d7a42763da5b9c4967))

## [1.0.3](https://github.com/Iandenh/overleash/compare/v1.0.2...v1.0.3) (2026-01-20)


### Bug Fixes

* podSecurityContext and securityContext helm settings ([f34aab5](https://github.com/Iandenh/overleash/commit/f34aab537c3cd0dc1b8b04f0f41d2587db7054ae))
* use USER 1001 to fix kubernetes error on runAsNonRoot ([15f1688](https://github.com/Iandenh/overleash/commit/15f168815069f648260167a9060f53aeed198c58))

## [1.0.2](https://github.com/Iandenh/overleash/compare/v1.0.1...v1.0.2) (2026-01-12)


### Bug Fixes

* make sure variant test are ran ([455fdf2](https://github.com/Iandenh/overleash/commit/455fdf25d3ce98544092e4610662eb7d1a4632dc))

## [1.0.1](https://github.com/Iandenh/overleash/compare/v1.0.0...v1.0.1) (2025-12-23)


### Bug Fixes

* add running arch to version ([d6d06ff](https://github.com/Iandenh/overleash/commit/d6d06ff591567a9b488e78369a40d06e48e9bedc))

## [1.0.0](https://github.com/Iandenh/overleash/compare/v1.0.0-beta...v1.0.0) (2025-12-17)


### Features

* add overleash in header ([a33c4c0](https://github.com/Iandenh/overleash/commit/a33c4c078fe9d3d057f4222224a7ca43493dc226))
* small environment notation improvements dashboard ([a495636](https://github.com/Iandenh/overleash/commit/a49563645f76117d7bd22c5587096055213666a0))


### Bug Fixes

* payload is nullable ([d0502ce](https://github.com/Iandenh/overleash/commit/d0502ce32d93157cb5dca0ce0087a514a6414106))
* same button height as select ([ff88b79](https://github.com/Iandenh/overleash/commit/ff88b79c24b5c799b3d227272fda953c1be60634))
* tests after env dashboard change ([3268328](https://github.com/Iandenh/overleash/commit/3268328b1f5908de561d773bc178531a32d635fc))


### Miscellaneous Chores

* set versioning ([ef0e5da](https://github.com/Iandenh/overleash/commit/ef0e5dafac4deacbd2326229604d6f0194fb4b1a))

## [0.11.0](https://github.com/Iandenh/overleash/compare/v0.10.0...v0.11.0) (2025-08-18)


### Features

* add register to unleash option ([cf4de71](https://github.com/Iandenh/overleash/commit/cf4de7130c5064bb00c3bcbacea31f83aa27340c))


### Bug Fixes

* don't shrink constrain name ([517aad6](https://github.com/Iandenh/overleash/commit/517aad66e650d27f515e3c891c20bca5a413238c))
* interval in register call ([3078ad4](https://github.com/Iandenh/overleash/commit/3078ad4b1fa06ea31730e811117aa69c396aa0b1))

## [0.10.0](https://github.com/Iandenh/overleash/compare/v0.9.4...v0.10.0) (2025-07-23)


### Features

* improve constrain detail view ([7f74683](https://github.com/Iandenh/overleash/commit/7f74683d17afc81fa27c2e8610b18b415c63c3d3))
* refactor structure of multiple environments ([1bad421](https://github.com/Iandenh/overleash/commit/1bad421df94707e5bc9c17d8fb4c2671874a7f46))
* show all environment on constraint detail view ([ca4f7e5](https://github.com/Iandenh/overleash/commit/ca4f7e526b748d55f9dbe23baffb25138fb3c1e6))


### Bug Fixes

* overleash tests ([30c2c7c](https://github.com/Iandenh/overleash/commit/30c2c7cf6c4682321a0f236e7a162a8f9b91c3a9))

## [0.9.4](https://github.com/Iandenh/overleash/compare/v0.9.3...v0.9.4) (2025-07-11)


### Bug Fixes

* installing ca-certificate ([52d06ef](https://github.com/Iandenh/overleash/commit/52d06efe745272f463021123f52ff690bba00154))

## [0.9.3](https://github.com/Iandenh/overleash/compare/v0.9.2...v0.9.3) (2025-07-11)


### Bug Fixes

* make sure ca-certificates are installed ([8dfd3bf](https://github.com/Iandenh/overleash/commit/8dfd3bfcebd0caf8cf697be5537fcbec002c7423))

## [0.9.2](https://github.com/Iandenh/overleash/compare/v0.9.1...v0.9.2) (2025-07-10)


### Bug Fixes

* for code scanning alert no. 1: Workflow does not contain permissions ([#38](https://github.com/Iandenh/overleash/issues/38)) ([c9ab6d9](https://github.com/Iandenh/overleash/commit/c9ab6d9e3a36dfcc2ab068451657b61560ac6ecf))
* for code scanning alert no. 3: Disabled TLS certificate check ([#36](https://github.com/Iandenh/overleash/issues/36)) ([a3f7da5](https://github.com/Iandenh/overleash/commit/a3f7da5418ff72132346ee7a8bc49687ff2691ea))

## [0.9.1](https://github.com/Iandenh/overleash/compare/v0.9.0...v0.9.1) (2025-05-30)


### Bug Fixes

* add autocomplete="off" to remote select ([511a035](https://github.com/Iandenh/overleash/commit/511a035297fd5e9b65629d7f02dfb124f63eea4f))

## [0.9.0](https://github.com/Iandenh/overleash/compare/v0.8.0...v0.9.0) (2025-04-28)


### Features

* add automaxprocs ([bc1c109](https://github.com/Iandenh/overleash/commit/bc1c109714b488846baa5a1531000f1a4b3cf5a8))
* add change remote keyboard shortcuts ([d942476](https://github.com/Iandenh/overleash/commit/d9424766ccef81bcd3ad46caf343d4d0b1216838))
* add extra deploy to help chart ([f6231af](https://github.com/Iandenh/overleash/commit/f6231afd3c800e0e77164938b912736288cf6ca2))
* improve empty state ([6a28bb9](https://github.com/Iandenh/overleash/commit/6a28bb9c2ca0b0184d0bbed60b57bba232c3af85))
* rename url env to upstream ([25e151c](https://github.com/Iandenh/overleash/commit/25e151c11928ecf331a1e19b5a3e1bcf2de1cb6a))
* small help modal improvements ([5bff270](https://github.com/Iandenh/overleash/commit/5bff270fd589310e1c7ec4e1d2a1355851e3717f))


### Bug Fixes

* errors when switching remote when there are no multiple remotes ([1e039fa](https://github.com/Iandenh/overleash/commit/1e039fa142951e44d20bb585dd18b4239284e1e4))

## [0.8.0](https://github.com/Iandenh/overleash/compare/v0.7.0...v0.8.0) (2025-04-08)


### Features

* add description to flags ([69dd35d](https://github.com/Iandenh/overleash/commit/69dd35d6457b2dd875494e7775ed914c47c7912f))
* add stale chip when flag is stale ([c4e7464](https://github.com/Iandenh/overleash/commit/c4e7464ac1d586eb034d036c80e4a14da2e97c63))


### Bug Fixes

* git modules branch ([7a392d0](https://github.com/Iandenh/overleash/commit/7a392d0d5bc8237b335de04bb9eba91486eea46b))
* remove toolchain from go.mod ([6888b02](https://github.com/Iandenh/overleash/commit/6888b0211efd4c681b56a45a783378a14f93117e))

## [0.7.0](https://github.com/Iandenh/overleash/compare/v0.6.4...v0.7.0) (2025-04-05)


### Features

* also push docker images to github packages ([75d6b87](https://github.com/Iandenh/overleash/commit/75d6b87a95d0cf67816c6436930852b69eafd45c))


### Bug Fixes

* lint css ([dffc2f0](https://github.com/Iandenh/overleash/commit/dffc2f0916c374a49fc31cbb231117010d49ee5b))
* rename css variable ([0359778](https://github.com/Iandenh/overleash/commit/0359778f453c41787202c6ef5fd67903d55d2d77))

## [0.6.4](https://github.com/Iandenh/overleash/compare/v0.6.3...v0.6.4) (2025-03-24)


### Bug Fixes

* set docker tags ([7f4f58e](https://github.com/Iandenh/overleash/commit/7f4f58eb74b1e24b4461d1a1fa107bccb2f20c81))

## [0.6.3](https://github.com/Iandenh/overleash/compare/v0.6.2...v0.6.3) (2025-03-24)


### Bug Fixes

* set correct version when building ([b1b1bbc](https://github.com/Iandenh/overleash/commit/b1b1bbcb8b015274750d9ee660520de3299d4f41))

## [0.6.2](https://github.com/Iandenh/overleash/compare/0.6.1...v0.6.2) (2025-03-24)


### Bug Fixes

* set release type for release-please ([3c9b363](https://github.com/Iandenh/overleash/commit/3c9b363095d2076f310bb14be23e4b6bbcd52c96))
